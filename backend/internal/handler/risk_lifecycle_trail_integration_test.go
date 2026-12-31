//go:build integration

// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/opendefender/openrisk/internal/application/governance"
	applicationrisk "github.com/opendefender/openrisk/internal/application/risk"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/audittrail"
	"github.com/opendefender/openrisk/internal/infrastructure/database"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/middleware"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
	"github.com/opendefender/openrisk/pkg/crq"
)

// #1516 — the lifecycle trail over HTTP, behind the audit middleware and the row
// plugin, on the real database.

type trailNotices struct {
	mu  sync.Mutex
	got []domain.Notice
}

func (n *trailNotices) Deliver(_ context.Context, notice domain.Notice) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.got = append(n.got, notice)
	return nil
}

type trailObserver struct {
	mu  sync.Mutex
	got []uuid.UUID
}

func (o *trailObserver) ObserveMutation(_ *fiber.Ctx, ev *domain.AuditEvent) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.got = append(o.got, ev.ID)
}

// barrierInspector answers the mitigation guard with one active plan, and holds
// the callers until the expected number has arrived when a barrier is set, so
// two requests decide on the same state.
type barrierInspector struct {
	barrier *sync.WaitGroup
}

func (b *barrierInspector) SnapshotForRisk(context.Context, uuid.UUID, uuid.UUID) ([]applicationrisk.MitigationSnapshot, error) {
	if b.barrier != nil {
		b.barrier.Done()
		b.barrier.Wait()
	}
	return []applicationrisk.MitigationSnapshot{{ID: uuid.New(), Active: true}}, nil
}

type trailFixture struct {
	app *fiber.App
	db  *gorm.DB
	// waiter is a second handle on the same schema, named so that a test can
	// find its backend in pg_stat_activity.
	waiter    *gorm.DB
	waiterApp string
	chain     *repository.GormAuditChainRepository
	tenantA   uuid.UUID
	tenantB   uuid.UUID
	actor     uuid.UUID
	owner     uuid.UUID
	approver  uuid.UUID
	notices   *trailNotices
	observer  *trailObserver
	inspector *barrierInspector
}

func openTrailPG(t *testing.T) *trailFixture {
	t.Helper()
	base := os.Getenv("DATABASE_URL")
	if base == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("DATABASE_URL is not set in CI")
		}
		t.Skip("DATABASE_URL not set")
	}
	open := func(dsn string) *gorm.DB {
		db, err := testdb.Open(t, postgres.Open(dsn), &gorm.Config{
			Logger:                                   logger.Default.LogMode(logger.Silent),
			DisableForeignKeyConstraintWhenMigrating: true,
		})
		require.NoError(t, err)
		t.Cleanup(func() {
			if sqlDB, err := db.DB(); err == nil {
				_ = sqlDB.Close()
			}
		})
		return db
	}
	// A schema of its own: other packages share the database, and the failure
	// trigger must not reach their trail.
	schema := "trail1516_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	admin := open(base)
	require.NoError(t, admin.Exec(fmt.Sprintf(`CREATE SCHEMA %s`, schema)).Error)
	t.Cleanup(func() { _ = admin.Exec(fmt.Sprintf(`DROP SCHEMA %s CASCADE`, schema)).Error })

	u, err := url.Parse(base)
	require.NoError(t, err)
	q := u.Query()
	q.Set("search_path", schema)
	if q.Get("sslmode") == "" {
		q.Set("sslmode", "disable")
	}
	u.RawQuery = q.Encode()
	db := open(u.String())
	q.Set("application_name", schema)
	u.RawQuery = q.Encode()
	waiter := open(u.String())
	require.NoError(t, db.AutoMigrate(&domain.Asset{}, &domain.RiskCategory{}, &domain.Risk{}, &domain.Mitigation{},
		&domain.MitigationSubAction{}, &domain.RiskHistory{}, &domain.RiskClosureRequest{}, &domain.AuditEvent{}, &domain.AuditChainSeal{},
		&domain.ApprovalRequest{}))

	prev := database.DB
	database.DB = db
	t.Cleanup(func() { database.DB = prev })

	f := &trailFixture{
		db: db, waiter: waiter, waiterApp: schema, chain: repository.NewGormAuditChainRepository(db),
		tenantA: uuid.New(), tenantB: uuid.New(), actor: uuid.New(), owner: uuid.New(), approver: uuid.New(),
		notices: &trailNotices{}, observer: &trailObserver{}, inspector: &barrierInspector{},
	}
	require.NoError(t, db.Use(audittrail.New(db).WithAppender(f.chain)))

	riskRepo := repository.NewGormRiskRepository(db)
	transition := applicationrisk.NewTransitionRiskStateUseCase(riskRepo, repository.RunLifecycleTx(db, f.chain)).
		WithMitigations(f.inspector).
		WithApprovals(&e2eApprovalChecker{db: db, approver: &f.approver}).
		WithNotices(f.notices)
	risks := NewRiskHandler(
		applicationrisk.NewCreateRiskUseCase(riskRepo),
		applicationrisk.NewGetRiskUseCase(riskRepo),
		applicationrisk.NewListRisksUseCase(riskRepo),
		applicationrisk.NewUpdateRiskUseCase(riskRepo),
		applicationrisk.NewDeleteRiskUseCase(riskRepo),
		applicationrisk.NewMarkRiskReviewedUseCase(riskRepo),
		transition,
		nil,
		crq.NewQuantifier(0, crq.Reference{}),
	)
	audit := NewGovernanceHandler(GovernanceDeps{ListAudit: governance.NewListAuditEventsUseCase(f.chain)})

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		tenant := f.tenantA
		if c.Get("X-Test-Tenant") == "b" {
			tenant = f.tenantB
		}
		middleware.SetContext(c, &middleware.RequestContext{UserID: f.actor, OrganizationID: tenant})
		return c.Next()
	})
	api := app.Group("/api/v1")
	api.Use(middleware.AuditMutations(f.chain, f.observer))
	api.Post("/risks/:id/transition", risks.TransitionPhase)
	api.Post("/risks/:id/acceptance/renew", risks.RenewAcceptance)
	api.Get("/governance/audit-events", audit.ListAuditEvents)
	f.app = app
	return f
}

