// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package automation

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	appauto "github.com/opendefender/openrisk/internal/application/automation"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/testsupport/systemrisktest"
)

func riskActions(db *gorm.DB) *RiskActions {
	return NewRiskActions(repository.NewGormRiskRepository(db), nil, db, zerolog.Nop(), systemrisktest.Opener(db))
}

// scenarioOpen covers #1748 for automation. "high" gives probability 0.7 and
// impact 7: 4.9 with no asset.
func scenarioOpen(t *testing.T, db *gorm.DB) {
	ctx := context.Background()
	for _, tc := range []struct {
		crit, then domain.AssetCriticality // crit "" = no asset
		score      float64
		band       string
	}{
		{domain.CriticalityLow, domain.CriticalityHigh, 2.45, "medium"},
		{domain.CriticalityCritical, domain.CriticalityLow, 14.7, "critical"},
		{"", "", 4.9, "high"},
	} {
		tenant := uuid.New()
		req := appauto.RiskRequest{TenantID: tenant, Title: "rule risk", CVEID: "CVE-2026-1748", Severity: "high"}
		if tc.crit != "" {
			id := systemrisktest.Asset(t, db, tenant, tc.crit)
			req.AssetID = &id
		}
		actions := riskActions(db)

		res, err := actions.EnsureRisk(ctx, req)
		require.NoError(t, err)
		assert.True(t, res.Created)
		r := systemrisktest.AssertStored(t, db, tenant, res.RiskID, req.AssetID)
		assert.InDelta(t, tc.score, r.Score, 1e-9, "%q asset", tc.crit)
		assert.Equal(t, tc.band, string(r.Criticality))
		assert.Equal(t, domain.RiskOpen, r.Status)

		again, err := actions.EnsureRisk(ctx, req)
		require.NoError(t, err)
		assert.False(t, again.Created)
		assert.Equal(t, res.RiskID, again.RiskID)
		assert.Equal(t, int64(1), systemrisktest.RiskCount(t, db, tenant))

		if req.AssetID != nil {
			systemrisktest.AssertRescored(t, db, tenant, res.RiskID, *req.AssetID, tc.then)
		}
	}
}

// An asset the tenant cannot use does not stop the rule: the risk opens with no
// asset and no trace of the refused id.
func scenarioUnusableAsset(t *testing.T, db *gorm.DB) {
	for _, name := range []string{"another tenant's asset", "deleted asset", "unknown asset"} {
		tenant := uuid.New()
		asset := systemrisktest.UnusableAssets(t, db, tenant)[name]

		res, err := riskActions(db).EnsureRisk(context.Background(),
			appauto.RiskRequest{TenantID: tenant, Title: name, Severity: "high", AssetID: &asset})
		require.NoError(t, err, name)

		r := systemrisktest.AssertStored(t, db, tenant, res.RiskID, nil)
		assert.InDelta(t, 4.9, r.Score, 1e-9, name)
		assert.Equal(t, int64(1), systemrisktest.RiskCount(t, db, tenant), name)
	}
}

func TestRiskActions_EnsureRisk_Success(t *testing.T) { scenarioOpen(t, systemrisktest.SQLite(t)) }

func TestRiskActions_EnsureRisk_NotFound(t *testing.T) {
	scenarioUnusableAsset(t, systemrisktest.SQLite(t))
}

// recordingOpener answers with a fixed error and records the asset ids it got.
type recordingOpener struct {
	err    error
	assets []*uuid.UUID
}

func (o *recordingOpener) Execute(_ context.Context, _ uuid.UUID, _ *domain.Risk, assetID *uuid.UUID) error {
	o.assets = append(o.assets, assetID)
	return o.err
}

func TestRiskActions_EnsureRisk_Unauthorized(t *testing.T) {
	opener := &recordingOpener{}
	actions := NewRiskActions(nil, nil, nil, zerolog.Nop(), opener)

	_, err := actions.EnsureRisk(context.Background(), appauto.RiskRequest{CVEID: "CVE-2026-1748"})

	require.ErrorIs(t, err, domain.ErrForbidden)
	assert.Empty(t, opener.assets)
}

// Only a missing asset is retried without it. Any other failure is returned.
func TestRiskActions_EnsureRisk_OtherErrorIsNotRetried(t *testing.T) {
	broken := errors.New("database is down")
	opener := &recordingOpener{err: broken}
	actions := NewRiskActions(nil, nil, nil, zerolog.Nop(), opener)
	asset := uuid.New()

	res, err := actions.EnsureRisk(context.Background(), appauto.RiskRequest{TenantID: uuid.New(), AssetID: &asset})

	require.ErrorIs(t, err, broken)
	assert.Equal(t, appauto.RiskResult{}, res)
	assert.Len(t, opener.assets, 1)
}

type resolveGate struct{ err error }

func (g resolveGate) CheckResolved(context.Context, uuid.UUID, uuid.UUID) error { return g.err }

// #1965: a rule marks a risk mitigated only when the gate agrees.
func TestRiskActions_Resolve(t *testing.T) {
	db := systemrisktest.SQLite(t)
	ctx, tenant := context.Background(), uuid.New()
	res, err := riskActions(db).EnsureRisk(ctx, appauto.RiskRequest{TenantID: tenant, Title: "r", Severity: "high"})
	require.NoError(t, err)
	repo := repository.NewGormRiskRepository(db)
	status := func() domain.RiskStatus {
		r, err := repo.GetByID(ctx, res.RiskID, tenant)
		require.NoError(t, err)
		return r.Status
	}

	refused := domain.NewValidationError("mitigation open")
	require.ErrorIs(t, riskActions(db).WithResolveGate(resolveGate{refused}).Resolve(ctx, tenant, res.RiskID), domain.ErrValidation)
	require.Error(t, riskActions(db).Resolve(ctx, tenant, res.RiskID), "no gate wired")
	require.ErrorIs(t, riskActions(db).WithResolveGate(resolveGate{}).Resolve(ctx, uuid.New(), res.RiskID), domain.ErrNotFound, "another tenant")
	assert.Equal(t, domain.RiskOpen, status())

	require.NoError(t, riskActions(db).WithResolveGate(resolveGate{}).Resolve(ctx, tenant, res.RiskID))
	assert.Equal(t, domain.RiskMitigated, status())
}
