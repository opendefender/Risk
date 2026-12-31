// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/middleware"
	"github.com/opendefender/openrisk/internal/service"
)

// #1964 over HTTP: the audited request is refused with a reason, and a second
// person decides the downgrade.
func TestIncidentDowngradeRoutes(t *testing.T) {
	db := setupIncidentDB(t)
	h := NewIncidentHandler(service.NewIncidentService(db))
	tenant, asker, other := uuid.New(), uuid.New(), uuid.New()

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		uid, tid := uuid.MustParse(c.Get("X-User")), uuid.MustParse(c.Get("X-Tenant"))
		c.Locals("tenant_id", tid.String())
		c.Locals("user_id", uid.String())
		middleware.SetContext(c, &middleware.RequestContext{UserID: uid, OrganizationID: tid})
		return c.Next()
	})
	app.Post("/incidents", h.CreateIncident)
	app.Put("/incidents/:id", h.UpdateIncident)
	app.Post("/incidents/:id/severity-downgrade", h.RequestIncidentDowngrade)
	app.Post("/incidents/:id/severity-downgrade/decision", h.DecideIncidentDowngrade)

	do := func(tid, uid uuid.UUID, method, path string, body any) (int, map[string]any) {
		t.Helper()
		req := httptest.NewRequest(method, path, mustJSON(t, body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-User", uid.String())
		req.Header.Set("X-Tenant", tid.String())
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()
		raw, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		out := map[string]any{}
		require.NoError(t, json.Unmarshal(raw, &out), string(raw))
		return resp.StatusCode, out
	}

	status, created := do(tenant, asker, http.MethodPost, "/incidents", domain.IncidentCreateRequest{Title: "i", Severity: "critical"})
	require.Equal(t, 201, status)
	base := "/incidents/" + itoa(uint(created["id"].(float64)))

	status, body := do(tenant, asker, http.MethodPut, base, map[string]any{"severity": "medium", "status": "closed"})
	require.Equal(t, 400, status)
	require.Equal(t, service.ReasonDowngradeNeedsApproval, body["code"])
	require.NotEmpty(t, body["error"])

	ask := map[string]any{"severity": "medium", "reason": "false positive"}
	// Another tenant's incident answers like an unknown one.
	fs, fb := do(uuid.New(), other, http.MethodPost, base+"/severity-downgrade", ask)
	us, ub := do(tenant, other, http.MethodPost, "/incidents/99999/severity-downgrade", ask)
	require.Equal(t, 404, fs)
	require.Equal(t, us, fs)
	require.Equal(t, ub, fb)
	status, _ = do(tenant, uuid.Nil, http.MethodPost, base+"/severity-downgrade", ask)
	require.Equal(t, 401, status)

	status, body = do(tenant, asker, http.MethodPost, base+"/severity-downgrade", ask)
	require.Equal(t, 200, status)
	require.Equal(t, "medium", body["downgrade_to"])
	require.Equal(t, "critical", body["severity"])

	yes := map[string]any{"decision": "approve", "severity": "medium"}
	status, body = do(tenant, asker, http.MethodPost, base+"/severity-downgrade/decision", yes)
	require.Equal(t, 403, status)
	require.Equal(t, service.ReasonDowngradeSelfApproval, body["code"])
	status, _ = do(uuid.New(), other, http.MethodPost, base+"/severity-downgrade/decision", yes)
	require.Equal(t, 404, status)
	status, body = do(tenant, other, http.MethodPost, base+"/severity-downgrade/decision", yes)
	require.Equal(t, 200, status)
	require.Equal(t, "medium", body["severity"])
	require.Equal(t, "critical", body["peak_severity"])
}
