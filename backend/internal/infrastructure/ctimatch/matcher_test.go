// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package ctimatch

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/systemrisktest"
	"github.com/opendefender/openrisk/pkg/cti"
)

// highCVE gives probability 0.55 and impact 7.5: 4.125 with no asset.
func highCVE() cti.CTIVulnerability {
	return cti.CTIVulnerability{CVEID: "CVE-2026-1748", Severity: "HIGH", CVSSV3: 7.5, Description: "flaw"}
}

// scenarioOpen covers #1748 for the threat match: the stored figures, the link,
// no duplicate and the rescoring when the asset's criticality changes.
func scenarioOpen(t *testing.T, db *gorm.DB) {
	ctx := context.Background()
	for _, tc := range []struct {
		crit, then domain.AssetCriticality
		score      float64
		band       string
	}{
		{domain.CriticalityLow, domain.CriticalityHigh, 2.063, "medium"},
		{domain.CriticalityCritical, domain.CriticalityLow, 12.375, "critical"},
	} {
		tenant := uuid.New()
		asset := systemrisktest.Asset(t, db, tenant, tc.crit)
		creator := NewAutoRiskCreator(db, systemrisktest.Opener(db))

		id, err := creator.ProposeRiskFromCVE(ctx, tenant, asset, highCVE())
		require.NoError(t, err)
		r := systemrisktest.AssertStored(t, db, tenant, id, &asset)
		assert.InDelta(t, tc.score, r.Score, 1e-9, "%s asset", tc.crit)
		assert.Equal(t, tc.band, string(r.Criticality), "the band is the score's, not the CVE severity")
		assert.Equal(t, domain.RiskStatus("open"), r.Status)
		assert.Equal(t, domain.SourceCTIAuto, r.Source)

		again, err := creator.ProposeRiskFromCVE(ctx, tenant, asset, highCVE())
		require.NoError(t, err)
		assert.Equal(t, id, again)
		assert.Equal(t, int64(1), systemrisktest.RiskCount(t, db, tenant))

		systemrisktest.AssertRescored(t, db, tenant, id, asset, tc.then)
	}
}

func scenarioUnusableAsset(t *testing.T, db *gorm.DB) {
	tenant := uuid.New()
	creator := NewAutoRiskCreator(db, systemrisktest.Opener(db))
	for name, asset := range systemrisktest.UnusableAssets(t, db, tenant) {
		id, err := creator.ProposeRiskFromCVE(context.Background(), tenant, asset, highCVE())
		require.ErrorIs(t, err, domain.ErrNotFound, name)
		assert.Equal(t, uuid.Nil, id, name)
	}
	assert.Zero(t, systemrisktest.RiskCount(t, db, tenant))
}

func TestAutoRiskCreator_Success(t *testing.T) { scenarioOpen(t, systemrisktest.SQLite(t)) }

func TestAutoRiskCreator_NotFound(t *testing.T) { scenarioUnusableAsset(t, systemrisktest.SQLite(t)) }

func TestAutoRiskCreator_Unauthorized(t *testing.T) {
	db := systemrisktest.SQLite(t)
	id, err := NewAutoRiskCreator(db, systemrisktest.Opener(db)).
		ProposeRiskFromCVE(context.Background(), uuid.Nil, uuid.New(), highCVE())

	require.ErrorIs(t, err, domain.ErrForbidden)
	assert.Equal(t, uuid.Nil, id)
}
