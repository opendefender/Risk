// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/application/ownership"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/audittrail"
	"github.com/opendefender/openrisk/internal/infrastructure/database"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/middleware"
	"github.com/opendefender/openrisk/internal/service"
	"github.com/opendefender/openrisk/internal/testsupport/sqliteschema"
	"github.com/opendefender/openrisk/internal/testsupport/systemrisktest"
)

// #1982 — every route that creates or edits a mitigation, a sub-action or an
// incident leaves one trail entry, under the name of whoever did it, for the
// item the route is about.

type noPostMortem struct{}

func (noPostMortem) PublishedReviewExists(context.Context, string, uint) (bool, string) {
	return false, "publish it first"
}

type writeTrailRig struct {
	t      *testing.T
	db     *gorm.DB
	app    *fiber.App
	chain  *repository.GormAuditChainRepository
	tenant uuid.UUID
	actor  uuid.UUID
}

// newWriteTrailRig mounts the real handlers behind the real audit middleware.
// db must already carry the audit plugin.
func newWriteTrailRig(t *testing.T, db *gorm.DB) *writeTrailRig {
	t.Helper()
	r := &writeTrailRig{t: t, db: db, chain: repository.NewGormAuditChainRepository(db), tenant: uuid.New(), actor: uuid.New()}
	prev := database.DB
	database.DB = db // the mitigation handlers read the global handle
	t.Cleanup(func() { database.DB = prev })
	prevOwnership := OwnershipServiceInstance()
	SetOwnershipService(ownership.NewService())
	t.Cleanup(func() { SetOwnershipService(prevOwnership) })
	incidents := NewIncidentHandler(service.NewIncidentService(db).WithPostMortemGate(noPostMortem{}))

	r.app = fiber.New()
	api := r.app.Group("/api/v1", func(c *fiber.Ctx) error {
		middleware.SetContext(c, &middleware.RequestContext{UserID: r.actor, OrganizationID: r.tenant})
		c.Locals("tenant_id", r.tenant.String())
		c.Locals("user_id", r.actor.String())
		// Stamped by the server too: without it a write through an empty model is
		// dropped by the plugin instead of reaching the entry with a zero id.
		actor := r.actor
		c.SetUserContext(audittrail.WithActor(c.UserContext(), audittrail.Actor{ID: &actor, TenantID: r.tenant}))
		return c.Next()
	}, middleware.AuditMutations(r.chain))
	api.Post("/risks/:id/mitigations", CreateMitigation)
	api.Patch("/mitigations/:id", UpdateMitigation)
	api.Patch("/mitigations/:id/validate", ValidateMitigation)
	api.Post("/mitigations/:id/sub-actions", CreateSubAction)
	api.Patch("/mitigations/:id/sub-actions/:aid", UpdateSubAction)
	api.Post("/mitigations/:id/sub-actions/:aid/complete", CompleteSubAction)
	api.Post("/mitigations/:id/sub-actions/:aid/revert", RevertSubAction)
	api.Delete("/mitigations/:id/sub-actions/:aid", DeleteSubAction)
	api.Patch("/mitigations/:id/reorder-subactions", ReorderSubActions)
	api.Post("/scanner/mitigations/auto-complete", AutoCompleteMitigationSubAction)
	api.Post("/incidents", incidents.CreateIncident)
	api.Put("/incidents/:id", incidents.UpdateIncident)
	api.Put("/incidents/:id/links", incidents.UpdateIncidentLinks)
	api.Post("/incidents/:id/severity-downgrade", incidents.RequestIncidentDowngrade)
	api.Post("/incidents/:id/severity-downgrade/decision", incidents.DecideIncidentDowngrade)
	api.Post("/incidents/:id/actions", incidents.CreateIncidentAction)
	api.Put("/incidents/:id/actions/:actionId", incidents.UpdateIncidentAction)
	return r
}

func (r *writeTrailRig) send(method, path, body string) (int, string) {
	r.t.Helper()
	req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := r.app.Test(req, -1)
	require.NoError(r.t, err)
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(r.t, err)
	return resp.StatusCode, string(raw)
}

func (r *writeTrailRig) trail(tenant uuid.UUID) []domain.AuditEvent {
	r.t.Helper()
	events, err := r.chain.ListAll(r.t.Context(), tenant, domain.AuditEventFilter{})
	require.NoError(r.t, err)
	return events
}

