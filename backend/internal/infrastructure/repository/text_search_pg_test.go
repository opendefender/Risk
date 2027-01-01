// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package repository

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// #1966: accents are folded by PostgreSQL's translate(), which sqlite lacks, so
// only a real server proves it. Rolled back at the end.
func TestTextSearch_IgnoresAccents_Postgres(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	db, err := testdb.Open(t, postgres.Open(dsn), &gorm.Config{
		Logger:                                   logger.Default.LogMode(logger.Silent),
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	require.NoError(t, err)

	rollback := errors.New("rollback")
	err = db.Transaction(func(tx *gorm.DB) error {
		require.NoError(t, tx.AutoMigrate(&domain.Risk{}, &domain.RiskHistory{}))
		ctx := context.Background()
		repo := NewGormRiskRepository(tx)
		tenant, other := uuid.New(), uuid.New()
		mk := func(tid uuid.UUID, title string) {
			require.NoError(t, tx.Create(&domain.Risk{
				ID: uuid.New(), TenantID: tid, Title: title, Probability: 0.5, Impact: 4, CreatedBy: uuid.New(),
			}).Error)
		}
		mk(tenant, "DÉFAILLANCE du prestataire")
		mk(tenant, "Phishing")
		mk(other, "Défaillance d'un autre")

		for _, q := range []string{"defaillance", "Défaillance", "DEFAIL"} {
			hits, err := repo.SearchByText(ctx, tenant, q, 10)
			require.NoError(t, err)
			require.Len(t, hits, 1, "palette search %q: this tenant's risk, and only it", q)

			query := domain.NewRiskQuery()
			query.Search = q
			page, err := repo.List(ctx, tenant, query)
			require.NoError(t, err)
			require.Len(t, page.Data, 1, "register search %q", q)
		}
		return rollback
	})
	require.ErrorIs(t, err, rollback)
}
