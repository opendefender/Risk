// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

// Package systemrisktest is the fixture of the paths that open a risk by
// themselves (#1748): the same scenario runs on sqlite everywhere and on
// PostgreSQL when DATABASE_URL points at a migrated database.
package systemrisktest

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/opendefender/openrisk/internal/application/risk"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/testsupport/sqliteschema"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
	"github.com/opendefender/openrisk/pkg/scoring"
)

func silent() *gorm.Config { return &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)} }

// SQLite opens an in-memory database with the tables an opened risk touches.
func SQLite(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := testdb.Open(t, sqlite.Open("file:systemrisk_"+uuid.NewString()+"?mode=memory&cache=private"), silent())
	require.NoError(t, err)
	for table, model := range map[string]any{
		"risks":           &domain.Risk{},
		"assets":          &domain.Asset{},
		"risk_histories":  &domain.RiskHistory{},
		"mitigations":     &domain.Mitigation{},
		"risk_categories": &domain.RiskCategory{},
	} {
		// tenant: schema statement on a private in-memory database, it reads no row.
		require.NoError(t, db.Exec("CREATE TABLE "+table+" (id TEXT PRIMARY KEY)").Error)
		require.NoError(t, sqliteschema.Reconcile(db, table, model))
	}
	// tenant: schema statement; risk_assets has no tenant_id column.
	require.NoError(t, db.Exec("CREATE TABLE risk_assets (risk_id TEXT NOT NULL, asset_id TEXT NOT NULL, PRIMARY KEY (risk_id, asset_id))").Error)
	return db
}

// Postgres runs fn in a transaction that is rolled back. It skips the test when
// DATABASE_URL is not set.
func Postgres(t *testing.T, fn func(db *gorm.DB)) {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	db, err := testdb.Open(t, postgres.Open(dsn), silent())
	require.NoError(t, err)
	rollback := errors.New("rollback")
	require.ErrorIs(t, db.Transaction(func(tx *gorm.DB) error {
		fn(tx)
		return rollback
	}), rollback)
}

// Opener is the use case wired as the server wires it.
func Opener(db *gorm.DB) *risk.OpenSystemRiskUseCase {
	return risk.NewOpenSystemRiskUseCase(repository.NewGormRiskAssetStore(db), scoring.NewEngine())
}

// Asset creates an asset of the tenant.
func Asset(t *testing.T, db *gorm.DB, tenant uuid.UUID, crit domain.AssetCriticality) uuid.UUID {
	t.Helper()
	a := &domain.Asset{ID: uuid.New(), TenantID: tenant, Name: "a-" + uuid.NewString()[:8], Type: "server", Criticality: crit}
	require.NoError(t, db.Create(a).Error)
	return a.ID
}

// UnusableAssets returns ids no risk of tenant may be linked to: another
// tenant's asset, a deleted one and one that never existed.
func UnusableAssets(t *testing.T, db *gorm.DB, tenant uuid.UUID) map[string]uuid.UUID {
	t.Helper()
	deleted := Asset(t, db, tenant, domain.CriticalityCritical)
	require.NoError(t, db.Where("id = ? AND tenant_id = ?", deleted, tenant).Delete(&domain.Asset{}).Error)
	return map[string]uuid.UUID{
		"another tenant's asset": Asset(t, db, uuid.New(), domain.CriticalityCritical),
		"deleted asset":          deleted,
		"unknown asset":          uuid.New(),
	}
}

// RiskCount is the number of risks the tenant has.
func RiskCount(t *testing.T, db *gorm.DB, tenant uuid.UUID) int64 {
	t.Helper()
	var n int64
	require.NoError(t, db.Model(&domain.Risk{}).Where("tenant_id = ?", tenant).Count(&n).Error)
	return n
}

// AssertStored re-reads the risk and requires what pkg/scoring gives for the
// stored probability, impact and linked asset: score, band, level, both forms
// of the link, and a score working that agrees. assetID nil means no asset.
func AssertStored(t *testing.T, db *gorm.DB, tenant, riskID uuid.UUID, assetID *uuid.UUID) *domain.Risk {
	t.Helper()
	ctx := context.Background()
	repo := repository.NewGormRiskRepository(db)
	r, err := repo.GetByID(ctx, riskID, tenant)
	require.NoError(t, err)
	require.NotNil(t, r)

	factor := domain.NoAssetCriticalityFactor
	var links []string
	// tenant: risk_assets has no tenant_id; riskID was just read under tenant.
	require.NoError(t, db.Table("risk_assets").Where("risk_id = ?", riskID).Pluck("asset_id", &links).Error)
	if assetID == nil {
		assert.Nil(t, r.AssetID, "asset_id")
		assert.Empty(t, links, "risk_assets")
	} else {
		require.NotNil(t, r.AssetID, "asset_id")
		assert.Equal(t, *assetID, *r.AssetID)
		assert.Equal(t, []string{assetID.String()}, links, "risk_assets")
		require.Len(t, r.Assets, 1)
		factor = r.Assets[0].Criticality.ScoreFactor()
	}

	want, err := scoring.NewEngine().Breakdown(r.Probability, r.Impact, factor, nil)
	require.NoError(t, err)
	assert.InDelta(t, want.Score, r.Score, 1e-9, "stored score for P=%v I=%v factor=%v", r.Probability, r.Impact, factor)
	assert.Equal(t, string(want.Criticality), string(r.Criticality), "criticality")
	assert.Equal(t, strings.ToUpper(string(want.Criticality)), r.Level, "level")

	w, err := risk.NewGetScoreWorkingUseCase(repo, nil, scoring.NewEngine()).Execute(ctx, tenant, riskID, false)
	require.NoError(t, err)
	assert.True(t, w.Consistent, "score working: stored %.3f, computed %.3f", w.Stored, w.Computed)
	assert.Len(t, w.Assets, len(links), "score working lists the linked asset")
	return r
}

// AssertRescored changes the asset's criticality and recalculates the risks
// linked to it, with the query and the write the score worker uses.
func AssertRescored(t *testing.T, db *gorm.DB, tenant, riskID, assetID uuid.UUID, to domain.AssetCriticality) {
	t.Helper()
	ctx := context.Background()
	repo := repository.NewGormRiskRepository(db)
	require.NoError(t, db.Model(&domain.Asset{}).Where("id = ? AND tenant_id = ?", assetID, tenant).
		UpdateColumn("criticality", to).Error)

	linked, err := repo.GetRisksByAssetID(ctx, assetID, tenant)
	require.NoError(t, err)
	require.Len(t, linked, 1, "the risk is found from its asset")
	require.Equal(t, riskID, linked[0].ID)

	b, err := scoring.NewEngine().Breakdown(linked[0].Probability, linked[0].Impact, linked[0].AssetCriticality, nil)
	require.NoError(t, err)
	require.NoError(t, repo.UpdateScore(ctx, riskID, tenant, b.Score, string(b.Criticality)))

	r, err := repo.GetByID(ctx, riskID, tenant)
	require.NoError(t, err)
	want, err := scoring.NewEngine().Calculate(r.Probability, r.Impact, to.ScoreFactor())
	require.NoError(t, err)
	assert.InDelta(t, want, r.Score, 1e-9, "rescored with the new factor")
}