// write sends a request that must succeed and returns the response with the one
// entry it left.
func (r *writeTrailRig) write(method, path, body string) (string, domain.AuditEvent) {
	r.t.Helper()
	before := len(r.trail(r.tenant))
	status, resp := r.send(method, path, body)
	require.Less(r.t, status, 300, "%s %s: %s", method, path, resp)
	events := r.trail(r.tenant)
	added := events[before:]
	for _, ev := range added {
		assert.Equal(r.t, domain.AuditActorUser, ev.ActorType, "%s %s: %s", method, path, ev.Summary)
		if assert.NotNil(r.t, ev.ActorID, "%s %s", method, path) {
			assert.Equal(r.t, r.actor, *ev.ActorID)
		}
		assert.NotContains(r.t, ev.EntityID+ev.Summary, uuid.Nil.String(), "%s %s", method, path)
		assert.NotContains(r.t, ev.Summary, "records affected", "%s %s", method, path)
	}
	if !assert.Len(r.t, added, 1, "%s %s leaves one entry", method, path) {
		return resp, domain.AuditEvent{}
	}
	return resp, added[0]
}

func (r *writeTrailRig) named(ev domain.AuditEvent, kind, id string) {
	r.t.Helper()
	assert.Equal(r.t, kind, ev.EntityType, "%s %s", ev.Method, ev.Path)
	assert.Equal(r.t, id, ev.EntityID, "%s %s", ev.Method, ev.Path)
}

// seed inserts rows outside a request. The plugin journals them: the tests count
// entries from the state after the seed.
func (r *writeTrailRig) seed(rows ...any) {
	r.t.Helper()
	for _, row := range rows {
		require.NoError(r.t, r.db.Create(row).Error)
	}
}

func jsonID(t *testing.T, body string) string {
	t.Helper()
	var v struct {
		ID any `json:"id"`
	}
	dec := json.NewDecoder(strings.NewReader(body))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&v), body)
	return fmt.Sprint(v.ID)
}

