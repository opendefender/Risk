// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/opendefender/openrisk/internal/application/risk"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
	"github.com/opendefender/openrisk/pkg/crq"
)

// #1864 — GET /risks/summary and GET /financial/summary run on the real
// repository for the same tenant and give the same answer: closed risks (both
// stored vocabularies, any case) are out of the count, the data status and the
// ALE on both. Runs inside a transaction that is rolled back.
func TestFinancialScope_RegisterAndFinancialAgree_Postgres(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	db, err := testdb.Open(t, postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)

	v := func(f float64) *float64 { return &f }
	q := crq.NewQuantifier(crq.DefaultXAFPerUSD, crq.DefaultReference())

	newRisk := func(tenant uuid.UUID, title, crit string) *domain.Risk {
		r := &domain.Risk{ID: uuid.New(), TenantID: tenant, Title: "pg-1864-" + title,
			Probability: 0.5, Impact: 2, Score: 1, Criticality: domain.CriticalityLevel(crit)}
		r.SetState(domain.StateDraft)
		return r
	}

	both := func(t *testing.T, repo *GormRiskRepository, tenant uuid.UUID) (*domain.RiskSummary, *risk.FinancialSummary) {
		t.Helper()
		ctx := context.Background()
		register, err := risk.NewGetRiskSummaryUseCase(repo, q, nil).
			Execute(ctx, tenant, uuid.New(), domain.RiskViewAll, "")
		require.NoError(t, err)
		fin, err := risk.NewFinancialSummaryUseCase(repo, q).WithCoverageCounter(repo).Execute(ctx, tenant)
		require.NoError(t, err)
		return register, fin
	}

	rollback := errors.New("rollback")
	err = db.Transaction(func(tx *gorm.DB) error {
		ctx := context.Background()
		repo := NewGormRiskRepository(tx)
		tenant, other := uuid.New(), uuid.New()

		// The issue's case: the only quantified risks are closed.
		open := newRisk(tenant, "open-reference", "medium")
		closed := newRisk(tenant, "closed-quantified", "critical")
		closed.SLEXAF, closed.ARO = v(900_000_000), v(1)
		closed.SetState(domain.StateClosed)
		legacy := newRisk(tenant, "legacy-done", "high")
		legacy.SLEXAF, legacy.ARO = v(700_000_000), v(1)
		foreign := newRisk(other, "foreign", "critical")
		foreign.SLEXAF, foreign.ARO = v(1e12), v(1)
		for _, r := range []*domain.Risk{open, closed, legacy, foreign} {
			require.NoError(t, tx.Create(r).Error)
		}
		// The other stored vocabulary, upper-cased: still closed.
		require.NoError(t, tx.Model(&domain.Risk{}).
			Where("tenant_id = ? AND id = ?", tenant, legacy.ID).
			Update("status", "DONE").Error)

		total, quantified, err := repo.CountFinancialCoverage(ctx, tenant)
		require.NoError(t, err)
		assert.Equal(t, 1, total, "closed risks are out of the coverage count")
		assert.Zero(t, quantified)
		listed, err := repo.ListActiveRisksForFinancial(ctx, tenant)
		require.NoError(t, err)
		require.Len(t, listed, 1)
		assert.Equal(t, open.ID, listed[0].ID)
		all, err := repo.ListRisksForFinancial(ctx, tenant)
		require.NoError(t, err)
		assert.Len(t, all, 3, "the full register still lists closed risks")

		tops, err := repo.TopRisksByScore(ctx, tenant, 10)
		require.NoError(t, err)
		require.Len(t, tops, 1, "the executive top risks leave closed risks out")
		assert.Equal(t, open.ID, tops[0].ID)

		register, fin := both(t, repo, tenant)
		assert.Equal(t, risk.FinancialDataInsufficient, fin.DataStatus)
		assert.Equal(t, risk.FinancialDataInsufficient, register.Active.DataStatus)
		assert.Nil(t, register.Active.ALEXAF)
		assert.Equal(t, int64(fin.TotalRisks), register.Active.Count)

		// An open risk with its own figures: both say ok, with one ALE.
		quant := newRisk(tenant, "open-quantified", "high")
		quant.SLEXAF, quant.ARO = v(20_000_000), v(0.5)
		require.NoError(t, tx.Create(quant).Error)

		register, fin = both(t, repo, tenant)
		assert.Equal(t, risk.FinancialDataOK, fin.DataStatus)
		assert.Equal(t, risk.FinancialDataOK, register.Active.DataStatus)
		assert.Equal(t, 2, fin.TotalRisks)
		assert.Equal(t, 1, fin.QuantifiedRisks)
		assert.Equal(t, int64(fin.TotalRisks), register.Active.Count)
		require.NotNil(t, register.Active.ALEXAF)
		want := 10_000_000 + crq.DefaultReference().For("medium")
		assert.InDelta(t, want, fin.TotalALE.XAF, 0.01, "closed risks are out of the portfolio ALE")
		assert.InDelta(t, fin.TotalALE.XAF, *register.Active.ALEXAF, 0.01, "both screens show one exposure")

		// #1867: a risk quantified only by its loss components is valued by its
		// composed SLE on both screens, read from the real columns.
		comp := newRisk(tenant, "open-components", "critical")
		comp.FinesXAF, comp.DowntimeHours, comp.HourlyDowntimeCostXAF, comp.ARO = v(2_000_000), v(8), v(250_000), v(0.5)
		require.NoError(t, tx.Create(comp).Error)

		register, fin = both(t, repo, tenant)
		require.NotNil(t, register.Active.ALEXAF)
		want += 2_000_000 // (2 M + 8 h × 250 k) × 0.5, not the 50 M reference
		assert.InDelta(t, want, fin.TotalALE.XAF, 0.01)
		assert.InDelta(t, fin.TotalALE.XAF, *register.Active.ALEXAF, 0.01, "component-only risk: one exposure")
		return rollback
	})
	require.ErrorIs(t, err, rollback)
}

func TestFinancialScope_NilTenant_Unauthorized(t *testing.T) {
	// The nil-tenant guard answers before any query, so no database is needed.
	repo := NewGormRiskRepository(nil)
	_, _, err := repo.CountFinancialCoverage(context.Background(), uuid.Nil)
	assert.ErrorIs(t, err, domain.ErrUnauthorized)
	_, err = repo.ListActiveRisksForFinancial(context.Background(), uuid.Nil)
	assert.ErrorIs(t, err, domain.ErrUnauthorized)
	_, err = repo.TopRisksByScore(context.Background(), uuid.Nil, 10)
	assert.ErrorIs(t, err, domain.ErrUnauthorized)
	_, err = repo.ListRisksForFinancial(context.Background(), uuid.Nil)
	assert.ErrorIs(t, err, domain.ErrUnauthorized, "#1867: no query with a zero tenant")
}
