// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/domain"
)

func TestCheckAuditEvent_SanitisesBeforeTheSeal(t *testing.T) {
	e := hostileEvent(uuid.New())
	if err := checkAuditEvent(e); err != nil {
		t.Fatal(err)
	}
	if len(e.RequestID) > domain.AuditRequestIDMaxLen || strings.ContainsRune(e.UserAgent, 0) || len(e.IPAddress) > domain.AuditIPMaxLen {
		t.Fatalf("event not sanitised: %+v", e)
	}
	// Sealed after cleaning, so the stored values are the hashed ones.
	e.SealChain(1, domain.GenesisHash)
	if !e.VerifyHash() {
		t.Fatal("sealed event must verify")
	}
}

func TestCheckAuditEvent_RejectsNilAndNoTenant(t *testing.T) {
	if checkAuditEvent(nil) == nil || checkAuditEvent(&domain.AuditEvent{}) == nil {
		t.Fatal("nil event and missing tenant must be refused")
	}
}
