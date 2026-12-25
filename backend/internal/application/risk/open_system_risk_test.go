// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package risk

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/opendefender/openrisk/internal/domain"
	pkgscoring "github.com/opendefender/openrisk/pkg/scoring"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// failingAssetStore refuses the lookup, to tell a broken store from a missing
// asset.
type failingAssetStore struct{ fakeAssetStore }

func (f *failingAssetStore) FindByIDs(context.Context, uuid.UUID, []uuid.UUID) ([]*domain.Asset, error) {
	return nil, errors.New("database is down")
}

// #1748 — a risk the product opens by itself takes score, band and level from
// the engine, with its asset linked.
func TestOpenSystemRisk_Success(t *testing.T) {
	tenant := uuid.New()
	cases := []struct {
		name      string
		crit      domain.AssetCriticality // "" = no asset
		prob      float64
		impact    float64
		wantScore float64
		wantBand  domain.CriticalityLevel
		wantLevel string
	}{
		{"low asset", domain.CriticalityLow, 0.55, 7.5, 2.063, "medium", "MEDIUM"},
		{"critical asset", domain.CriticalityCritical, 0.55, 7.5, 12.375, "critical", "CRITICAL"},
		{"no asset: the asset term is 1.0", "", 0.55, 7.5, 4.125, "high", "HIGH"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &fakeAssetStore{}
			var assetID *uuid.UUID
			if tc.crit != "" {
				id := store.add(tenant, tc.crit)
				assetID = &id
			}
			r := &domain.Risk{ID: uuid.New(), Title: "t", Probability: tc.prob, Impact: tc.impact}

			err := NewOpenSystemRiskUseCase(store, pkgscoring.NewEngine()).
				Execute(context.Background(), tenant, r, assetID)
			require.NoError(t, err)

			require.Equal(t, 1, store.calls)
			assert.True(t, store.created)
			assert.Equal(t, tenant, store.saved.TenantID)
			assert.Equal(t, tenant, store.saved.OrganizationID)
			assert.InDelta(t, tc.wantScore, store.saved.Score, 1e-9)
			assert.Equal(t, tc.wantBand, store.saved.Criticality)
			assert.Equal(t, tc.wantLevel, store.saved.Level)
			if assetID == nil {
				assert.Nil(t, store.saved.AssetID)
				assert.Empty(t, store.linked)
			} else {
				require.NotNil(t, store.saved.AssetID)
				assert.Equal(t, *assetID, *store.saved.AssetID)
				require.Len(t, store.linked, 1)
				assert.Equal(t, *assetID, store.linked[0].ID)
			}
			assertConsistent(t, tenant, store.saved)
		})
	}
}

// The database keeps impact to one decimal, so the score is computed on the
// value that is stored, not on the raw one.
func TestOpenSystemRisk_ScoresTheStoredImpact(t *testing.T) {
	tenant := uuid.New()
	store := &fakeAssetStore{}
	id := store.add(tenant, domain.CriticalityCritical)
	r := &domain.Risk{ID: uuid.New(), Title: "t", Probability: 0.9, Impact: 7.86}

	require.NoError(t, NewOpenSystemRiskUseCase(store, pkgscoring.NewEngine()).
		Execute(context.Background(), tenant, r, &id))

	assert.Equal(t, 7.9, store.saved.Impact)
	assert.InDelta(t, 21.33, store.saved.Score, 1e-9, "0.9 x 7.9 x 3.0, not 0.9 x 7.86 x 3.0")
}

func TestOpenSystemRisk_NotFound(t *testing.T) {
	tenant, other := uuid.New(), uuid.New()
	store := &fakeAssetStore{}
	foreign := store.add(other, domain.CriticalityCritical)
	for name, id := range map[string]uuid.UUID{
		"unknown asset":          uuid.New(),
		"another tenant's asset": foreign,
		"nil asset id":           uuid.Nil,
	} {
		t.Run(name, func(t *testing.T) {
			stale := uuid.New()
			r := &domain.Risk{
				ID: uuid.New(), Title: "t", Probability: 0.5, Impact: 5,
				AssetID: &stale, Assets: []*domain.Asset{{ID: stale}},
			}
			err := NewOpenSystemRiskUseCase(store, pkgscoring.NewEngine()).
				Execute(context.Background(), tenant, r, &id)

			require.ErrorIs(t, err, domain.ErrNotFound)
			assert.Zero(t, store.calls, "nothing is written")
			assert.Nil(t, r.AssetID)
			assert.Empty(t, r.Assets)
		})
	}
}

func TestOpenSystemRisk_Unauthorized(t *testing.T) {
	store := &fakeAssetStore{}
	id := store.add(uuid.New(), domain.CriticalityHigh)
	r := &domain.Risk{ID: uuid.New(), Title: "t", Probability: 0.5, Impact: 5}

	err := NewOpenSystemRiskUseCase(store, pkgscoring.NewEngine()).
		Execute(context.Background(), uuid.Nil, r, &id)

	require.ErrorIs(t, err, domain.ErrForbidden)
	assert.Zero(t, store.calls)
}

func TestOpenSystemRisk_EngineRefusalWritesNothing(t *testing.T) {
	tenant := uuid.New()
	for name, terms := range map[string]struct{ p, i float64 }{
		"probability above 1": {1.5, 5},
		"impact above 10":     {0.5, 11},
	} {
		t.Run(name, func(t *testing.T) {
			store := &fakeAssetStore{}
			id := store.add(tenant, domain.CriticalityHigh)
			r := &domain.Risk{ID: uuid.New(), Title: "t", Probability: terms.p, Impact: terms.i}

			err := NewOpenSystemRiskUseCase(store, pkgscoring.NewEngine()).
				Execute(context.Background(), tenant, r, &id)

			require.Error(t, err)
			assert.NotErrorIs(t, err, domain.ErrNotFound)
			assert.Zero(t, store.calls)
		})
	}
}

// A store that fails is not a missing asset: automation must not take it as a
// reason to open the risk with no asset.
func TestOpenSystemRisk_StoreFailureIsNotNotFound(t *testing.T) {
	id := uuid.New()
	err := NewOpenSystemRiskUseCase(&failingAssetStore{}, pkgscoring.NewEngine()).
		Execute(context.Background(), uuid.New(), &domain.Risk{Probability: 0.5, Impact: 5}, &id)

	require.Error(t, err)
	assert.NotErrorIs(t, err, domain.ErrNotFound)
}
