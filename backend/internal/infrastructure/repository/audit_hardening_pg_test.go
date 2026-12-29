// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

func hostileEvent(tenant uuid.UUID) *domain.AuditEvent {
	return &domain.AuditEvent{
		TenantID: tenant, Action: domain.AuditActionUpdate, EntityType: "risk",
		EntityID: strings.Repeat("e", 200), Summary: "update risk r\x00\xff-" + strings.Repeat("s", 5000),
		Before:     domain.JSONMap{"title": "old\x00title", "nested": map[string]interface{}{"k": []interface{}{"a\x00\xffb"}}},
		After:      domain.JSONMap{"title": "new\xfftitle"},
		RequestID:  strings.Repeat("r", 65) + "\xff",                 // 65+ chars, invalid UTF-8
		UserAgent:  "Mozilla\xff/5.0\x00" + strings.Repeat("u", 600), // invalid UTF-8, NUL, long
		IPAddress:  strings.Repeat("9", 100),                         // over varchar(64)
		ActorLabel: strings.Repeat("l", 200),
		Path:       "/api/v1/" + strings.Repeat("p", 300),
		Method:     "PATCHPATCHPATCH",
	}
}

// GHSA-85r4-9cw2-62cx: every one of these values made PostgreSQL refuse the
// row, and the refused row was the audit entry. SQLite does not enforce
// varchar length, NUL or UTF-8, so only PostgreSQL can prove it.
func TestAuditChain_Postgres_HostileOriginValuesAreStoredBounded(t *testing.T) {
	testdb.InRolledBackPostgresTx(t, "audit_events", func(tx *gorm.DB) {
		ctx := context.Background()
		tenant := uuid.New()
		repo := NewGormAuditChainRepository(tx)

		first, second := hostileEvent(tenant), hostileEvent(tenant)
		if err := repo.Append(ctx, first); err != nil {
			t.Fatalf("Append refused a hostile-valued entry: %v", err)
		}
		if err := tx.Transaction(func(inner *gorm.DB) error { return repo.AppendTx(ctx, inner, second) }); err != nil {
			t.Fatalf("AppendTx refused a hostile-valued entry: %v", err)
		}

		evs, err := repo.ListAll(ctx, tenant, domain.AuditEventFilter{})
		if err != nil || len(evs) != 2 {
			t.Fatalf("want 2 stored entries, got %d (err %v)", len(evs), err)
		}
		for _, e := range evs {
			for name, c := range map[string]struct {
				v   string
				max int
			}{
				"request_id": {e.RequestID, domain.AuditRequestIDMaxLen}, "ip_address": {e.IPAddress, domain.AuditIPMaxLen},
				"user_agent": {e.UserAgent, domain.AuditUserAgentMaxLen}, "actor_label": {e.ActorLabel, domain.AuditActorLabelMaxLen},
				"entity_id": {e.EntityID, domain.AuditEntityIDMaxLen}, "path": {e.Path, domain.AuditPathMaxLen},
				"method": {e.Method, domain.AuditMethodMaxLen},
			} {
				if len(c.v) > c.max || !utf8.ValidString(c.v) || strings.ContainsRune(c.v, 0) {
					t.Errorf("%s stored unbounded or unclean: len=%d", name, len(c.v))
				}
			}
		}
		for _, e := range evs {
			if len(e.Summary) > domain.AuditSummaryMaxLen || strings.ContainsRune(e.Summary, 0) || !utf8.ValidString(e.Summary) {
				t.Errorf("summary stored unclean: len=%d", len(e.Summary))
			}
			if e.Before["title"] != "oldtitle" || e.After["title"] != "newtitle" {
				t.Errorf("before/after not cleaned: %#v %#v", e.Before, e.After)
			}
		}
		// The hash covers the stored values: the chain verifies as read back.
		seals, _ := repo.ListSeals(ctx, tenant)
		if rep := domain.VerifyAuditChain(tenant, evs, seals); !rep.Valid || rep.Verified != 2 {
			t.Fatalf("chain over sanitised entries must verify, got valid=%v verified=%d breaks=%+v", rep.Valid, rep.Verified, rep.Breaks)
		}
	})
}

// Without the sanitiser the same insert is refused, which is the defect: this
// pins that the database really does refuse, so the test above proves something.
func TestAuditChain_Postgres_UncleanRowIsRefusedByTheDatabase(t *testing.T) {
	testdb.InRolledBackPostgresTx(t, "audit_events", func(tx *gorm.DB) {
		tx.Exec(`SAVEPOINT raw_insert`)
		ev := hostileEvent(uuid.New())
		ev.ID = uuid.New()
		err := tx.Session(&gorm.Session{SkipHooks: true}).Create(ev).Error // no sealing, no sanitising
		tx.Exec(`ROLLBACK TO SAVEPOINT raw_insert`)
		if err == nil {
			t.Fatal("PostgreSQL accepted an unclean row: the premise of the advisory no longer holds")
		}
	})
}
