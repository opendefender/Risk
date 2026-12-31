// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/application/risk"
	"github.com/opendefender/openrisk/internal/domain"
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
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		middleware.SetContext(c, &middleware.RequestContext{UserID: uuid.New(), OrganizationID: *h.acting})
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

	patch(`{"asset_ids":[]}`)
	require.Len(t, links.saved, 1)
	assert.Empty(t, links.saved[0])
}