func checkWriteTrail(t *testing.T, db *gorm.DB) {
	t.Helper()
	r := newWriteTrailRig(t, db)
	risk := &domain.Risk{ID: uuid.New(), TenantID: r.tenant, Title: "Fuite S3", Probability: 0.5, Impact: 4, Score: 2}
	risk.SetState(domain.StateDraft)
	r.seed(risk)

	// 1. A new mitigation, with a checklist.
	resp, ev := r.write(http.MethodPost, "/risks/"+risk.ID.String()+"/mitigations",
		`{"title":"Chiffrer","description":"KMS","due_date":"2027-06-01T00:00:00Z","sub_actions":[{"title":"a"},{"title":"b"}]}`)
	plan := jsonID(t, resp)
	r.named(ev, "mitigation", plan)
	assert.Equal(t, domain.AuditActionCreate, ev.Action)
	assert.Equal(t, "Chiffrer", ev.After["title"])
	planPath := "/mitigations/" + plan

	// 2. An edit that sets, and clears, values.
	_, ev = r.write(http.MethodPatch, planPath, `{"title":"Chiffrer le bucket","description":"","owner_id":null,"due_date":null}`)
	r.named(ev, "mitigation", plan)
	assert.Equal(t, domain.AuditActionUpdate, ev.Action)
	assert.ElementsMatch(t, []string{"title", "description", "owner_id", "due_date"}, []string(ev.ChangedFields))
	assert.Equal(t, "Chiffrer", ev.Before["title"])
	assert.Equal(t, "Chiffrer le bucket", ev.After["title"])
	assert.Equal(t, r.actor.String(), ev.Before["owner_id"])
	assert.Nil(t, ev.After["owner_id"])
	assert.NotNil(t, ev.Before["due_date"])
	assert.Nil(t, ev.After["due_date"])
	var stored domain.Mitigation
	require.NoError(t, db.Where("id = ? AND tenant_id = ?", plan, r.tenant).First(&stored).Error)
	assert.Empty(t, stored.Description, "the entry says what the database holds")
	assert.Nil(t, stored.OwnerID)
	assert.Nil(t, stored.DueDate)

	// An empty title or priority is ignored, and not journaled as a change.
	_, ev = r.write(http.MethodPatch, planPath, `{"title":"","priority":""}`)
	r.named(ev, "mitigation", plan)
	assert.Empty(t, ev.ChangedFields)

	// 4 to 9. The checklist. Sub-actions are not audited models: the entry is the
	// request's own.
	resp, ev = r.write(http.MethodPost, planPath+"/sub-actions", `{"title":"c"}`)
	step := jsonID(t, resp)
	r.named(ev, "mitigation", plan)
	stepPath := planPath + "/sub-actions/" + step
	_, ev = r.write(http.MethodPatch, stepPath, `{"title":"c2"}`)
	r.named(ev, "sub_action", step)
	_, ev = r.write(http.MethodPost, stepPath+"/complete", `{}`)
	r.named(ev, "sub_action", step)
	_, ev = r.write(http.MethodPost, stepPath+"/revert", `{}`)
	r.named(ev, "sub_action", step)
	_, ev = r.write(http.MethodPatch, planPath+"/reorder-subactions", `{"sub_actions":[{"id":"`+step+`","order":1}]}`)
	r.named(ev, "mitigation", plan)
	_, ev = r.write(http.MethodDelete, stepPath, ``)
	r.named(ev, "sub_action", step)

	// 10. Completion reported by a scanner client, for each remaining step: the
	// plan then waits for its review.
	var steps []domain.MitigationSubAction
	// tenant: no tenant_id column; plan was created above under r.tenant.
	require.NoError(t, db.Where("mitigation_id = ?", plan).Find(&steps).Error)
	require.Len(t, steps, 2)
	for _, s := range steps {
		_, ev = r.write(http.MethodPost, "/scanner/mitigations/auto-complete", `{"sub_action_id":"`+s.ID.String()+`"}`)
	}
	// Finishing the checklist submits the plan, under who finished it (#2001).
	r.named(ev, "mitigation", plan)
	assert.Equal(t, "REVIEW", ev.After["status"])
	assert.EqualValues(t, 100, ev.After["progress"])
	assert.Equal(t, r.actor.String(), ev.After["submitted_by"])

	// Sent back, the plan stays open although every step is done: the entry holds
	// what was stored.
	_, ev = r.write(http.MethodPatch, planPath, `{"status":"IN_PROGRESS"}`)
	require.NoError(t, db.Where("id = ? AND tenant_id = ?", plan, r.tenant).First(&stored).Error)
	assert.Equal(t, domain.MitigationInProgress, stored.Status)
	assert.Equal(t, "IN_PROGRESS", ev.After["status"])
	assert.EqualValues(t, 100, ev.After["progress"])
	assert.Contains(t, []string(ev.ChangedFields), "status")
	assert.Equal(t, r.actor.String(), ev.Before["submitted_by"])
	assert.Nil(t, ev.After["submitted_by"])
	_, ev = r.write(http.MethodPatch, planPath, `{"status":"REVIEW"}`)
	assert.Equal(t, r.actor.String(), ev.After["submitted_by"])

	// 3. The review, by somebody else.
	r.actor = uuid.New()
	_, ev = r.write(http.MethodPatch, planPath+"/validate", `{}`)
	r.named(ev, "mitigation", plan)
	assert.Equal(t, "REVIEW", ev.Before["status"])
	assert.Equal(t, "DONE", ev.After["status"])
	assert.ElementsMatch(t, []string{"status", "approved_by", "approved_at"}, []string(ev.ChangedFields))

	// 11 to 16. An incident.
	resp, ev = r.write(http.MethodPost, "/incidents", `{"title":"Fuite","severity":"high"}`)
	incident := jsonID(t, resp)
	r.named(ev, "incident", incident)
	assert.Equal(t, domain.AuditActionCreate, ev.Action)
	assert.Equal(t, "Fuite", ev.After["title"])
	incPath := "/incidents/" + incident
	_, ev = r.write(http.MethodPut, incPath, `{"title":"Fuite confirmée","status":"in_progress"}`)
	r.named(ev, "incident", incident)
	assert.Equal(t, "Fuite", ev.Before["title"])
	assert.Equal(t, "Fuite confirmée", ev.After["title"])
	assert.ElementsMatch(t, []string{"title", "status"}, []string(ev.ChangedFields))
	_, ev = r.write(http.MethodPut, incPath+"/links", `{"risk_ids":["`+risk.ID.String()+`"]}`)
	r.named(ev, "incident", incident)
	_, ev = r.write(http.MethodPost, incPath+"/severity-downgrade", `{"severity":"low","reason":"compte de test"}`)
	r.named(ev, "incident", incident)
	r.actor = uuid.New()
	_, ev = r.write(http.MethodPost, incPath+"/severity-downgrade/decision", `{"decision":"approve","severity":"low"}`)
	r.named(ev, "incident", incident)
	resp, ev = r.write(http.MethodPost, incPath+"/actions", `{"title":"Révoquer la clé","assigned_to":"x","due_date":"2027-06-01T00:00:00Z"}`)
	r.named(ev, "incident", incident)
	action := jsonID(t, resp)
	_, ev = r.write(http.MethodPut, incPath+"/actions/"+action, `{"status":"completed"}`)
	r.named(ev, "incident_action", action)

	report := domain.VerifyAuditChain(r.tenant, r.trail(r.tenant), nil)
	assert.True(t, report.Valid, "%+v", report.Breaks)
}

