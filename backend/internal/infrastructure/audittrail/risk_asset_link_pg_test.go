// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package audittrail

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
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// #1755 — linking assets to a risk with the audit plugin installed, as the
// server runs it. The plugin's pre-image read used to inherit the column list
// of the many2many replace; only Postgres aborts the transaction on it, so the
// SQLite test cannot show this failure. Runs against a migrated database, in a
// transaction that is rolled back; the collector keeps the plugin from writing
// audit entries outside it.
func TestPlugin_RiskAssetLinks_Postgres(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	db, err := testdb.Open(t, postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	require.NoError(t, db.Use(New(db)))

	rollback := errors.New("rollback")
	err = db.Transaction(func(tx *gorm.DB) error {
		tenant, actor := uuid.New(), uuid.New()
		col := NewCollector()
		ctx := WithCollector(WithActor(context.Background(), Actor{ID: &actor, TenantID: tenant}), col)
		store := repository.NewGormRiskAssetStore(tx)

		asset := func() *domain.Asset {
			a := &domain.Asset{ID: uuid.New(), TenantID: tenant, Name: "a-" + uuid.NewString()[:8], Type: "server", Criticality: domain.CriticalityHigh}
			require.NoError(t, tx.WithContext(ctx).Create(a).Error)
			return a
		}
		links := func(riskID uuid.UUID) []uuid.UUID {
			var ids []uuid.UUID
			// risk_assets has no tenant_id; riskID is a risk this test created under tenant.
			require.NoError(t, tx.Table("risk_assets").Where("risk_id = ?", riskID).Pluck("asset_id", &ids).Error)
			return ids
		}
		first, second := asset(), asset()

		r := &domain.Risk{ID: uuid.New(), TenantID: tenant, Title: "pg-1755", Probability: 0.5, Impact: 2, Score: 2}
		r.SetState(domain.StateDraft)
		require.NoError(t, store.SaveWithAssets(ctx, r, []*domain.Asset{first}, true), "create a risk with a linked asset")
		require.Equal(t, []uuid.UUID{first.ID}, links(r.ID))

		r.Title = "pg-1755-renamed"
		require.NoError(t, store.SaveWithAssets(ctx, r, []*domain.Asset{second}, false), "update a risk with a linked asset")
		require.Equal(t, []uuid.UUID{second.ID}, links(r.ID))

		// The trail still holds the edit, with the values it replaced.
		var edits []Mutation
		for _, m := range col.Mutations() {
			if m.EntityID == r.ID.String() && m.Action == domain.AuditActionUpdate {
				edits = append(edits, m)
			}
		}
		require.Len(t, edits, 1, "one edit, and no phantom update from the link write")
		require.Equal(t, "pg-1755", edits[0].Before["title"])
		require.Equal(t, "pg-1755-renamed", edits[0].After["title"])

		return rollback
	})
	require.ErrorIs(t, err, rollback)
}
