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

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/domain/scoring"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

func TestCountPlansByRisk_Unauthorized(t *testing.T) {
	_, err := NewGormPlanCountRepository(nil).CountPlansByRisk(context.Background(), uuid.Nil)
	assert.ErrorIs(t, err, domain.ErrUnauthorized)
}

// #2037: what counts as finished, and that a tenant never counts the plans of
// another. Runs inside a transaction that is rolled back.
func TestCountPlansByRisk_Postgres(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	db, err := testdb.Open(t, postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)

	rollback := errors.New("rollback")
	err = db.Transaction(func(tx *gorm.DB) error {
		ctx := context.Background()
		mine, theirs := uuid.New(), uuid.New()
		risk := func(tenant uuid.UUID) uuid.UUID {
			r := &domain.Risk{ID: uuid.New(), TenantID: tenant, Title: "pg-2037", Probability: 0.5, Impact: 2, Score: 1, Criticality: "low"}
			r.SetState(domain.StateDraft)
			require.NoError(t, tx.Create(r).Error)
			return r.ID
		}
		plan := func(tenant, riskID uuid.UUID, status domain.MitigationStatus, steps ...bool) *domain.Mitigation {
			m := &domain.Mitigation{ID: uuid.New(), TenantID: tenant, OrganizationID: tenant, RiskID: riskID, Title: "p", Status: status, CreatedBy: uuid.New()}
			require.NoError(t, tx.Create(m).Error)
			for _, done := range steps {
				require.NoError(t, tx.Create(&domain.MitigationSubAction{ID: uuid.New(), MitigationID: m.ID, Title: "s", Completed: done}).Error)
			}
			return m
		}

		a, b, empty, foreign := risk(mine), risk(mine), risk(mine), risk(theirs)
		plan(mine, a, domain.MitigationDone)               // finished, no step
		plan(mine, a, domain.MitigationReview, true, true) // finished, every step done
		plan(mine, a, domain.MitigationDone, true, false)  // a step is open
		plan(mine, a, domain.MitigationInProgress)         // open
		plan(mine, a, domain.MitigationCancelled, true)    // not counted
		gone := plan(mine, a, domain.MitigationDone)       // deleted
		require.NoError(t, tx.Delete(gone).Error)
		dropped := plan(mine, b, domain.MitigationReview, true) // its open step is deleted
		open := &domain.MitigationSubAction{ID: uuid.New(), MitigationID: dropped.ID, Title: "s"}
		require.NoError(t, tx.Create(open).Error)
		require.NoError(t, tx.Delete(open).Error)
		legacy := risk(mine) // rows written outside the app: no status, no value
		old := plan(mine, legacy, domain.MitigationReview, true)
		require.NoError(t, tx.Exec("UPDATE mitigation_subactions SET completed = NULL WHERE mitigation_id = ?", old.ID).Error)
		blank := plan(mine, legacy, domain.MitigationPlanned)
		require.NoError(t, tx.Exec("UPDATE mitigations SET status = NULL WHERE id = ? AND tenant_id = ?", blank.ID, mine).Error)
		plan(theirs, foreign, domain.MitigationDone)

		repo := NewGormPlanCountRepository(tx)
		got, err := repo.CountPlansByRisk(ctx, mine)
		require.NoError(t, err)
		assert.Equal(t, map[uuid.UUID]scoring.PlanCounts{a: {Finished: 2, Total: 4}, b: {Finished: 1, Total: 1}, legacy: {Finished: 0, Total: 2}}, got)
		assert.NotContains(t, got, empty)

		one, err := repo.CountPlansByRisk(ctx, mine, b)
		require.NoError(t, err)
		assert.Equal(t, map[uuid.UUID]scoring.PlanCounts{b: {Finished: 1, Total: 1}}, one)

		cross, err := repo.CountPlansByRisk(ctx, mine, foreign)
		require.NoError(t, err)
		assert.Empty(t, cross, "a risk of another tenant counts nothing")
		return rollback
	})
	require.ErrorIs(t, err, rollback)
}