// A refused write leaves nothing: no row, and no entry in either trail.
func checkRefusedWriteTrail(t *testing.T, db *gorm.DB) {
	t.Helper()
	r := newWriteTrailRig(t, db)
	other := uuid.New()
	newPlan := func(tenant uuid.UUID, title string) (*domain.Risk, *domain.Mitigation, *domain.MitigationSubAction) {
		risk := &domain.Risk{ID: uuid.New(), TenantID: tenant, Title: title, Probability: 0.5, Impact: 4, Score: 2}
		risk.SetState(domain.StateDraft)
		plan := &domain.Mitigation{ID: uuid.New(), TenantID: tenant, RiskID: risk.ID, Title: title, Status: domain.MitigationReview}
		step := &domain.MitigationSubAction{ID: uuid.New(), MitigationID: plan.ID, Title: title, Order: 1}
		r.seed(risk, plan, step)
		return risk, plan, step
	}
	const secret = "foreign-secret"
	_, plan, step := newPlan(r.tenant, "mine")
	fRisk, fPlan, fStep := newPlan(other, secret)
	critical := &domain.Incident{TenantID: r.tenant.String(), Title: "mine", Severity: "critical", PeakSeverity: "critical", Status: "open"}
	fIncident := &domain.Incident{TenantID: other.String(), Title: secret, Severity: "high", PeakSeverity: "high", Status: "open", DowngradeTo: "low", DowngradeReason: secret}
	r.seed(critical, fIncident)
	fAction := &domain.IncidentAction{IncidentID: fIncident.ID, Title: secret, Status: "pending"}
	require.NoError(t, db.Omit("Incident").Create(fAction).Error)

	rows := func() string {
		var out strings.Builder
		for _, table := range []string{"mitigations", "mitigation_subactions", "incidents", "incident_actions", "incident_timelines"} {
			var all []map[string]any
			// tenant: the test compares every row of the two tenants it created.
			q := db.Table(table).Order("id")
			switch table {
			case "mitigations", "incidents":
				q = q.Where("tenant_id IN ?", []string{r.tenant.String(), other.String()})
			case "mitigation_subactions":
				q = q.Where("mitigation_id IN ?", []string{plan.ID.String(), fPlan.ID.String()})
			default:
				q = q.Where("incident_id IN ?", []uint{critical.ID, fIncident.ID})
			}
			require.NoError(t, q.Find(&all).Error)
			raw, err := json.Marshal(all)
			require.NoError(t, err)
			out.Write(raw)
		}
		return out.String()
	}

	fp, fi := "/mitigations/"+fPlan.ID.String(), fmt.Sprintf("/incidents/%d", fIncident.ID)
	fs := fp + "/sub-actions/" + fStep.ID.String()
	mine := fmt.Sprintf("/incidents/%d", critical.ID)
	for _, c := range []struct{ method, path, body string }{
		// Another tenant's ids.
		{http.MethodPost, "/risks/" + fRisk.ID.String() + "/mitigations", `{"title":"x"}`},
		{http.MethodPatch, fp, `{"title":"x"}`},
		{http.MethodPatch, fp + "/validate", `{}`},
		{http.MethodPost, fp + "/sub-actions", `{"title":"x"}`},
		{http.MethodPatch, fs, `{"title":"x"}`},
		{http.MethodPost, fs + "/complete", `{}`},
		{http.MethodPost, fs + "/revert", `{}`},
		{http.MethodDelete, fs, ``},
		{http.MethodPatch, "/mitigations/" + plan.ID.String() + "/reorder-subactions",
			`{"sub_actions":[{"id":"` + step.ID.String() + `","order":7},{"id":"` + fStep.ID.String() + `","order":8}]}`},
		{http.MethodPatch, fp + "/reorder-subactions", `{"sub_actions":[{"id":"` + step.ID.String() + `","order":7}]}`},
		{http.MethodPost, "/scanner/mitigations/auto-complete", `{"sub_action_id":"` + fStep.ID.String() + `"}`},
		{http.MethodPost, "/incidents", `{"title":"x","severity":"high","risk_ids":["` + fRisk.ID.String() + `"]}`},
		{http.MethodPut, fi, `{"title":"x"}`},
		{http.MethodPut, fi + "/links", `{"risk_ids":[]}`},
		{http.MethodPut, mine + "/links", `{"risk_ids":["` + fRisk.ID.String() + `"]}`},
		{http.MethodPost, fi + "/severity-downgrade", `{"severity":"low","reason":"x"}`},
		{http.MethodPost, fi + "/severity-downgrade/decision", `{"decision":"approve","severity":"low"}`},
		{http.MethodPost, fi + "/actions", `{"title":"x"}`},
		{http.MethodPut, fmt.Sprintf("%s/actions/%d", fi, fAction.ID), `{"status":"completed"}`},
		// The caller's own items.
		{http.MethodPatch, "/mitigations/" + plan.ID.String(), `{"status":"NOPE"}`},
		{http.MethodPatch, "/mitigations/" + plan.ID.String(), `{"due_date":"tomorrow"}`},
		{http.MethodPost, "/incidents", `{"title":"x","severity":"NOPE"}`},
		{http.MethodPut, mine, `{"severity":"low"}`},
		{http.MethodPut, mine, `{"status":"closed"}`},
	} {
		before, own, foreign := rows(), len(r.trail(r.tenant)), len(r.trail(other))
		status, body := r.send(c.method, c.path, c.body)
		name := c.method + " " + c.path + " " + c.body
		assert.GreaterOrEqual(t, status, 400, name)
		assert.Less(t, status, 500, "%s: %s", name, body)
		assert.NotContains(t, body, secret, name)
		assert.Equal(t, before, rows(), "%s writes nothing", name)
		assert.Len(t, r.trail(r.tenant), own, "%s leaves no entry", name)
		assert.Len(t, r.trail(other), foreign, "%s leaves no entry in the other tenant", name)
	}
	raw, err := json.Marshal(r.trail(r.tenant))
	require.NoError(t, err)
	assert.NotContains(t, string(raw), secret)
}

