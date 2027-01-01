// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// setupRiskScoringRepo creates an in-memory SQLite DB with just enough schema
// (risks, assets, risk_assets) to exercise GetRisksByAssetID.
func setupRiskScoringRepo(t *testing.T) (*GormRiskRepository, *gorm.DB) {
	t.Helper()
	db, err := testdb.Open(t, sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	require.NoError(t, db.Exec(`
		CREATE TABLE risks (
			id TEXT PRIMARY KEY,
			tenant_id TEXT NOT NULL,
			probability REAL NOT NULL DEFAULT 0,
			impact REAL NOT NULL DEFAULT 0,
			score REAL NOT NULL DEFAULT 0,
			deleted_at DATETIME
		);
	`).Error)
	require.NoError(t, db.Exec(`
		CREATE TABLE assets (
			id TEXT PRIMARY KEY,
			tenant_id TEXT NOT NULL,
			criticality TEXT NOT NULL DEFAULT 'MEDIUM',
			deleted_at DATETIME
		);
	`).Error)
	require.NoError(t, db.Exec(`
		CREATE TABLE risk_assets (
			risk_id TEXT NOT NULL,
			asset_id TEXT NOT NULL
		);
	`).Error)

	return NewGormRiskRepository(db), db
}

func TestGetRisksByAssetID_ScansCriticalityWithoutError(t *testing.T) {
	// Regression test: the previous implementation scanned the assets.criticality
	// TEXT column (e.g. "HIGH") directly into a float64 field and would fail at
	// runtime with a scan type error. This must now succeed and return a
	// resolved numeric factor instead of the raw string.
	repo, db := setupRiskScoringRepo(t)
	ctx := context.Background()
	tenantID := uuid.New()
	riskID := uuid.New()
	assetID := uuid.New()

	require.NoError(t, db.Exec(`INSERT INTO risks (id, tenant_id, probability, impact, score) VALUES (?, ?, 0.5, 8.0, 4.0)`, riskID, tenantID).Error)
	require.NoError(t, db.Exec(`INSERT INTO assets (id, tenant_id, criticality) VALUES (?, ?, 'HIGH')`, assetID, tenantID).Error)
	require.NoError(t, db.Exec(`INSERT INTO risk_assets (risk_id, asset_id) VALUES (?, ?)`, riskID, assetID).Error)

	risks, err := repo.GetRisksByAssetID(ctx, assetID, tenantID)

	require.NoError(t, err)
	require.Len(t, risks, 1)
	assert.Equal(t, riskID, risks[0].ID)
	assert.Equal(t, 2.5, risks[0].AssetCriticality, "HIGH must resolve to its ScoreFactor(), not the raw string")
}

func TestGetRisksByAssetID_AveragesAcrossAllLinkedAssets(t *testing.T) {
	// A risk linked to two assets (one LOW=0.5, one CRITICAL=3.0) must use the
	// average of both factors (1.75), not just the factor of whichever asset
	// triggered the recalculation.
	repo, db := setupRiskScoringRepo(t)
	ctx := context.Background()
	tenantID := uuid.New()
	riskID := uuid.New()
	assetLow := uuid.New()
	assetCritical := uuid.New()

	require.NoError(t, db.Exec(`INSERT INTO risks (id, tenant_id, probability, impact, score) VALUES (?, ?, 0.5, 8.0, 4.0)`, riskID, tenantID).Error)
	require.NoError(t, db.Exec(`INSERT INTO assets (id, tenant_id, criticality) VALUES (?, ?, 'LOW')`, assetLow, tenantID).Error)
	require.NoError(t, db.Exec(`INSERT INTO assets (id, tenant_id, criticality) VALUES (?, ?, 'CRITICAL')`, assetCritical, tenantID).Error)
	require.NoError(t, db.Exec(`INSERT INTO risk_assets (risk_id, asset_id) VALUES (?, ?)`, riskID, assetLow).Error)
	require.NoError(t, db.Exec(`INSERT INTO risk_assets (risk_id, asset_id) VALUES (?, ?)`, riskID, assetCritical).Error)

	risks, err := repo.GetRisksByAssetID(ctx, assetCritical, tenantID)

	require.NoError(t, err)
	require.Len(t, risks, 1)
	assert.Equal(t, 1.75, risks[0].AssetCriticality)
}

func TestGetRisksByAssetID_NoLinkedRisks(t *testing.T) {
	repo, _ := setupRiskScoringRepo(t)

	risks, err := repo.GetRisksByAssetID(context.Background(), uuid.New(), uuid.New())

	require.NoError(t, err)
	assert.Empty(t, risks)
}

func TestGetRisksByAssetID_ScopedToTenant(t *testing.T) {
	repo, db := setupRiskScoringRepo(t)
	ctx := context.Background()
	tenantA := uuid.New()
	tenantB := uuid.New()
	riskID := uuid.New()
	assetID := uuid.New()

	require.NoError(t, db.Exec(`INSERT INTO risks (id, tenant_id, probability, impact, score) VALUES (?, ?, 0.5, 8.0, 4.0)`, riskID, tenantA).Error)
	require.NoError(t, db.Exec(`INSERT INTO assets (id, tenant_id, criticality) VALUES (?, ?, 'MEDIUM')`, assetID, tenantA).Error)
	require.NoError(t, db.Exec(`INSERT INTO risk_assets (risk_id, asset_id) VALUES (?, ?)`, riskID, assetID).Error)

	risks, err := repo.GetRisksByAssetID(ctx, assetID, tenantB)

	require.NoError(t, err)
	assert.Empty(t, risks, "a risk belonging to tenant A must not surface for tenant B")
}

// #2016: a deleted asset keeps its link row but no longer weighs on the score.
func TestGetRisksByAssetID_IgnoresDeletedAssets(t *testing.T) {
	repo, db := setupRiskScoringRepo(t)
	ctx := context.Background()
	tenantID := uuid.New()
	riskID := uuid.New()
	low, high := uuid.New(), uuid.New()

	require.NoError(t, db.Exec(`INSERT INTO risks (id, tenant_id, probability, impact, score) VALUES (?, ?, 0.9, 7.0, 9.45)`, riskID, tenantID).Error)
	require.NoError(t, db.Exec(`INSERT INTO assets (id, tenant_id, criticality) VALUES (?, ?, 'LOW')`, low, tenantID).Error)
	require.NoError(t, db.Exec(`INSERT INTO assets (id, tenant_id, criticality) VALUES (?, ?, 'HIGH')`, high, tenantID).Error)
	require.NoError(t, db.Exec(`INSERT INTO risk_assets (risk_id, asset_id) VALUES (?, ?), (?, ?)`, riskID, low, riskID, high).Error)

	softDelete := func(id uuid.UUID) {
		t.Helper()
		require.NoError(t, db.Exec(`UPDATE assets SET deleted_at = CURRENT_TIMESTAMP WHERE id = ? AND tenant_id = ?`, id, tenantID).Error)
	}

	softDelete(low)
	risks, err := repo.GetRisksByAssetID(ctx, low, tenantID)
	require.NoError(t, err)
	require.Len(t, risks, 1, "the risk is still found from the deleted asset")
	assert.Equal(t, 2.5, risks[0].AssetCriticality, "only the remaining asset counts")

	softDelete(high)
	risks, err = repo.GetRisksByAssetID(ctx, high, tenantID)
	require.NoError(t, err)
	require.Len(t, risks, 1)
	assert.Equal(t, 1.0, risks[0].AssetCriticality, "no live asset: neutral factor")
}

func TestGetRisksByAssetID_IgnoresForeignAssetsAndDeletedRisks(t *testing.T) {
	repo, db := setupRiskScoringRepo(t)
	ctx := context.Background()
	tenantID := uuid.New()
	live, gone := uuid.New(), uuid.New()
	mine, foreign := uuid.New(), uuid.New()

	require.NoError(t, db.Exec(`INSERT INTO risks (id, tenant_id, probability, impact, score) VALUES (?, ?, 0.5, 8.0, 4.0)`, live, tenantID).Error)
	require.NoError(t, db.Exec(`INSERT INTO risks (id, tenant_id, probability, impact, score, deleted_at) VALUES (?, ?, 0.5, 8.0, 4.0, CURRENT_TIMESTAMP)`, gone, tenantID).Error)
	require.NoError(t, db.Exec(`INSERT INTO assets (id, tenant_id, criticality) VALUES (?, ?, 'LOW')`, mine, tenantID).Error)
	require.NoError(t, db.Exec(`INSERT INTO assets (id, tenant_id, criticality) VALUES (?, ?, 'CRITICAL')`, foreign, uuid.New()).Error)
	require.NoError(t, db.Exec(`INSERT INTO risk_assets (risk_id, asset_id) VALUES (?, ?), (?, ?), (?, ?)`, live, mine, live, foreign, gone, mine).Error)

	risks, err := repo.GetRisksByAssetID(ctx, mine, tenantID)
	require.NoError(t, err)
	require.Len(t, risks, 1, "a deleted risk is not rescored")
	assert.Equal(t, live, risks[0].ID)
	assert.Equal(t, 0.5, risks[0].AssetCriticality, "another tenant's asset does not weigh on the score")
}
