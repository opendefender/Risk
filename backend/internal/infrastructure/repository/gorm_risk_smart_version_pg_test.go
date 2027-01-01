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
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/datatypes"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// #1880 — a score of the former model is listed for recomputation, kept beside
// the new one when it is replaced, and never overwritten by later refreshes.
// Runs inside a transaction that is rolled back.
func TestSmartScoreVersioning_Postgres(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	db, err := testdb.Open(t, postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)

	rollback := errors.New("rollback")
	err = db.Transaction(func(tx *gorm.DB) error {
		ctx := context.Background()
		repo := NewGormRiskRepository(tx)
		tenant, other := uuid.New(), uuid.New()
		at := time.Now().UTC().Add(-24 * time.Hour)
		seed := func(tenant uuid.UUID, scored bool) *domain.Risk {
			r := &domain.Risk{ID: uuid.New(), TenantID: tenant, Title: "pg-1880", Probability: 0.5, Impact: 2, Score: 1, Criticality: "low"}
			r.SetState(domain.StateDraft)
			if scored {
				r.SmartScore, r.SmartLevel, r.SmartComputedAt = 75, "critical", &at
			}
			require.NoError(t, tx.Create(r).Error)
			return r
		}
		old, never, foreign := seed(tenant, true), seed(tenant, false), seed(other, true)

		ids, err := repo.ListOutdatedSmartScores(ctx, tenant, "v2", uuid.Nil, 10)
		require.NoError(t, err)
		assert.Equal(t, []uuid.UUID{old.ID}, ids, "neither the unscored risk %s nor the foreign one %s", never.ID, foreign.ID)
		ids, err = repo.ListOutdatedSmartScores(ctx, tenant, "v2", old.ID, 10)
		require.NoError(t, err)
		assert.Empty(t, ids, "the cursor moves past a risk already tried")

		var before, after domain.Risk
		require.NoError(t, tx.First(&before, "id = ?", old.ID).Error)
		store := func(score float64, level string) {
			require.NoError(t, repo.UpdateSmartScore(ctx, old.ID, tenant, score, level, datatypes.JSON(`[]`), "v2", time.Now()))
		}
		store(72, "high")
		store(60, "high") // an ordinary refresh under the same version
		require.NoError(t, tx.First(&after, "id = ?", old.ID).Error)
		assert.Equal(t, 60.0, after.SmartScore)
		assert.Equal(t, "v2", after.SmartFormulaVersion)
		require.NotNil(t, after.SmartPreviousScore)
		assert.Equal(t, 75.0, *after.SmartPreviousScore)
		assert.Equal(t, domain.CriticalityLevel("critical"), after.SmartPreviousLevel)
		assert.True(t, before.UpdatedAt.Equal(after.UpdatedAt), "a recomputation is not an edit of the risk")

		ids, err = repo.ListOutdatedSmartScores(ctx, tenant, "v2", uuid.Nil, 10)
		require.NoError(t, err)
		assert.Empty(t, ids)

		// Another tenant can neither write this score nor list it.
		require.Error(t, repo.UpdateSmartScore(ctx, old.ID, other, 1, "low", datatypes.JSON(`[]`), "v2", time.Now()))
		_, err = repo.ListOutdatedSmartScores(ctx, uuid.Nil, "v2", uuid.Nil, 10)
		assert.ErrorIs(t, err, domain.ErrUnauthorized)
		return rollback
	})
	require.ErrorIs(t, err, rollback)
}
