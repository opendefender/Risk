// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
)

// #1972: a rename answered 200 and wrote title only. The register, the sheet and
// the export show name, so the user kept reading the old title.

func (h *tenantRiskApp) storedNames(t *testing.T, id string) (name, title string) {
	t.Helper()
	var row struct{ Name, Title string }
	require.NoError(t, h.db.Raw(`SELECT name, title FROM risks WHERE id = ?`, id).Scan(&row).Error)
	return row.Name, row.Title
}

func TestRenameRisk_Success(t *testing.T) {
	h := newTenantRiskApp(t)
	h.as(uuid.New())
	id := h.createRisk(t, "Old title")

	code, body := h.do(t, http.MethodPatch, "/api/v1/risks/"+id, map[string]any{"title": "New title"})
	require.Equal(t, http.StatusOK, code, "%v", body)
	assert.Equal(t, "New title", body["title"])
	assert.Equal(t, "New title", body["name"])

	name, title := h.storedNames(t, id)
	assert.Equal(t, "New title", name)
	assert.Equal(t, "New title", title)

	// Reload.
	code, body = h.do(t, http.MethodGet, "/api/v1/risks/"+id, nil)
	require.Equal(t, http.StatusOK, code)
	assert.Equal(t, "New title", body["name"])
}

// A row that already differed is healed by any save, not only by a rename.
func TestUpdateRisk_HealsARowWhoseNamesDiffer(t *testing.T) {
	h := newTenantRiskApp(t)
	h.as(uuid.New())
	id := h.createRisk(t, "Old title")
	require.NoError(t, h.db.Exec(`UPDATE risks SET title = 'Typed last' WHERE id = ?`, id).Error)

	code, body := h.do(t, http.MethodPatch, "/api/v1/risks/"+id, map[string]any{"description": "changed"})
	require.Equal(t, http.StatusOK, code, "%v", body)

	name, title := h.storedNames(t, id)
	assert.Equal(t, "Typed last", name)
	assert.Equal(t, "Typed last", title)
}

func TestRenameRisk_NotFound(t *testing.T) {
	h := newTenantRiskApp(t)
	h.as(uuid.New())
	code, _ := h.do(t, http.MethodPatch, "/api/v1/risks/"+uuid.NewString(), map[string]any{"title": "x"})
	assert.Equal(t, http.StatusNotFound, code)
}

// Another organization's member gets the same 404 as for an unknown risk.
func TestRenameRisk_Unauthorized(t *testing.T) {
	h := newTenantRiskApp(t)
	h.as(uuid.New())
	id := h.createRisk(t, "Old title")

	h.as(uuid.New())
	code, _ := h.do(t, http.MethodPatch, "/api/v1/risks/"+id, map[string]any{"title": "Hijacked"})
	assert.Equal(t, http.StatusNotFound, code)

	name, title := h.storedNames(t, id)
	assert.Equal(t, "Old title", name)
	assert.Equal(t, "Old title", title)
}

func TestRiskTitle_BlankIsRefused(t *testing.T) {
	h := newTenantRiskApp(t)
	h.as(uuid.New())
	id := h.createRisk(t, "Old title")

	code, _ := h.do(t, http.MethodPatch, "/api/v1/risks/"+id, map[string]any{"title": "   "})
	assert.Equal(t, http.StatusBadRequest, code)
	code, _ = h.do(t, http.MethodPost, "/api/v1/risks", map[string]any{"title": "   ", "impact": 5, "probability": 0.4})
	assert.Equal(t, http.StatusBadRequest, code)

	name, title := h.storedNames(t, id)
	assert.Equal(t, "Old title", name)
	assert.Equal(t, "Old title", title)
}

func TestRenameRisk_TrimsTheTitle(t *testing.T) {
	h := newTenantRiskApp(t)
	h.as(uuid.New())
	id := h.createRisk(t, "Old title")

	code, body := h.do(t, http.MethodPatch, "/api/v1/risks/"+id, map[string]any{"title": "  New title "})
	require.Equal(t, http.StatusOK, code, "%v", body)
	assert.Equal(t, "New title", body["title"])
	assert.Equal(t, "New title", body["name"])
}

// A blank title stored before the check must not wipe a usable name.
func TestUpdateRisk_BlankStoredTitleTakesTheName(t *testing.T) {
	h := newTenantRiskApp(t)
	h.as(uuid.New())
	id := h.createRisk(t, "Old title")
	require.NoError(t, h.db.Exec(`UPDATE risks SET title = '  ' WHERE id = ?`, id).Error)

	code, body := h.do(t, http.MethodPatch, "/api/v1/risks/"+id, map[string]any{"description": "changed"})
	require.Equal(t, http.StatusOK, code, "%v", body)

	name, title := h.storedNames(t, id)
	assert.Equal(t, "Old title", name)
	assert.Equal(t, "Old title", title)
}

// The incident sync updates its risk from a struct, a write whose save hook
// runs on the row it read and not on the new values.
func TestSyncedRisk_RetitleKeepsTheNamesEqual(t *testing.T) {
	h := newTenantRiskApp(t)
	tenant := uuid.New()
	synced := func(title string) *domain.Risk {
		return &domain.Risk{ID: uuid.New(), OrganizationID: tenant, TenantID: tenant, Title: title, Source: "THEHIVE", ExternalID: "case-1", Impact: 5, Probability: 0.5}
	}
	first := synced("[INCIDENT] one")
	require.NoError(t, repository.CreateRiskIfNotExists(context.Background(), first))
	require.NoError(t, repository.CreateRiskIfNotExists(context.Background(), synced("[INCIDENT] two")))

	name, title := h.storedNames(t, first.ID.String())
	assert.Equal(t, "[INCIDENT] two", title)
	assert.Equal(t, "[INCIDENT] two", name)
}
