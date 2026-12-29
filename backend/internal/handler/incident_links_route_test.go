// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/sqliteschema"
)

// #1933: PUT /incidents/:id/links over HTTP, and the linked-record filters of
// GET /incidents the asset and risk sheets read.
func TestIncidentLinksRoute(t *testing.T) {
	db := setupIncidentDB(t)
	require.NoError(t, db.Exec(`CREATE TABLE risks (id TEXT PRIMARY KEY)`).Error)
	require.NoError(t, sqliteschema.Reconcile(db, "risks", &domain.Risk{}))
	require.NoError(t, db.Exec(`CREATE TABLE risk_histories (id TEXT PRIMARY KEY, risk_id TEXT, score REAL, impact INTEGER, probability INTEGER, status TEXT, changed_by TEXT, change_type TEXT, created_at DATETIME)`).Error)
	require.NoError(t, db.Exec(`CREATE TABLE assets (id TEXT PRIMARY KEY)`).Error)
	require.NoError(t, sqliteschema.Reconcile(db, "assets", &domain.Asset{}))
	require.NoError(t, db.Exec(`CREATE TABLE controls (id TEXT PRIMARY KEY, tenant_id TEXT, name TEXT, deleted_at DATETIME)`).Error)

	tenant, other := uuid.New(), uuid.New()
	own := &domain.Risk{ID: uuid.New(), TenantID: tenant, Title: "own"}
	foreign := &domain.Risk{ID: uuid.New(), TenantID: other, Title: "foreign"}
	require.NoError(t, db.Create(own).Error)
	require.NoError(t, db.Create(foreign).Error)
	app := buildIncidentApp(t, db, tenant)

	do := func(method, path string, body any) (int, string) {
		var req *http.Request
		if body != nil {
			req = httptest.NewRequest(method, path, mustJSON(t, body))
			req.Header.Set("Content-Type", "application/json")
		} else {
			req = httptest.NewRequest(method, path, nil)
		}
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer func() { _ = resp.Body.Close() }()
		b, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		return resp.StatusCode, string(b)
	}

	status, body := do(http.MethodPost, "/incidents", map[string]any{
		"title": "i", "description": "d", "incident_type": "breach", "severity": "high",
	})
	require.Equal(t, 201, status, body)
	var created struct {
		ID uint `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(body), &created))
	links := fmt.Sprintf("/incidents/%d/links", created.ID)

	// Success: the response names the link.
	status, body = do(http.MethodPut, links, map[string]any{"risk_ids": []string{own.ID.String()}})
	require.Equal(t, 200, status, body)
	var got domain.Incident
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	require.Equal(t, "own", got.Links.Risks[0].Label)

	// Not found: a foreign risk answers like an unknown one, and an unknown
	// incident is a 404 too.
	fStatus, fBody := do(http.MethodPut, links, map[string]any{"risk_ids": []string{foreign.ID.String()}})
	uStatus, uBody := do(http.MethodPut, links, map[string]any{"risk_ids": []string{uuid.NewString()}})
	require.Equal(t, 404, fStatus)
	require.Equal(t, 404, uStatus)
	require.Equal(t, uBody, fBody)
	status, _ = do(http.MethodPut, "/incidents/9999/links", map[string]any{"risk_ids": []string{own.ID.String()}})
	require.Equal(t, 404, status)
	status, _ = do(http.MethodPut, links, map[string]any{"asset_ids": []string{"nope"}})
	require.Equal(t, 400, status)

	// The detail read carries the named links.
	status, body = do(http.MethodGet, fmt.Sprintf("/incidents/%d", created.ID), nil)
	require.Equal(t, 200, status)
	require.Contains(t, body, `"links"`)

	// The risk sheet's filter.
	status, body = do(http.MethodGet, "/incidents?risk_id="+own.ID.String(), nil)
	require.Equal(t, 200, status)
	require.Contains(t, body, `"total":1`)
	status, body = do(http.MethodGet, "/incidents?risk_id="+foreign.ID.String(), nil)
	require.Equal(t, 200, status)
	require.Contains(t, body, `"total":0`)
	status, _ = do(http.MethodGet, "/incidents?asset_id=not-a-uuid", nil)
	require.Equal(t, 400, status)

	// Another tenant cannot touch it.
	otherApp := buildIncidentApp(t, db, other)
	req := httptest.NewRequest(http.MethodPut, links, mustJSON(t, map[string]any{"risk_ids": []string{}}))
	req.Header.Set("Content-Type", "application/json")
	resp, err := otherApp.Test(req)
	require.NoError(t, err)
	_ = resp.Body.Close()
	require.Equal(t, 404, resp.StatusCode)
}