func (f *trailFixture) seedRisk(t *testing.T, state domain.RiskState) uuid.UUID {
	t.Helper()
	r := &domain.Risk{ID: uuid.New(), TenantID: f.tenantA, Title: "Fuite S3", Impact: 7, Probability: 0.5}
	r.OwnerID = &f.owner
	r.SetState(state)
	require.NoError(t, f.db.Create(r).Error)
	return r.ID
}

// approve writes a validated governance approval of the risk's acceptance,
// decided now.
func (f *trailFixture) approve(t *testing.T, riskID uuid.UUID) uuid.UUID {
	t.Helper()
	now := time.Now().UTC()
	req := &domain.ApprovalRequest{
		ID: uuid.New(), TenantID: f.tenantA, EntityType: "risk_acceptance", EntityID: riskID.String(),
		Action: "accept", Title: "Acceptation", Status: domain.ApprovalApproved,
		RequestedBy: f.actor, ResolvedAt: &now,
	}
	require.NoError(t, f.db.Create(req).Error)
	return req.ID
}

func (f *trailFixture) do(t *testing.T, method, path, body, requestID, tenant string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", requestID)
	req.Header.Set("X-Test-Tenant", tenant)
	resp, err := f.app.Test(req, -1)
	require.NoError(t, err)
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, string(raw)
}

// trail reads the entries of one request through the journal's route.
func (f *trailFixture) trail(t *testing.T, requestID, tenant string) governance.AuditEventsResult {
	t.Helper()
	code, body := f.do(t, http.MethodGet, "/governance/audit-events?request_id="+requestID, "", uuid.NewString(), tenant)
	require.Equal(t, http.StatusOK, code, body)
	var out governance.AuditEventsResult
	require.NoError(t, json.Unmarshal([]byte(body), &out))
	return out
}

func (f *trailFixture) entries(t *testing.T) int64 {
	t.Helper()
	var n int64
	require.NoError(t, f.db.Model(&domain.AuditEvent{}).Where("tenant_id = ?", f.tenantA).Count(&n).Error)
	return n
}

// act runs one lifecycle request and returns the single entry it left.
func (f *trailFixture) act(t *testing.T, path, body string) domain.AuditEvent {
	t.Helper()
	requestID := uuid.NewString()
	before := f.entries(t)
	f.observer.got = nil
	code, out := f.do(t, http.MethodPost, path, body, requestID, "a")
	require.Equal(t, http.StatusOK, code, out)
	require.Equal(t, before+1, f.entries(t), "one request, one entry")

	got := f.trail(t, requestID, "a")
	require.EqualValues(t, 1, got.Total)
	require.Len(t, got.Events, 1)
	ev := got.Events[0]
	require.Equal(t, []uuid.UUID{ev.ID}, f.observer.got, "the observers hear about the written entry")

	other := f.trail(t, requestID, "b")
	assert.Zero(t, other.Total, "another tenant sees nothing")
	assert.Empty(t, other.Events)

	require.NotNil(t, ev.ActorID)
	assert.Equal(t, f.actor, *ev.ActorID)
	assert.Equal(t, f.tenantA, ev.TenantID)
	assert.Equal(t, "risk", ev.EntityType)
	return ev
}

