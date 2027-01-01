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

// #1867 — on the real repository, GET /risks/summary and GET /financial/summary
// give the same ALE for a register mixing explicit-SLE, component-only and
// unquantified risks. No closed risk is seeded: the scope is #1864's subject.
// Runs inside a transaction that is rolled back.
func TestRegisterALEParity_Postgres(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	db, err := testdb.Open(t, postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)

	v := func(f float64) *float64 { return &f }
	q := crq.NewQuantifier(crq.DefaultXAFPerUSD)
	newRisk := func(tenant uuid.UUID, title, crit string) *domain.Risk {
		r := &domain.Risk{ID: uuid.New(), TenantID: tenant, Title: "pg-1867-" + title,
			Probability: 0.5, Impact: 2, Score: 1, Criticality: domain.CriticalityLevel(crit)}
		r.SetState(domain.StateDraft)
		return r
	}

	rollback := errors.New("rollback")
	err = db.Transaction(func(tx *gorm.DB) error {
		ctx := context.Background()
		repo := NewGormRiskRepository(tx)
		tenant, other := uuid.New(), uuid.New()

		explicit := newRisk(tenant, "explicit", "high")
		explicit.SLEXAF, explicit.ARO = v(20_000_000), v(0.5) // 10 M
		comp := newRisk(tenant, "components", "critical")
		comp.FinesXAF, comp.DowntimeHours, comp.HourlyDowntimeCostXAF, comp.ARO = v(2_000_000), v(8), v(250_000), v(0.5) // 2 M
		// Neither adds anything: one has no figure, the other no frequency.
		bare := newRisk(tenant, "bare", "medium")
		noARO := newRisk(tenant, "no-frequency", "critical")
		noARO.SLEXAF = v(5_000_000)
		foreign := newRisk(other, "foreign", "critical")
		foreign.FinesXAF, foreign.ARO = v(1e12), v(1)
		for _, r := range []*domain.Risk{explicit, comp, bare, noARO, foreign} {
			require.NoError(t, tx.Create(r).Error)
		}

		register, err := risk.NewGetRiskSummaryUseCase(repo, q, nil).
			Execute(ctx, tenant, uuid.New(), domain.RiskViewAll, "")
		require.NoError(t, err)
		fin, err := risk.NewFinancialSummaryUseCase(repo, q).WithCoverageCounter(repo).Execute(ctx, tenant)
		require.NoError(t, err)

		want := 12_000_000.0
		require.NotNil(t, register.Active.ALEXAF)
		assert.InDelta(t, want, fin.TotalALE.XAF, 0.01, "only the two risks with an amount and a frequency")
		assert.Equal(t, 4, fin.TotalRisks)
		assert.Equal(t, 2, fin.QuantifiedRisks, "the SQL count asks for a frequency too")
		require.NotNil(t, register.Active.QuantifiedRisks)
		assert.Equal(t, int64(2), *register.Active.QuantifiedRisks)
		assert.InDelta(t, fin.TotalALE.XAF, *register.Active.ALEXAF, 0.01, "both screens show one exposure")
		return rollback
	})
	require.ErrorIs(t, err, rollback)
}

func TestListRisksForFinancial_NilTenant_Unauthorized(t *testing.T) {
	// The guard answers before any query, so no database is needed.
	_, err := NewGormRiskRepository(nil).ListRisksForFinancial(context.Background(), uuid.Nil)
	assert.ErrorIs(t, err, domain.ErrUnauthorized)
}
