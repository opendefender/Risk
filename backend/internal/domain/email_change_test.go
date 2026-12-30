// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

import (
	"strings"
	"testing"
	"time"
)

func TestValidEmailAddress(t *testing.T) {
	long := strings.Repeat("a", 250) + "@b.io"
	for in, want := range map[string]bool{
		"john@example.org":       true,
		"j.o+tag@sub.example.fr": true,
		"":                       false,
		"john":                   false,
		"john@":                  false,
		"@example.org":           false,
		"john@example":           false,
		"john@.org":              false,
		"john@example.":          false,
		"Bob <bob@example.org>":  false,
		"a b@example.org":        false,
		"a@b.io,c@d.io":          false,
		long:                     false,
	} {
		if got := ValidEmailAddress(in); got != want {
			t.Errorf("ValidEmailAddress(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestEmailChangeToken_IsUsable(t *testing.T) {
	now := time.Now()
	spent := now
	cases := map[string]struct {
		tok  EmailChangeToken
		want bool
	}{
		"live":    {EmailChangeToken{ExpiresAt: now.Add(time.Minute)}, true},
		"expired": {EmailChangeToken{ExpiresAt: now.Add(-time.Minute)}, false},
		"used":    {EmailChangeToken{ExpiresAt: now.Add(time.Minute), UsedAt: &spent}, false},
	}
	for name, c := range cases {
		if got := c.tok.IsUsable(); got != c.want {
			t.Errorf("%s: IsUsable = %v, want %v", name, got, c.want)
		}
	}
}
