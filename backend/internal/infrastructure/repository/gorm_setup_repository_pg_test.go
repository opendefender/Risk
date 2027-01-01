// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// #1917 — on Postgres, concurrent first-administrator setups are serialised by a
// transaction-scoped advisory lock and a re-check that users is empty: exactly
// one commits, every other gets domain.ErrConflict. Skipped without
// DATABASE_URL; builds its own throwaway schema.
func TestGormSetupRepository_ConcurrentSetupsOneWins_Postgres(t *testing.T) {
	base := os.Getenv("DATABASE_URL")
	if base == "" {
		t.Skip("DATABASE_URL not set")
	}
	// As database.go: no foreign keys from AutoMigrate (users.role_id is left zero).
	open := func(dsn string) *gorm.DB {
		db, err := testdb.Open(t, postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent), DisableForeignKeyConstraintWhenMigrating: true})
		require.NoError(t, err)
		return db
	}
	schema := "setup1917_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	admin := open(base)
	require.NoError(t, admin.Exec(fmt.Sprintf(`CREATE SCHEMA %s`, schema)).Error)
	t.Cleanup(func() {
		_ = admin.Exec(fmt.Sprintf(`DROP SCHEMA %s CASCADE`, schema)).Error
		if sqlDB, err := admin.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	u, err := url.Parse(base)
	require.NoError(t, err)
	q := u.Query()
	q.Set("search_path", schema)
	if q.Get("sslmode") == "" {
		q.Set("sslmode", "disable")
	}
	u.RawQuery = q.Encode()
	db := open(u.String())
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	require.NoError(t, db.AutoMigrate(&domain.User{}, &domain.Organization{}, &domain.OrganizationMember{},
		&domain.RoleEnhanced{}, &domain.Tenant{}, &domain.UserTenant{}, &domain.ApprovalWorkflow{}))
	adminRole := &domain.RoleEnhanced{Name: "Admin", Level: domain.RoleLevelAdmin, IsPredefined: true, IsActive: true}
	adminRole.ID = uuid.New()
	require.NoError(t, db.Create(adminRole).Error)

	repo := NewGormSetupRepository(db)
	const racers = 8
	errs := make([]error, racers)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, _, errs[i] = repo.CompleteSetup(context.Background(), domain.InitialAdmin{
				Email:            fmt.Sprintf("racer%d@acme.test", i),
				PasswordHash:     "h",
				OrganizationName: fmt.Sprintf("Org %d", i),
			})
		}(i)
	}
	close(start)
	wg.Wait()

	wins := 0
	for _, e := range errs {
		if e == nil {
			wins++
			continue
		}
		assert.ErrorIs(t, e, domain.ErrConflict)
	}
	assert.Equal(t, 1, wins)

	var users, orgs, tenants int64
	require.NoError(t, db.Model(&domain.User{}).Count(&users).Error)
	require.NoError(t, db.Model(&domain.Organization{}).Count(&orgs).Error)
	require.NoError(t, db.Model(&domain.Tenant{}).Count(&tenants).Error)
	assert.EqualValues(t, 1, users)
	assert.EqualValues(t, 1, orgs)
	assert.EqualValues(t, 1, tenants)
}
