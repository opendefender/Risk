// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package database

import (
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/infrastructure/tenantguard"
)

// appendOnlyFunction is the trigger function of migrations/0055: UPDATE and
// DELETE are refused unless the session set the audit maintenance GUC.
const appendOnlyFunction = `CREATE OR REPLACE FUNCTION openrisk_audit_append_only() RETURNS trigger AS $$
BEGIN
    IF current_setting('openrisk.audit_maintenance', true) = 'on' THEN
        RETURN COALESCE(NEW, OLD);
    END IF;
    RAISE EXCEPTION 'audit trail is append-only: % on % is not permitted', TG_OP, TG_TABLE_NAME
        USING ERRCODE = 'check_violation';
END;
$$ LANGUAGE plpgsql`

// appendOnlyTrigger names a table and the trigger that keeps it append-only.
type appendOnlyTrigger struct{ table, trigger string }

// auditTrailTriggers are the triggers of migrations/0055.
var auditTrailTriggers = []appendOnlyTrigger{
	{"audit_events", "trg_audit_events_append_only"},
	{"admin_audit_events", "trg_admin_audit_events_append_only"},
}

// EnsureAuditTrailAppendOnly installs the triggers of migrations/0055 on
// audit_events and admin_audit_events.
//
// The compose files boot with DB_HOST and no DATABASE_URL, which skips the SQL
// layer, so 0055 never runs there and the audit trail would be append-only by
// application discipline only: a plain UPDATE or DELETE in psql would rewrite
// it. This is the deployment the hosted launch and the self-hosted installs
// use, and a database restored from a backup of such an install carries no
// trigger either. Must run after AutoMigrate. Idempotent; a no-op outside
// Postgres, and skips a table that does not exist.
func EnsureAuditTrailAppendOnly(db *gorm.DB) error {
	return ensureAppendOnly(db, auditTrailTriggers)
}

// EnsureEvidenceCustodyAppendOnly mirrors the trigger of
// migrations/0093_evidence_custody (#1450) on evidence_custody_events, for the
// same reason as EnsureAuditTrailAppendOnly. It MUST run after AutoMigrate,
// which creates the table. Idempotent; a no-op outside Postgres and while the
// table does not exist.
func EnsureEvidenceCustodyAppendOnly(db *gorm.DB) error {
	return ensureAppendOnly(db, []appendOnlyTrigger{
		{"evidence_custody_events", "trg_evidence_custody_append_only"},
	})
}

func ensureAppendOnly(db *gorm.DB, triggers []appendOnlyTrigger) error {
	db = tenantguard.CrossTenant(db, "boot schema preparation installs a trigger before any session exists")
	if db.Dialector.Name() != "postgres" {
		return nil
	}
	var present []appendOnlyTrigger
	for _, t := range triggers {
		if db.Migrator().HasTable(t.table) {
			present = append(present, t)
		}
	}
	if len(present) == 0 {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(appendOnlyFunction).Error; err != nil {
			return err
		}
		for _, t := range present {
			for _, stmt := range []string{
				`DROP TRIGGER IF EXISTS ` + t.trigger + ` ON ` + t.table,
				`CREATE TRIGGER ` + t.trigger + `
    BEFORE UPDATE OR DELETE ON ` + t.table + `
    FOR EACH ROW EXECUTE FUNCTION openrisk_audit_append_only()`,
			} {
				if err := tx.Exec(stmt).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}
