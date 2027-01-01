// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appauto "github.com/opendefender/openrisk/internal/application/automation"
	appreport "github.com/opendefender/openrisk/internal/application/report"
	"github.com/opendefender/openrisk/internal/domain"
	autoinfra "github.com/opendefender/openrisk/internal/infrastructure/automation"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/middleware"
	"github.com/opendefender/openrisk/internal/service"
)

// incidentReadPaths is hand-written: a list derived from main.go would agree
// with a guard somebody removed.
var incidentReadPaths = []string{
	"", "/stats", "/origins", "/:id", "/:id/timeline", "/:id/post-mortem", "/:id/actions",
}

// The composition root mounts every incident read behind incidents:read.
func TestIncidentReads_AreMountedWithTheReadGuard(t *testing.T) {
	src := compositionRoot(t)
	require.Contains(t, src, `incidentRead := middleware.RequirePermission("incidents:read")`)
	for _, p := range incidentReadPaths {
		assert.Regexp(t, `incidentsGroup\.Get\("`+regexp.QuoteMeta(p)+`", incidentRead, `, src, "GET /incidents%s", p)
	}
	assert.Len(t, regexp.MustCompile(`incidentsGroup\.Get\(`).FindAllString(src, -1), len(incidentReadPaths),
		"a new incident read must be added to incidentReadPaths")
}

// permissionsApp stamps the caller's permissions from the X-Perms header, as the
// auth middleware does from the session.
func permissionsApp(tenant uuid.UUID) *fiber.App {
	app := fiber.New()
	uid := uuid.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("tenant_id", tenant.String())
		c.Locals("user_id", uid.String())
		c.Locals("permissions", strings.Split(c.Get("X-Perms"), ","))
		middleware.SetContext(c, &middleware.RequestContext{UserID: uid, OrganizationID: tenant})
		return c.Next()
	})
	return app
}

func callAs(t *testing.T, app *fiber.App, perms, method, path string, body any) (int, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, mustJSON(t, body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Perms", perms)
	resp, err := app.Test(req, 10000)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, string(raw)
}

func presetPerms(t *testing.T, key domain.BusinessRoleKey) string {
	t.Helper()
	keys := domain.BusinessRolePermissions(key)
	require.NotEmpty(t, keys)
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = string(k)
	}
	return strings.Join(out, ",")
}

// Every preset without incidents:read is refused on every read and learns
// nothing from the answer; a preset with it is served.
func TestIncidentReads_FollowTheRolePermission(t *testing.T) {
	db := setupIncidentDB(t)
	tenant := uuid.New()
	h := NewIncidentHandler(service.NewIncidentService(db))
	require.NoError(t, db.Create(&domain.Incident{TenantID: tenant.String(), Title: "secret-breach", Severity: "high", Status: "open"}).Error)

	app := permissionsApp(tenant)
	guard := middleware.RequirePermission("incidents:read")
	g := app.Group("/incidents")
	g.Get("/stats", guard, h.GetIncidentStats)
	g.Get("/origins", guard, h.ListIncidentOrigins)
	g.Get("", guard, h.ListIncidents)
	g.Get("/:id", guard, h.GetIncident)
	g.Get("/:id/timeline", guard, h.GetIncidentTimeline)
	g.Get("/:id/post-mortem", guard, h.GetPostMortem)
	g.Get("/:id/actions", guard, h.GetIncidentActions)

	denied := map[string]string{"token scoped to risks:read": "risks:read", "incident writer without read": "incidents:create,incidents:update"}
	for _, key := range []domain.BusinessRoleKey{
		domain.BusinessRoleRiskManager, domain.BusinessRoleComplianceOfficer, domain.BusinessRoleInternalControl,
		domain.BusinessRoleAssetOwner, domain.BusinessRoleRiskOwner, domain.BusinessRoleExecutive,
	} {
		denied[string(key)] = presetPerms(t, key)
	}
	for _, p := range incidentReadPaths {
		path := "/incidents" + strings.Replace(p, ":id", "1", 1)
		for who, perms := range denied {
			status, body := callAs(t, app, perms, http.MethodGet, path, nil)
			assert.Equal(t, http.StatusForbidden, status, "%s on %s", who, path)
			assert.NotContains(t, body, "secret-breach")
		}
		if p == "/:id/post-mortem" {
			continue // the post-mortem service is not wired in this harness
		}
		for _, perms := range []string{presetPerms(t, domain.BusinessRoleAuditor), "incidents:*", "*"} {
			status, body := callAs(t, app, perms, http.MethodGet, path, nil)
			assert.Equal(t, http.StatusOK, status, "%s on %s: %s", perms, path, body)
		}
	}
}

