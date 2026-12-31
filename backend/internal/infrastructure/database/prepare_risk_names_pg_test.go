// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package database

import (
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// #1972: rows a rename left with two different texts take the title, the old
// name is kept, and the repair runs twice without harm. Runs in a private schema.
func TestAlignRiskNames_Postgres(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	cfg := &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)}
	admin, err := testdb.Open(t, postgres.Open(dsn), cfg)
	require.NoError(t, err)
	schema := "risknames1972_" + uuid.NewString()[:8]
	require.NoError(t, admin.Exec("CREATE SCHEMA "+schema).Error)
	t.Cleanup(func() { admin.Exec("DROP SCHEMA " + schema + " CASCADE") })

	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	db, err := testdb.Open(t, postgres.Open(dsn+sep+"search_path="+schema), cfg)
	require.NoError(t, err)
	t.Cleanup(func() {
		if s, err := db.DB(); err == nil {
			_ = s.Close()
		}
	})

	// A fresh database has no risks table: nothing to do.
	require.NoError(t, alignRiskNames(db))

	require.NoError(t, db.Exec(`CREATE TABLE risks (id uuid PRIMARY KEY, tenant_id uuid NOT NULL, name text, title text, deleted_at timestamptz)`).Error)

	tenantA, tenantB := uuid.New(), uuid.New()
	renamedA, renamedB, trashed, same, untitled, tabbed := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO risks (id, tenant_id, name, title, deleted_at) VALUES
		(?, ?, 'Old A', 'New A', NULL), (?, ?, 'Old B', 'New B', NULL),
		(?, ?, 'Old T', 'New T', now()), (?, ?, 'Same', 'Same', NULL), (?, ?, 'Only name', '', NULL),
		(?, ?, 'Tab', E'\t', NULL)`,
		renamedA, tenantA, renamedB, tenantB, trashed, tenantA, same, tenantA, untitled, tenantA, tabbed, tenantA).Error)

	names := func() map[uuid.UUID][2]string {
		var rows []struct {
			ID          uuid.UUID
			Name, Title string
		}
		require.NoError(t, db.Raw(`SELECT id, name, title FROM risks`).Scan(&rows).Error)
		out := map[uuid.UUID][2]string{}
		for _, r := range rows {
			out[r.ID] = [2]string{r.Name, r.Title}
		}
		return out
	}
	type backup struct {
		RiskID, TenantID uuid.UUID
		Name             string
	}
	backups := func() []backup {
		var rows []backup
		require.NoError(t, db.Raw(`SELECT risk_id, tenant_id, name FROM risk_name_backups`).Scan(&rows).Error)
		return rows
	}

	for run := 0; run < 2; run++ {
		require.NoError(t, alignRiskNames(db))
		require.Equal(t, map[uuid.UUID][2]string{
			renamedA: {"New A", "New A"},
			renamedB: {"New B", "New B"},
			trashed:  {"New T", "New T"},
			same:     {"Same", "Same"},
			untitled: {"Only name", ""},
			tabbed:   {"Tab", "\t"},
		}, names())
		require.ElementsMatch(t, []backup{
			{renamedA, tenantA, "Old A"}, {renamedB, tenantB, "Old B"}, {trashed, tenantA, "Old T"},
		}, backups())
	}

	// A row an older instance diverges during a rolling upgrade is repaired by
	// the next boot, and its name is kept next to the first ones.
	require.NoError(t, db.Exec(`UPDATE risks SET title = 'Newer A' WHERE id = ?`, renamedA).Error)
	require.NoError(t, alignRiskNames(db))
	require.Equal(t, [2]string{"Newer A", "Newer A"}, names()[renamedA])
	require.Len(t, backups(), 4)
}