func writeTrailSQLite(t *testing.T) *gorm.DB {
	t.Helper()
	db := systemrisktest.SQLite(t)
	for table, model := range map[string]any{
		"mitigation_subactions": &domain.MitigationSubAction{},
		"users":                 &domain.User{},
	} {
		// tenant: schema statement on a private in-memory database, it reads no row.
		require.NoError(t, db.Exec("CREATE TABLE "+table+" (id TEXT PRIMARY KEY)").Error)
		require.NoError(t, sqliteschema.Reconcile(db, table, model))
	}
	require.NoError(t, db.AutoMigrate(&domain.Incident{}, &domain.IncidentTimeline{}, &domain.IncidentAction{},
		&domain.AuditEvent{}, &domain.AuditChainSeal{}))
	require.NoError(t, db.Use(audittrail.New(db)))
	return db
}

func TestAuditTrail_WritesAreAttributedOnce(t *testing.T) {
	checkWriteTrail(t, writeTrailSQLite(t))
}

func TestAuditTrail_RefusedWritesLeaveNoEntry(t *testing.T) {
	checkRefusedWriteTrail(t, writeTrailSQLite(t))
}

func TestAuditTrail_WritesAreAttributedOnce_Postgres(t *testing.T) {
	systemrisktest.Postgres(t, func(db *gorm.DB) {
		require.NoError(t, db.Use(audittrail.New(db)))
		checkWriteTrail(t, db)
	})
}

func TestAuditTrail_RefusedWritesLeaveNoEntry_Postgres(t *testing.T) {
	systemrisktest.Postgres(t, func(db *gorm.DB) {
		require.NoError(t, db.Use(audittrail.New(db)))
		checkRefusedWriteTrail(t, db)
	})
}
