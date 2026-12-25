// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

//go:build integration

package main

// The compose files boot with DB_HOST and no DATABASE_URL, so migration 0055
// never runs there. database.EnsureAuditTrailAppendOnly installs its triggers on
// that boot, and on a database restored from such an install's backup.
//
// Runs in the CI "Backend Integration Tests" job (DATABASE_URL, -tags=integration).

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/database"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
)

func appendAuditEvent(t *testing.T, repo *repository.GormAuditChainRepository, tenant uuid.UUID, summary string) *domain.AuditEvent {
	t.Helper()
	e := &domain.AuditEvent{
		TenantID: tenant, ActorType: domain.AuditActorUnattributed,
		Action: domain.AuditActionCreate, EntityType: "risk", EntityID: uuid.NewString(), Summary: summary,
	}
	require.NoError(t, repo.Append(context.Background(), e))
	return e
}

func composeBoot(t *testing.T, db *gorm.DB) {
	t.Helper()
	require.NoError(t, database.PrepareForAutoMigrate(db))
	require.NoError(t, db.AutoMigrate(schemaModels()...))
	require.NoError(t, database.EnsureEvidenceCustodyAppendOnly(db))
	require.NoError(t, database.EnsureAuditTrailAppendOnly(db))
}

func TestAuditTrail_ComposeBootIsAppendOnly(t *testing.T) {
	u := schema1450(t)
	composeBoot(t, u.db)
	require.NoError(t, database.EnsureAuditTrailAppendOnly(u.db), "idempotent on the next boot")

	for _, trg := range []string{"trg_audit_events_append_only", "trg_admin_audit_events_append_only"} {
		require.EqualValues(t, 1, u.count(t, `SELECT count(*) FROM pg_trigger tg JOIN pg_class c ON c.oid = tg.tgrelid
			JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE n.nspname = current_schema() AND tg.tgname = ?`, trg), trg)
	}

	repo := repository.NewGormAuditChainRepository(u.db)
	e := appendAuditEvent(t, repo, uuid.New(), "created")

	err := u.db.Exec(`UPDATE audit_events SET summary = 'forged' WHERE id = ? AND tenant_id = ?`, e.ID, e.TenantID).Error
	require.Error(t, err, "UPDATE must be refused")
	require.ErrorIs(t, err, gorm.ErrCheckConstraintViolated, "%v", err)

	err = u.db.Exec(`DELETE FROM audit_events WHERE id = ? AND tenant_id = ?`, e.ID, e.TenantID).Error
	require.Error(t, err, "DELETE must be refused")
	require.ErrorIs(t, err, gorm.ErrCheckConstraintViolated, "%v", err)

	require.EqualValues(t, 1, u.count(t, `SELECT count(*) FROM audit_events WHERE id = ?`, e.ID))
}

// Retention pruning sets the maintenance GUC and must keep working once the
// trigger is on a compose install.
func TestAuditTrail_ComposeBootStillPrunes(t *testing.T) {
	u := schema1450(t)
	composeBoot(t, u.db)

	repo := repository.NewGormAuditChainRepository(u.db)
	tenant := uuid.New()
	old := appendAuditEvent(t, repo, tenant, "old")
	appendAuditEvent(t, repo, tenant, "head")

	seal, err := repo.Prune(context.Background(), tenant, time.Now().Add(time.Hour))
	require.NoError(t, err)
	require.NotNil(t, seal, "the older entry is pruned and sealed")
	require.EqualValues(t, 0, u.count(t, `SELECT count(*) FROM audit_events WHERE id = ?`, old.ID))
	require.EqualValues(t, 1, u.count(t, `SELECT count(*) FROM audit_events WHERE tenant_id = ?`, tenant))
}
