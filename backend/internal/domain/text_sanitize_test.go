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

func TestSanitizeAuditEvent_SummaryAndBeforeAfter(t *testing.T) {
	nested := map[string]interface{}{"k\x00": []interface{}{"a\x00b", "x\xffy"}}
	before := JSONMap{"title": "t\x00itle", "desc": "line1\nline2", "n": float64(3), "sub": nested, "tags": []string{"a\x00"}}
	e := &AuditEvent{Summary: "update risk " + strings.Repeat("s", 5000) + "\x00", Before: before, After: JSONMap{"bad\xff": "v"}}
	SanitizeAuditEvent(e)

	if len(e.Summary) != AuditSummaryMaxLen || strings.ContainsRune(e.Summary, 0) {
		t.Errorf("summary not bounded: len=%d", len(e.Summary))
	}
	if e.Before["title"] != "title" || e.Before["desc"] != "line1\nline2" || e.Before["n"] != float64(3) {
		t.Errorf("before cleaned wrongly: %#v", e.Before)
	}
	sub := e.Before["sub"].(map[string]interface{})
	list := sub["k"].([]interface{})
	if list[0] != "ab" || list[1] != "xy" {
		t.Errorf("nested strings: %#v", sub)
	}
	if got := e.Before["tags"].([]string); got[0] != "a" {
		t.Errorf("string slice: %#v", got)
	}
	if _, ok := e.After["bad"]; !ok {
		t.Errorf("keys must be cleaned: %#v", e.After)
	}
	// The caller's map is not mutated.
	if before["title"] != "t\x00itle" {
		t.Error("input map was mutated")
	}
	var nilEv AuditEvent
	SanitizeAuditEvent(&nilEv)
	if nilEv.Before != nil || nilEv.After != nil {
		t.Error("nil maps must stay nil")
	}
}