// An incident report lists the register, so no report route hands one to a
// caller who cannot read incidents. Other reports are unaffected.
func TestIncidentReport_NeedsIncidentsRead(t *testing.T) {
	db := setupComplianceSchema(t)
	require.NoError(t, db.AutoMigrate(&domain.Report{}, &domain.ReportComment{}))
	tenant := uuid.New()
	h := NewReportHandler(appreport.NewService(repository.NewGormReportRepository(db), appreport.Sources{}))
	app := permissionsApp(tenant)
	app.Get("/reports/types", h.Catalogue)
	app.Get("/reports", h.List)
	app.Post("/reports", h.Create)
	app.Get("/reports/:reportId", h.Get)
	app.Delete("/reports/:reportId", h.Delete)
	app.Get("/reports/:reportId/download", h.Download)
	app.Get("/reports/:reportId/verify", h.Verify)
	app.Get("/reports/:reportId/versions", h.Versions)
	app.Get("/reports/:reportId/compare", h.Compare)
	app.Post("/reports/:reportId/comments", h.Comment)
	app.Post("/reports/:reportId/transition", h.Transition)

	const without, with = "compliance:controls:read", "compliance:controls:read,incidents:read"
	create := func(perms, kind, supersedes string) (int, string) {
		status, body := callAs(t, app, perms, http.MethodPost, "/reports",
			map[string]any{"type": kind, "format": "pdf", "supersedes": supersedes})
		var rep struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal([]byte(body), &rep)
		return status, rep.ID
	}

	status, _ := create(without, "incident", "")
	require.Equal(t, http.StatusForbidden, status)
	status, _ = create(without, " incident ", "")
	require.Equal(t, http.StatusForbidden, status)
	status, incident := create(with, "incident", "")
	require.Equal(t, http.StatusAccepted, status)
	status, _ = create(without, "risk_register", incident)
	require.Equal(t, http.StatusForbidden, status, "superseding an incident report reads its lineage")
	status, register := create(without, "risk_register", "")
	require.Equal(t, http.StatusAccepted, status)
	// Mixed lineage: the newer version is an incident report.
	status, mixed := create(with, "incident", register)
	require.Equal(t, http.StatusAccepted, status)

	byID := []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/reports/" + incident, nil},
		{http.MethodGet, "/reports/" + incident + "/download", nil},
		{http.MethodGet, "/reports/" + incident + "/verify", nil},
		{http.MethodGet, "/reports/" + incident + "/versions", nil},
		{http.MethodGet, "/reports/" + incident + "/compare?with=" + incident, nil},
		{http.MethodGet, "/reports/" + register + "/compare?with=" + incident, nil},
		{http.MethodPost, "/reports/" + incident + "/comments", map[string]any{"body": "x"}},
		{http.MethodPost, "/reports/" + incident + "/transition", map[string]any{"to": "in_review"}},
		{http.MethodDelete, "/reports/" + incident, nil},
	}
	for _, r := range byID {
		status, body := callAs(t, app, without, r.method, r.path, r.body)
		assert.Equal(t, http.StatusForbidden, status, "%s %s: %s", r.method, r.path, body)
	}

	// Lists leave them out, total included.
	var list struct {
		Items []domain.Report `json:"items"`
		Total int             `json:"total"`
	}
	_, body := callAs(t, app, without, http.MethodGet, "/reports", nil)
	require.NoError(t, json.Unmarshal([]byte(body), &list))
	assert.Equal(t, 1, list.Total)
	require.Len(t, list.Items, 1)
	assert.Equal(t, register, list.Items[0].ID.String())
	_, body = callAs(t, app, without, http.MethodGet, "/reports?type=incident", nil)
	assert.Contains(t, body, `"total":0`)
	_, body = callAs(t, app, with, http.MethodGet, "/reports", nil)
	assert.Contains(t, body, `"total":3`)
	_, body = callAs(t, app, without, http.MethodGet, "/reports/"+register+"/versions", nil)
	assert.Contains(t, body, register)
	assert.NotContains(t, body, mixed)

	// The configurator does not offer what would be refused.
	_, body = callAs(t, app, without, http.MethodGet, "/reports/types", nil)
	assert.NotContains(t, body, `"type":"incident"`)
	_, body = callAs(t, app, with, http.MethodGet, "/reports/types", nil)
	assert.Contains(t, body, `"type":"incident"`)

	// Another organisation's report still reads as unknown, not as forbidden.
	foreign := permissionsApp(uuid.New())
	foreign.Get("/reports/:reportId", h.Get)
	status, _ = callAs(t, foreign, without, http.MethodGet, "/reports/"+incident, nil)
	assert.Equal(t, http.StatusNotFound, status)

	status, _ = callAs(t, app, with, http.MethodGet, "/reports/"+incident, nil)
	assert.Equal(t, http.StatusOK, status)
}

