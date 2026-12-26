// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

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
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	riskapp "github.com/opendefender/openrisk/internal/application/risk"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// #1781: adoptions sent together leave one live row per statement. No unique
// index backs that, only the advisory lock of RunStarterTx, which SQLite does
// not have. Skipped without DATABASE_URL; builds its own throwaway schema.
func TestStarterRisks_ConcurrentAdoptions_Postgres(t *testing.T) {
	base := os.Getenv("DATABASE_URL")
	if base == "" {
		t.Skip("DATABASE_URL not set")
	}
	open := func(dsn string) *gorm.DB {
		db, err := testdb.Open(t, postgres.Open(dsn), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
			// The models reference each other in a loop; an empty schema cannot
			// take the constraints, and this test does not need them.
			DisableForeignKeyConstraintWhenMigrating: true,
		})
		require.NoError(t, err)
		return db
	}
	schema := "starter1781_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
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
	require.NoError(t, db.AutoMigrate(&domain.Risk{}, &domain.RiskHistory{}))

	w := riskapp.NewStarterWriter(NewStarterRowReader(db), RunStarterTx(db))
	tenant, user := uuid.New(), uuid.New()
	var drafts []domain.StarterRiskDraft
	for _, key := range []string{"a", "b", "c", "d", "e"} {
		drafts = append(drafts, domain.StarterRiskDraft{StarterKey: key, Title: "T " + key, Probability: 0.5, Impact: 5, CreatedBy: user})
	}

	const callers = 8
	start := make(chan struct{})
	errs := make([]error, callers)
	var wg sync.WaitGroup
	for i := range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, errs[i] = w.CreateStarterRisks(context.Background(), tenant, drafts)
		}()
	}
	close(start)
	wg.Wait()
	for _, err := range errs {
		require.NoError(t, err)
	}
	var n int64
	require.NoError(t, db.Model(&domain.Risk{}).Where("tenant_id = ?", tenant).Count(&n).Error)
	require.EqualValues(t, len(drafts), n)
}
