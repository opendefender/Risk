// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package main

import (
	"errors"
	"os"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/opendefender/openrisk/internal/infrastructure/database"
	"github.com/opendefender/openrisk/internal/infrastructure/tenantguard"
)

// restoreCheckDB opens the scratch database of a restore drill from
// DATABASE_URL, with the tenant guard enforced: the row counts are the one
// statement marked cross-tenant, every other read names its tenant.
func restoreCheckDB() (*gorm.DB, error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return nil, errors.New("DATABASE_URL is not set")
	}
	db, err := database.Open(url)
	if err != nil {
		return nil, err
	}
	// The report goes to stdout, and the shared logger writes there too.
	// Failures come back as errors, so the statement log adds nothing here.
	db.Logger = logger.Discard
	if err := db.Use(tenantguard.New(tenantguard.Enforce, tenantguard.WithModels(schemaModels()...))); err != nil {
		return nil, err
	}
	return db, nil
}
