// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

//go:build integration

package main

// #1985: an organization that existed before the upgrade gets the default
// workflow for accepting a risk once, through the SQL layer or through a boot
// that never runs it. Checked against a real Postgres (DATABASE_URL).

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/database"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
)

func TestMigration0101_DefaultAcceptanceWorkflow(t *testing.T) {
	for name, upgrade := range map[string]func(*testing.T, *upgradeDB){
		"boot": func(t *testing.T, u *upgradeDB) { require.NoError(t, database.PrepareForAutoMigrate(u.db)) },
		"sql": func(t *testing.T, u *upgradeDB) {
			m := newMigrator(t, u.dsn)
			require.NoError(t, m.Force(99))
			require.NoError(t, m.Migrate(101))
		},
	} {
		t.Run(name, func(t *testing.T) {
			u := schema1450(t)
			require.NoError(t, database.PrepareForAutoMigrate(u.db))
			require.NoError(t, u.db.AutoMigrate(schemaModels()...))
			// As before the upgrade.
			require.NoError(t, u.db.Exec(`ALTER TABLE approval_workflows DROP COLUMN is_default`).Error)

			none, own, deleted, other := uuid.New(), uuid.New(), uuid.New(), uuid.New()
			for _, id := range []uuid.UUID{none, own, deleted, other} {
				require.NoError(t, u.db.Omit("Owner").Create(&domain.Organization{ID: id, Name: "o", Slug: id.String()}).Error)
			}
			insert := func(tenant uuid.UUID, entity, deletedAt string) {
				require.NoError(t, u.db.Exec(`INSERT INTO approval_workflows
					(id, tenant_id, name, entity_type, action, request_type, mode, enabled, steps, created_at, updated_at, deleted_at)
					VALUES (gen_random_uuid(), ?, 'mine', ?, '', ?, 'sequential', true, '[]', now(), now(), NULLIF(?, '')::timestamptz)`,
					tenant, entity, entity, deletedAt).Error)
			}
			insert(own, "risk_acceptance", "")
			insert(deleted, "risk_acceptance", "2026-01-01")
			insert(other, "policy_change", "")

			upgrade(t, u)
			added := func(tenant uuid.UUID) int64 {
				return u.count(t, `SELECT count(*) FROM approval_workflows WHERE is_default AND tenant_id = '`+tenant.String()+`'`)
			}
			require.EqualValues(t, 1, added(none))
			require.EqualValues(t, 1, added(other))
			require.Zero(t, added(own))
			require.Zero(t, added(deleted), "deleting it was a choice")

			// What the SQL wrote is what the application writes.
			w, err := repository.NewGormApprovalRepository(u.db).FindWorkflow(t.Context(), none, "risk_acceptance", "accept")
			require.NoError(t, err)
			require.NotNil(t, w)
			want := domain.DefaultAcceptanceWorkflow(none)
			require.Equal(t, want.Steps, w.Steps)
			require.Equal(t, want.Name, w.Name)
			require.Equal(t, want.Description, w.Description)

			// Deleted by the organization, it does not come back.
			require.NoError(t, u.db.Exec(`UPDATE approval_workflows SET deleted_at = now() WHERE tenant_id = ?`, none).Error)
			require.NoError(t, database.PrepareForAutoMigrate(u.db))
			require.EqualValues(t, 1, added(none))
		})
	}
}
