// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

import (
	"strings"
	"unicode/utf8"
)

// Column bounds for the audit tables, in BYTES.
//
// PostgreSQL counts varchar(n) in characters, so a value of n bytes always fits
// (a character is at least one byte). Bounding by bytes is the simpler and the
// safe side of that: a multi-byte value is cut a little earlier than the column
// would force, never later. text columns carry no database limit; their bound
// here only keeps a client from storing an arbitrary amount in the trail.
//
// These mirror the struct tags of AuditEvent (governance.go) and AuthAuditLog
// (membership.go). A column change there must change the constant here.
const (
	AuditRequestIDMaxLen  = 64  // audit_events.request_id varchar(64)
	AuditIPMaxLen         = 64  // audit_events.ip_address varchar(64)
	AuditUserAgentMaxLen  = 512 // audit_events.user_agent text; same bound as session user agents
	AuditActorLabelMaxLen = 128 // audit_events.actor_label varchar(128)
	AuditEntityIDMaxLen   = 128 // audit_events.entity_id varchar(128)
	AuditPathMaxLen       = 255 // audit_events.path varchar(255)
	AuditMethodMaxLen     = 8   // audit_events.method varchar(8)

	AuthAuditIPMaxLen          = 45  // auth_audit_logs.ip varchar(45)
	AuthAuditUserAgentMaxLen   = 512 // auth_audit_logs.user_agent text
	AuthAuditFingerprintMaxLen = 255 // auth_audit_logs.device_fingerprint varchar(255)
	AuthAuditActionMaxLen      = 64  // auth_audit_logs.action, no column limit
	AuthAuditGeoCountryLen     = 2   // auth_audit_logs.geo_country varchar(2)
)

// SanitizeAuditText makes a client-influenced value safe to store and to hash:
// valid UTF-8 (invalid bytes are dropped), no NUL, no other C0 control
// character except tab, no DEL, and at most maxBytes bytes, cut on a rune
// boundary so the result is still valid UTF-8. PostgreSQL refuses a text or
// varchar value holding NUL or invalid UTF-8, or one longer than the column; the
// refused row used to take the audit entry with it (GHSA-85r4-9cw2-62cx).
//
// It is idempotent, so sanitising a value twice stores the same bytes the hash
// covered. A maxBytes of zero or less yields "".
func SanitizeAuditText(s string, maxBytes int) string {
	if maxBytes <= 0 || s == "" {
		return ""
	}
	if !needsCleaning(s) {
		return cutOnRune(s, maxBytes)
	}
	s = strings.ToValidUTF8(s, "")
	s = strings.Map(func(r rune) rune {
		if (r < 0x20 && r != '\t') || r == 0x7f {
			return -1
		}
		return r
	}, s)
	return cutOnRune(s, maxBytes)
}

func needsCleaning(s string) bool {
	if !utf8.ValidString(s) {
		return true
	}
	for i := 0; i < len(s); i++ {
		if b := s[i]; (b < 0x20 && b != '\t') || b == 0x7f {
			return true
		}
	}
	return false
}

func cutOnRune(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	cut := maxBytes
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}

// SanitizeCountryCode returns s upper-cased when it is exactly two ASCII
// letters, and "" otherwise. A country code is never truncated: "USA" cut to
// "US" would record a country nobody sent.
func SanitizeCountryCode(s string) string {
	if len(s) != AuthAuditGeoCountryLen {
		return ""
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
			return ""
		}
	}
	return strings.ToUpper(s)
}

// SanitizeAuditEvent bounds every client-influenced field of e in place. The
// repository calls it before sealing, so the hash covers the stored values.
func SanitizeAuditEvent(e *AuditEvent) {
	e.RequestID = SanitizeAuditText(e.RequestID, AuditRequestIDMaxLen)
	e.IPAddress = SanitizeAuditText(e.IPAddress, AuditIPMaxLen)
	e.UserAgent = SanitizeAuditText(e.UserAgent, AuditUserAgentMaxLen)
	e.ActorLabel = SanitizeAuditText(e.ActorLabel, AuditActorLabelMaxLen)
	e.EntityID = SanitizeAuditText(e.EntityID, AuditEntityIDMaxLen)
	e.Path = SanitizeAuditText(e.Path, AuditPathMaxLen)
	e.Method = SanitizeAuditText(e.Method, AuditMethodMaxLen)
}