func (f *trailFixture) verifyChain(t *testing.T) {
	t.Helper()
	report, err := governance.NewVerifyAuditChainUseCase(f.chain).Execute(context.Background(), f.tenantA)
	require.NoError(t, err)
	assert.True(t, report.Valid, "%+v", report)
}

func TestLifecycleTrail_Transition_Postgres(t *testing.T) {
	f := openTrailPG(t)
	riskID := f.seedRisk(t, domain.StateIdentified)

	ev := f.act(t, "/risks/"+riskID.String()+"/transition", `{"to":"assessed","comment":"revue du RSSI"}`)
	assert.Equal(t, riskID.String(), ev.EntityID)
	assert.Equal(t, "identified", ev.Before["lifecycle_state"])
	assert.Equal(t, "assessed", ev.After["lifecycle_state"])
	assert.Equal(t, ev.Before["status"], ev.After["status"], "this move leaves the register status alone")
	assert.Equal(t, "revue du RSSI", ev.After["comment"])
	require.Len(t, f.notices.got, 1)
	f.verifyChain(t)
}

func TestLifecycleTrail_AcceptAndRenew_Postgres(t *testing.T) {
	f := openTrailPG(t)
	riskID := f.seedRisk(t, domain.StateInTreatment)
	path := "/risks/" + riskID.String()

	first := f.approve(t, riskID)
	ev := f.act(t, path+"/transition", `{"to":"residual_accepted","comment":"accepté en comité"}`)
	assert.Equal(t, "in_treatment", ev.Before["lifecycle_state"])
	assert.Equal(t, "residual_accepted", ev.After["lifecycle_state"])
	assert.Equal(t, first.String(), ev.After["acceptance_approval_id"])
	assert.Equal(t, f.approver.String(), ev.After["acceptance_approved_by"])
	assert.NotEmpty(t, ev.After["accepted_at"])
	assert.NotEmpty(t, ev.After["acceptance_expires_at"])
	assert.Equal(t, "accepté en comité", ev.After["comment"])

	time.Sleep(10 * time.Millisecond)
	second := f.approve(t, riskID)
	until := time.Now().UTC().AddDate(0, 6, 0).Format("2006-01-02")
	renewed := f.act(t, path+"/acceptance/renew", `{"comment":"reconduit","acceptance_expires_at":"`+until+`"}`)
	assert.Equal(t, "residual_accepted", renewed.Before["lifecycle_state"])
	assert.Equal(t, "residual_accepted", renewed.After["lifecycle_state"])
	assert.Equal(t, first.String(), renewed.Before["acceptance_approval_id"])
	assert.Equal(t, second.String(), renewed.After["acceptance_approval_id"])
	assert.Equal(t, ev.After["acceptance_expires_at"], renewed.Before["acceptance_expires_at"])
	assert.NotEqual(t, renewed.Before["acceptance_expires_at"], renewed.After["acceptance_expires_at"])
	assert.Equal(t, "reconduit", renewed.After["comment"])
	f.verifyChain(t)
}

