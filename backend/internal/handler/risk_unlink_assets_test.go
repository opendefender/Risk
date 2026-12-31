// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/application/risk"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/audittrail"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/middleware"
	"github.com/opendefender/openrisk/pkg/crq"
)

// linkRecorder keeps the asset links an update asked for.
type linkRecorder struct {
	risk.RiskAssetStore
	saved [][]*domain.Asset
}

func (l *linkRecorder) SaveWithAssets(_ context.Context, _ *domain.Risk, assets []*domain.Asset, _ bool) error {
	l.saved = append(l.saved, assets)
	return nil
}

// tenantAssetT adds what the asset preload filters on to the shared test table.
type tenantAssetT struct {
	TenantID  uuid.UUID
	DeletedAt *time.Time
}

func (tenantAssetT) TableName() string { return "assets" }

// #1976: taking the last asset off a risk sends []. The server read it as "no
// change", answered 200 and kept the link and its weight on the score.
func TestUpdateRisk_EmptyAssetListUnlinks(t *testing.T) {
	h := newTenantRiskApp(t)
	h.as(uuid.New())
	id := h.createRisk(t, "Fuite de données")

	links := &linkRecorder{}
	repo := repository.NewGormRiskRepository(h.db)
	rh := NewRiskHandler(nil, nil, nil, risk.NewUpdateRiskUseCase(repo).WithAssets(links), nil, nil, nil, nil,
		crq.NewQuantifier(0, crq.Reference{}))
	trail := audittrail.NewCollector()
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		middleware.SetContext(c, &middleware.RequestContext{UserID: uuid.New(), OrganizationID: *h.acting})
		c.SetUserContext(audittrail.WithCollector(c.UserContext(), trail))
		return c.Next()
	})
	app.Patch("/risks/:id", rh.UpdateRisk)
	patch := func(body string) {
		req := httptest.NewRequest(http.MethodPatch, "/risks/"+id, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res, err := app.Test(req, -1)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, res.StatusCode)
	}

	patch(`{"description":"une autre"}`)
	assert.Empty(t, links.saved, "no list sent: the links are left alone")

	// Link one, so that removing it changes something.
	asset := uuid.New()
	require.NoError(t, h.db.Migrator().AddColumn(&tenantAssetT{}, "TenantID"))
	require.NoError(t, h.db.Migrator().AddColumn(&tenantAssetT{}, "DeletedAt"))
	require.NoError(t, h.db.Exec(`INSERT INTO assets (id, tenant_id, name) VALUES (?, ?, 'Core')`, asset, *h.acting).Error)
	require.NoError(t, h.db.Exec(`INSERT INTO risk_assets (risk_id, asset_id) VALUES (?, ?)`, id, asset).Error)
	patch(`{"asset_ids":[]}`)
	require.Len(t, links.saved, 1)
	assert.Empty(t, links.saved[0])

	entry := &domain.AuditEvent{EntityID: id}
	trail.ApplyNotes(entry)
	assert.Equal(t, []string{asset.String()}, entry.Before["asset_ids"], "the trail names what was removed")
	assert.Equal(t, []string{}, entry.After["asset_ids"])
}
