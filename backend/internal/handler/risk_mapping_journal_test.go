// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/application/risk"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/middleware"
)

type journalAppender struct{ events []*domain.AuditEvent }

func (a *journalAppender) Append(_ context.Context, e *domain.AuditEvent) error {
	a.events = append(a.events, e)
	return nil
}

type journalMappings struct {
	domain.RiskControlMappingRepository
	rows []domain.RiskControlMapping
}

func (m *journalMappings) Exists(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, *uuid.UUID) (bool, error) {
	return false, nil
}
func (m *journalMappings) Create(_ context.Context, row *domain.RiskControlMapping) error {
	row.ID = uuid.New()
	row.FrameworkName, row.ControlCode = "COBAC R-2016/04", "ART-12"
	m.rows = append(m.rows, *row)
	return nil
}
func (m *journalMappings) ListByRisk(context.Context, uuid.UUID, uuid.UUID) ([]domain.RiskControlMapping, error) {
	return m.rows, nil
}
func (m *journalMappings) Delete(context.Context, uuid.UUID, uuid.UUID) error { return nil }

type journalRisks struct {
	domain.RiskRepository
	risk domain.Risk
}

func (r *journalRisks) GetByID(_ context.Context, id, tenant uuid.UUID) (*domain.Risk, error) {
	if id != r.risk.ID || tenant != r.risk.TenantID {
		return nil, nil
	}
	return &r.risk, nil
}

// #1976: through the real middleware and routes, linking and unlinking a control
// leaves one entry each, on the risk, naming both records.
func TestRiskMapping_JournalNamesTheRiskAndTheControl(t *testing.T) {
	tenant := uuid.New()
	r := domain.Risk{ID: uuid.New(), TenantID: tenant, Title: "Panne du lien télécom"}
	mappings := &journalMappings{}
	h := NewRiskTaxonomyHandler(nil, risk.NewControlMappingUseCase(mappings, &journalRisks{risk: r}))
	trail := &journalAppender{}

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		middleware.SetContext(c, &middleware.RequestContext{UserID: uuid.New(), OrganizationID: tenant})
		return c.Next()
	})
	app.Use(middleware.AuditMutations(trail))
	app.Post("/api/v1/risks/:id/control-mappings", h.CreateRiskMapping)
	app.Delete("/api/v1/risks/:id/control-mappings/:mappingId", h.DeleteRiskMapping)

	base := "/api/v1/risks/" + r.ID.String() + "/control-mappings"
	req := httptest.NewRequest("POST", base, strings.NewReader(`{"framework_id":"`+uuid.NewString()+`"}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 201, res.StatusCode)
	res, err = app.Test(httptest.NewRequest("DELETE", base+"/"+mappings.rows[0].ID.String(), nil))
	require.NoError(t, err)
	require.Equal(t, 204, res.StatusCode)

	require.Len(t, trail.events, 2)
	for i, field := range []string{domain.AuditFieldLinkedControl, domain.AuditFieldUnlinkedControl} {
		e := trail.events[i]
		require.Equal(t, domain.AuditActionUpdate, e.Action)
		require.Equal(t, "risk", e.EntityType)
		require.Equal(t, r.ID.String(), e.EntityID)
		require.Equal(t, r.Title, e.After["title"])
		require.Equal(t, "COBAC R-2016/04 · ART-12", e.After[field])
	}
}
