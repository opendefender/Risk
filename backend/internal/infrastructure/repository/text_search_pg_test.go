// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package repository

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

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

// #2035: the other searches built on the same condition, each in two tenants.
func TestListSearches_IgnoreAccents_Postgres(t *testing.T) {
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
		require.NoError(t, tx.AutoMigrate(&domain.User{}, &domain.OrganizationMember{},
			&domain.Evidence{}, &domain.EvidenceControlLink{}, &domain.AuditEvent{}))
		// Only the searched columns matter here, not the organizations behind them.
		require.NoError(t, tx.Exec("SET LOCAL session_replication_role = replica").Error)
		ctx := context.Background()
		tenant, other := uuid.New(), uuid.New()

		for i, tid := range []uuid.UUID{tenant, other} {
			require.NoError(t, tx.Create(&domain.Evidence{
				ID: uuid.New(), TenantID: tid, Title: "Procédure de sécurité", CollectedAt: time.Now(),
			}).Error)
			require.NoError(t, tx.Create(&domain.AuditEvent{
				ID: uuid.New(), TenantID: tid, Summary: "Contrôle supprimé", Sequence: int64(i + 1),
			}).Error)
			user := domain.User{
				ID: uuid.New(), FullName: "Aïcha Diallo",
				Email: uuid.NewString() + "@example.test", Username: uuid.NewString(),
			}
			require.NoError(t, tx.Create(&user).Error)
			require.NoError(t, tx.Create(&domain.OrganizationMember{
				ID: uuid.New(), OrganizationID: tid, UserID: user.ID, IsActive: true,
			}).Error)
		}

		evidence, n, err := NewGormEvidenceRepository(tx).List(ctx, tenant, domain.EvidenceFilter{Search: "procedure"})
		require.NoError(t, err)
		require.Len(t, evidence, 1)
		require.EqualValues(t, 1, n)

		chain, _, err := NewGormAuditChainRepository(tx).List(ctx, tenant, domain.AuditEventFilter{Search: "SUPPRIME"})
		require.NoError(t, err)
		require.Len(t, chain, 1)

		events, _, err := NewGormAuditEventRepository(tx).List(ctx, tenant, domain.AuditEventFilter{Search: "controle"})
		require.NoError(t, err)
		require.Len(t, events, 1)

		members, _, err := NewGormMembershipRepository(tx).ListMembers(ctx, tenant, domain.MemberQuery{Search: "aicha"})
		require.NoError(t, err)
		require.Len(t, members, 1)
		return rollback
	})
	require.ErrorIs(t, err, rollback)
}
