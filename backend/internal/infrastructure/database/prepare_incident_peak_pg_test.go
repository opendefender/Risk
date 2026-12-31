// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package database

import (
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// #1964: an incident lowered before the upgrade gets the peak its timeline
// proves, through the boot path and through the SQL migration alike. Everything
// happens in a private schema inside one transaction that is rolled back.
func TestIncidentPeakSeverityBackfill_Postgres(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	up, err := os.ReadFile("../../../../migrations/0097_incident_peak_severity.up.sql")
	require.NoError(t, err)
	db, err := testdb.Open(t, postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)

	for name, apply := range map[string]func(*gorm.DB) error{
		"boot":      prepareIncidentPeakSeverity,
		"migration": func(db *gorm.DB) error { return db.Exec(string(up)).Error },
	} {
		t.Run(name, func(t *testing.T) {
			tx := db.Begin()
			require.NoError(t, tx.Error)
			defer tx.Rollback()
			schema := "peak1964_" + uuid.NewString()[:8]
			require.NoError(t, tx.Exec("CREATE SCHEMA "+schema).Error)
			require.NoError(t, tx.Exec("SET LOCAL search_path TO "+schema).Error)
			require.NoError(t, apply(tx), "a fresh database is left alone")

			require.NoError(t, tx.Exec(`CREATE TABLE incidents (id bigint PRIMARY KEY, severity text)`).Error)
			require.NoError(t, tx.Exec(`CREATE TABLE incident_timelines (incident_id bigint, event_type text, message text)`).Error)
			require.NoError(t, tx.Exec(`INSERT INTO incidents VALUES (1,'medium'),(2,'high'),(3,'low'),(4,'critical'),(5,'odd')`).Error)
			require.NoError(t, tx.Exec(`INSERT INTO incident_timelines VALUES
				(1,'severity_change','Severity changed from critical to high'),
				(1,'severity_change','Severity changed from high to medium'),
				(2,'severity_change','Severity changed from low to high'),
				(3,'comment','Severity changed from critical to low'),
				(4,'severity_change','unreadable')`).Error)

			want := map[int]string{1: "critical", 2: "high", 3: "low", 4: "critical", 5: "odd"}
			for range 2 { // idempotent
				require.NoError(t, apply(tx))
				var rows []struct {
					ID           int
					PeakSeverity string
				}
				require.NoError(t, tx.Raw(`SELECT id, peak_severity FROM incidents`).Scan(&rows).Error)
				require.Len(t, rows, len(want))
				for _, r := range rows {
					require.Equal(t, want[r.ID], r.PeakSeverity, "incident %d", r.ID)
				}
			}
		})
	}
}
