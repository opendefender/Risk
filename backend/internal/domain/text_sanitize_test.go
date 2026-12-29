// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSanitizeAuditText(t *testing.T) {
	cases := []struct {
		name string
		in   string
		max  int
		want string
	}{
		{"plain kept", "abc", 64, "abc"},
		{"empty", "", 64, ""},
		{"zero bound", "abc", 0, ""},
		{"too long is cut", strings.Repeat("a", 65), 64, strings.Repeat("a", 64)},
		{"invalid utf8 dropped", "ab\xffcd\xc3", 64, "abcd"},
		{"NUL stripped", "a\x00b", 64, "ab"},
		{"C0 stripped, tab kept", "a\tb\nc\rd\x1be\x7ff", 64, "a\tbcdef"},
		{"cut on rune boundary", "aé" + "é", 3, "aé"},
		{"cut never splits a 4-byte rune", "a\U0001F600", 4, "a"},
		{"controls then bound", "\x00" + strings.Repeat("a", 70), 64, strings.Repeat("a", 64)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := SanitizeAuditText(tc.in, tc.max)
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
			if !utf8.ValidString(got) || strings.ContainsRune(got, 0) || len(got) > tc.max && tc.max > 0 {
				t.Fatalf("result %q is not storable", got)
			}
			if again := SanitizeAuditText(got, tc.max); again != got {
				t.Fatalf("not idempotent: %q -> %q", got, again)
			}
		})
	}
}

func TestSanitizeCountryCode(t *testing.T) {
	for in, want := range map[string]string{"fr": "FR", "US": "US", "USA": "", "": "", "X1": "", "é": "", "\x00\x00": ""} {
		if got := SanitizeCountryCode(in); got != want {
			t.Errorf("SanitizeCountryCode(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSanitizeAuditEvent_BoundsEveryColumn(t *testing.T) {
	long := strings.Repeat("é", 400)
	e := &AuditEvent{RequestID: long, IPAddress: long, UserAgent: long + "\x00", ActorLabel: long,
		EntityID: long, Path: long, Method: long}
	SanitizeAuditEvent(e)
	for name, c := range map[string]struct {
		v   string
		max int
	}{
		"request_id": {e.RequestID, AuditRequestIDMaxLen}, "ip": {e.IPAddress, AuditIPMaxLen},
		"ua": {e.UserAgent, AuditUserAgentMaxLen}, "actor_label": {e.ActorLabel, AuditActorLabelMaxLen},
		"entity_id": {e.EntityID, AuditEntityIDMaxLen}, "path": {e.Path, AuditPathMaxLen},
		"method": {e.Method, AuditMethodMaxLen},
	} {
		if len(c.v) > c.max || !utf8.ValidString(c.v) || strings.ContainsRune(c.v, 0) || c.v == "" {
			t.Errorf("%s not bounded: len=%d", name, len(c.v))
		}
	}
}
