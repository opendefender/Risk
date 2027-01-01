// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package domain

import "testing"

func TestValidEmailAddress_SignupCases(t *testing.T) {
	for in, want := range map[string]bool{
		"a@b": false, "a@b.": false, "@b.io": false, "a@.io": false, "a b@c.io": false,
		"a@b..io": false, "x <a@b.io>": false, "a@b.io,c@d.io": false, "a@b.io\r\nBcc: c@d.io": false,
		"a@b.io": true, "prenom.nom+risk@sous.exemple.cm": true,
	} {
		if got := ValidEmailAddress(in); got != want {
			t.Errorf("ValidEmailAddress(%q) = %v, want %v", in, got, want)
		}
	}
}
