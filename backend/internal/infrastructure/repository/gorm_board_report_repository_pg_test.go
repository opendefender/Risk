// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// newBoardReportRepoPG gives a GormBoardReportRepository on a throwaway
// PostgreSQL schema. It skips when DATABASE_URL is unset, as the other
// *_pg_test.go files do; the CI integration job sets it.
func newBoardReportRepoPG(t *testing.T) *GormBoardReportRepository {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	cfg := &gorm.Config{Logger: logger.Default.LogMode(logger.Silent), TranslateError: true}
	admin, err := testdb.Open(t, postgres.Open(dsn), cfg)
	require.NoError(t, err)
	schema := "board1876_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:10]
	require.NoError(t, admin.Exec("CREATE SCHEMA "+schema).Error)
	t.Cleanup(func() {
		admin.Exec("DROP SCHEMA " + schema + " CASCADE")
		if s, err := admin.DB(); err == nil {
			_ = s.Close()
		}
	})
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
	require.NoError(t, db.AutoMigrate(&domain.BoardReport{}))
	return NewGormBoardReportRepository(db)
}

func seedBoardDraft(t *testing.T, repo *GormBoardReportRepository, tenant uuid.UUID) *domain.BoardReport {
	t.Helper()
	r := &domain.BoardReport{
		ID: uuid.New(), TenantID: tenant, Status: domain.BoardReportDraft,
		PeriodLabel: "décembre 2026", Locale: "fr",
	}
	require.NoError(t, repo.Create(context.Background(), r))
	return r
}

// #1876 — the approver's name is stored, not only returned: after a reload the
// page and the PDF still name who approved.
func TestBoardReportRepository_ApprovalPersistsApproverName_Postgres(t *testing.T) {
	repo := newBoardReportRepoPG(t)
	ctx := context.Background()
	tenant, approver := uuid.New(), uuid.New()
	r := seedBoardDraft(t, repo, tenant)

	at := time.Date(2026, 12, 28, 15, 4, 0, 0, time.UTC)
	r.Status = domain.BoardReportApproved
	r.ApprovedBy = &approver
	r.ApprovedByName = "Awa Ndiaye"
	r.ApprovedAt = &at
	require.NoError(t, repo.Update(ctx, r))

	got, err := repo.GetByID(ctx, r.ID, tenant)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, domain.BoardReportApproved, got.Status)
	assert.Equal(t, "Awa Ndiaye", got.ApprovedByName)
	require.NotNil(t, got.ApprovedBy)
	assert.Equal(t, approver, *got.ApprovedBy)
	require.NotNil(t, got.ApprovedAt)
	assert.True(t, got.ApprovedAt.Equal(at))
}

// An approved report is frozen: a later write, approval or edit, gets
// ErrConflict and changes nothing. Another tenant's id is ErrNotFound.
func TestBoardReportRepository_UpdateWritesOnlyADraft_Postgres(t *testing.T) {
	repo := newBoardReportRepoPG(t)
	ctx := context.Background()
	tenant, first, second := uuid.New(), uuid.New(), uuid.New()
	r := seedBoardDraft(t, repo, tenant)

	approved := *r
	approved.Status = domain.BoardReportApproved
	approved.ApprovedBy = &first
	approved.ApprovedByName = "Premier"
	require.NoError(t, repo.Update(ctx, &approved))

	late := *r // read while it was still a draft
	late.Status = domain.BoardReportApproved
	late.ApprovedBy = &second
	late.ApprovedByName = "Second"
	err := repo.Update(ctx, &late)
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrConflict))

	edit := *r
	edit.ExecutiveSummary = "edited from a stale read"
	err = repo.Update(ctx, &edit)
	assert.True(t, errors.Is(err, domain.ErrConflict))

	got, err := repo.GetByID(ctx, r.ID, tenant)
	require.NoError(t, err)
	assert.Equal(t, domain.BoardReportApproved, got.Status)
	assert.Equal(t, "Premier", got.ApprovedByName)
	assert.Equal(t, first, *got.ApprovedBy)
	assert.Empty(t, got.ExecutiveSummary)

	other := *r
	other.TenantID = uuid.New()
	err = repo.Update(ctx, &other)
	assert.True(t, errors.Is(err, domain.ErrNotFound))
}