func TestLifecycleTrail_WriteFailure_Postgres(t *testing.T) {
	f := openTrailPG(t)
	transitionID := f.seedRisk(t, domain.StateIdentified)
	acceptID := f.seedRisk(t, domain.StateInTreatment)
	renewID := f.seedRisk(t, domain.StateInTreatment)
	f.approve(t, renewID)
	f.act(t, "/risks/"+renewID.String()+"/transition", `{"to":"residual_accepted"}`)
	time.Sleep(10 * time.Millisecond)
	f.approve(t, renewID)
	f.approve(t, acceptID)

	require.NoError(t, f.db.Exec(`CREATE FUNCTION refuse_trail() RETURNS trigger LANGUAGE plpgsql
		AS $$ BEGIN RAISE EXCEPTION 'trail refused'; END $$`).Error)
	require.NoError(t, f.db.Exec(`CREATE TRIGGER refuse_trail BEFORE INSERT ON audit_events
		FOR EACH ROW EXECUTE FUNCTION refuse_trail()`).Error)

	row := func(id uuid.UUID) string {
		out := map[string]interface{}{}
		require.NoError(t, f.db.Raw(`SELECT lifecycle_state, status, lifecycle_phase, accepted_at, acceptance_expires_at,
			acceptance_approval_id, acceptance_approved_by, last_mitigated_at, updated_at
			FROM risks WHERE id = ? AND tenant_id = ?`, id, f.tenantA).Scan(&out).Error)
		require.Len(t, out, 9)
		// fmt prints map keys in order.
		return fmt.Sprint(out)
	}
	history := func(id uuid.UUID) int64 {
		var n int64
		// tenant: risk_histories has no tenant column, the id is a risk seeded above for tenant A.
		require.NoError(t, f.db.Model(&domain.RiskHistory{}).Where("risk_id = ?", id).Count(&n).Error)
		return n
	}

	for _, tc := range []struct {
		name string
		id   uuid.UUID
		path string
		body string
	}{
		{"transition", transitionID, "/transition", `{"to":"assessed"}`},
		{"acceptance", acceptID, "/transition", `{"to":"residual_accepted"}`},
		{"renewal", renewID, "/acceptance/renew", `{}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rowBefore, historyBefore, entriesBefore := row(tc.id), history(tc.id), f.entries(t)
			f.notices.got, f.observer.got = nil, nil
			var logs bytes.Buffer
			previous := log.Logger
			log.Logger = zerolog.New(&logs)
			defer func() { log.Logger = previous }()

			code, body := f.do(t, http.MethodPost, "/risks/"+tc.id.String()+tc.path, tc.body, uuid.NewString(), "a")

			assert.Equal(t, http.StatusInternalServerError, code, body)
			assert.JSONEq(t, `{"error":"internal server error"}`, body)
			assert.Equal(t, rowBefore, row(tc.id), "the risk is unchanged")
			assert.Equal(t, historyBefore, history(tc.id))
			assert.Equal(t, entriesBefore, f.entries(t))
			assert.Empty(t, f.notices.got, "no owner notice")
			assert.Empty(t, f.observer.got)

			lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
			require.Len(t, lines, 1, logs.String())
			for _, want := range []string{`"level":"error"`, `"tenant_id":"` + f.tenantA.String(), `"risk_id":"` + tc.id.String(), "trail refused"} {
				assert.Contains(t, lines[0], want)
			}
		})
	}
}

func TestLifecycleTrail_ConcurrentTransitions_Postgres(t *testing.T) {
	f := openTrailPG(t)
	riskID := f.seedRisk(t, domain.StateTreatmentPlanned)
	before := f.entries(t)

	var barrier sync.WaitGroup
	barrier.Add(2)
	f.inspector.barrier = &barrier

	type answer struct {
		code int
		body string
		err  error
	}
	answers := make(chan answer, 2)
	for range 2 {
		go func() {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/risks/"+riskID.String()+"/transition",
				strings.NewReader(`{"to":"in_treatment"}`))
			req.Header.Set("Content-Type", "application/json")
			resp, err := f.app.Test(req, -1)
			if err != nil {
				answers <- answer{err: err}
				return
			}
			defer resp.Body.Close()
			raw, _ := io.ReadAll(resp.Body)
			answers <- answer{code: resp.StatusCode, body: string(raw)}
		}()
	}

	codes := []int{}
	for range 2 {
		a := <-answers
		require.NoError(t, a.err)
		codes = append(codes, a.code)
		if a.code == http.StatusConflict {
			assert.Contains(t, a.body, `"code":"risk_changed"`)
		}
	}
	sort.Ints(codes)
	require.Equal(t, []int{http.StatusOK, http.StatusConflict}, codes)
	assert.Equal(t, before+1, f.entries(t), "one change, one entry")
	f.verifyChain(t)
}

// A second transaction asking for the same row waits for the first to commit,
// then reads what it committed.
func TestLifecycleTrail_RowLock_Postgres(t *testing.T) {
	f := openTrailPG(t)
	riskID := f.seedRisk(t, domain.StateIdentified)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	type read struct {
		state domain.RiskState
		err   error
	}
	second := make(chan read, 1)

	err := repository.RunLifecycleTx(f.db, f.chain)(ctx, func(first applicationrisk.LifecycleTx) error {
		r, err := first.GetForUpdate(ctx, riskID, f.tenantA)
		if err != nil {
			return err
		}
		require.NotNil(t, r)

		go func() {
			var got read
			got.err = repository.RunLifecycleTx(f.waiter, f.chain)(ctx, func(tx applicationrisk.LifecycleTx) error {
				r, err := tx.GetForUpdate(ctx, riskID, f.tenantA)
				if r != nil {
					got.state = r.State()
				}
				return err
			})
			second <- got
		}()

		// Committing only once the database reports the second one waiting on
		// a lock makes the order certain, without a sleep deciding it.
		require.Eventually(t, func() bool {
			if len(second) > 0 {
				return true
			}
			var waiting int64
			err := f.db.Raw(`SELECT count(*) FROM pg_stat_activity
				WHERE application_name = ? AND wait_event_type = 'Lock'`, f.waiterApp).Scan(&waiting).Error
			return err == nil && waiting == 1
		}, 10*time.Second, 10*time.Millisecond)
		require.Empty(t, second, "the second read did not wait for the lock")

		r.SetState(domain.StateAssessed)
		return first.Update(ctx, r)
	})
	require.NoError(t, err)

	got := <-second
	require.NoError(t, got.err)
	assert.Equal(t, domain.StateAssessed, got.state, "the waiter reads the committed state")
}