// oneRule stands in for the rule table, whose Postgres defaults sqlite refuses.
type oneRule struct {
	domain.AutomationRuleRepository
	rule *domain.AutomationRule
}

func (o oneRule) GetByID(_ context.Context, id, tenantID uuid.UUID) (*domain.AutomationRule, error) {
	if id != o.rule.ID || tenantID != o.rule.TenantID {
		return nil, nil
	}
	return o.rule, nil
}

// A dry run loads a real record, and its trace can be read again by id: both
// follow the record's own read permission.
func TestAutomationDryRun_NeedsIncidentsRead(t *testing.T) {
	db := setupIncidentDB(t)
	tenant := uuid.New()
	inc := &domain.Incident{TenantID: tenant.String(), Title: "secret-breach", Severity: "high", Status: "open"}
	require.NoError(t, db.Create(inc).Error)
	rule := &domain.AutomationRule{ID: uuid.New(), TenantID: tenant, Name: "r", Trigger: domain.TriggerIncidentCreated}
	engine := appauto.NewEngine(oneRule{rule: rule}, nil, nil, zerolog.Nop()).WithSubjectResolver(autoinfra.NewSubjectResolver(db))
	h := NewAutomationHandler(nil, nil, nil, nil, engine)
	app := permissionsApp(tenant)
	app.Post("/automation/rules/:id/dry-run", h.DryRunRule)
	app.Get("/automation/dry-runs/:id", h.GetDryRun)

	path := "/automation/rules/" + rule.ID.String() + "/dry-run"
	named := map[string]any{"subject_type": "incident", "subject_id": itoa(inc.ID)}
	manager := presetPerms(t, domain.BusinessRoleRiskManager)

	status, body := callAs(t, app, manager, http.MethodPost, path, named)
	assert.Equal(t, http.StatusForbidden, status, body)
	status, body = callAs(t, app, manager, http.MethodPost, path, map[string]any{})
	assert.Equal(t, http.StatusOK, status, body)
	assert.NotContains(t, body, "secret-breach")

	status, body = callAs(t, app, "automation:read,incidents:read", http.MethodPost, path, named)
	require.Equal(t, http.StatusOK, status, body)
	require.Contains(t, body, "secret-breach")
	var rep struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(body), &rep))
	status, body = callAs(t, app, manager, http.MethodGet, "/automation/dry-runs/"+rep.ID, nil)
	assert.Equal(t, http.StatusNotFound, status, body)
	status, _ = callAs(t, app, "automation:read,incidents:read", http.MethodGet, "/automation/dry-runs/"+rep.ID, nil)
	assert.Equal(t, http.StatusOK, status)
}

// The presets that open automation can read what a dry run may load, incidents
// aside: the guard takes nothing else away from them.
func TestAutomationPresets_KeepRisksAndVulnerabilities(t *testing.T) {
	for _, role := range domain.ListBusinessRoles() {
		perms := "," + presetPerms(t, role.Key) + ","
		if strings.Contains(perms, ",automation:read,") {
			assert.Contains(t, perms, ",risks:read,", string(role.Key))
			assert.Contains(t, perms, ",vulnerabilities:read,", string(role.Key))
		}
	}
}
