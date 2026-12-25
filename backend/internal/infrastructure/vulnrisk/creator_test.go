// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package vulnrisk

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/systemrisktest"
)

// finding gives probability 0.55 and impact 7.5: 4.125 with no asset.
func finding(cve string, asset uuid.UUID) *domain.Vulnerability {
	return &domain.Vulnerability{
		ID: uuid.New(), CVEID: cve, Title: "flaw", Severity: "high", CVSSScore: 7.5, AssetID: &asset,
	}
}

// scenarioOpen covers #1748 for the vulnerability rule: the stored figures, the
// link, the draft state, no duplicate and the rescoring when the asset's
// criticality changes.
func scenarioOpen(t *testing.T, db *gorm.DB) {
	ctx := context.Background()
	for _, tc := range []struct {
		crit, then domain.AssetCriticality
		cve        string // "" = deduplicated by name
		score      float64
		band       string
	}{
		{domain.CriticalityLow, domain.CriticalityHigh, "CVE-2026-1748", 2.063, "medium"},
		{domain.CriticalityCritical, domain.CriticalityLow, "", 12.375, "critical"},
	} {
		tenant := uuid.New()
		asset := systemrisktest.Asset(t, db, tenant, tc.crit)
		creator := NewRiskCreator(db, systemrisktest.Opener(db))
		v := finding(tc.cve, asset)

		id, err := creator.ProposeFromVulnerability(ctx, tenant, v, "rule said so")
		require.NoError(t, err)
		r := systemrisktest.AssertStored(t, db, tenant, id, &asset)
		assert.InDelta(t, tc.score, r.Score, 1e-9, "%s asset", tc.crit)
		assert.Equal(t, tc.band, string(r.Criticality))
		assert.Equal(t, domain.StateDraft, r.LifecycleState, "a rule only proposes")
		assert.Equal(t, domain.StatusDraft, r.Status, "a proposal is not open work")
		assert.Equal(t, domain.StateDraft.DerivedPhase(), r.LifecyclePhase)
		assert.Equal(t, domain.SourceScanAuto, r.Source)
		assert.Equal(t, "rule said so", r.SourceRuleReason)

		again, err := creator.ProposeFromVulnerability(ctx, tenant, v, "rule said so")
		require.NoError(t, err)
		assert.Equal(t, id, again)
		assert.Equal(t, int64(1), systemrisktest.RiskCount(t, db, tenant))

		systemrisktest.AssertRescored(t, db, tenant, id, asset, tc.then)
	}
}

func scenarioUnusableAsset(t *testing.T, db *gorm.DB) {
	tenant := uuid.New()
	creator := NewRiskCreator(db, systemrisktest.Opener(db))
	for name, asset := range systemrisktest.UnusableAssets(t, db, tenant) {
		id, err := creator.ProposeFromVulnerability(context.Background(), tenant, finding("CVE-2026-1748", asset), "r")
		require.ErrorIs(t, err, domain.ErrNotFound, name)
		assert.Equal(t, uuid.Nil, id, name)
	}
	assert.Zero(t, systemrisktest.RiskCount(t, db, tenant))
}

func TestRiskCreator_Success(t *testing.T) { scenarioOpen(t, systemrisktest.SQLite(t)) }

func TestRiskCreator_NotFound(t *testing.T) { scenarioUnusableAsset(t, systemrisktest.SQLite(t)) }

func TestRiskCreator_Unauthorized(t *testing.T) {
	db := systemrisktest.SQLite(t)
	id, err := NewRiskCreator(db, systemrisktest.Opener(db)).
		ProposeFromVulnerability(context.Background(), uuid.Nil, finding("CVE-2026-1748", uuid.New()), "r")

	require.ErrorIs(t, err, domain.ErrForbidden)
	assert.Equal(t, uuid.Nil, id)
}
