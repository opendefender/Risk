// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package testdb

import (
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InRolledBackPostgresTx runs fn inside a transaction on the database named by
// DATABASE_URL and always rolls it back, so the test leaves no row behind. It
// skips when DATABASE_URL is unset or when table is missing: the database must
// be migrated (scripts/ci/build-schema.sh boots the server once to do it).
// PostgreSQL enforces what SQLite does not (varchar length, NUL, UTF-8), which
// is the point of these tests.
func InRolledBackPostgresTx(t *testing.T, table string, fn func(tx *gorm.DB)) {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	db, err := Open(t, postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	var has bool
	db.Raw(`SELECT to_regclass(?) IS NOT NULL`, "public."+table).Scan(&has)
	if !has {
		t.Skipf("%s missing: point DATABASE_URL at a migrated database", table)
	}
	rollback := gorm.ErrInvalidTransaction
	if err := db.Transaction(func(tx *gorm.DB) error {
		fn(tx)
		return rollback
	}); err != rollback {
		t.Fatalf("transaction: %v", err)
	}
}
