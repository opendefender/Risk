// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package textfold

import (
	"testing"
	"unicode/utf8"
)

func TestFold(t *testing.T) {
	for in, want := range map[string]string{
		"Défaillance":   "defaillance",
		"DÉFAILLANCE":   "defaillance",
		"Conformité":    "conformite",
		"Ça où naïveté": "ca ou naivete",
		"plain 42 %":    "plain 42 %",
		"":              "",
	} {
		if got := Fold(in); got != want {
			t.Errorf("Fold(%q) = %q, want %q", in, got, want)
		}
	}
}

// translate() pairs letters by position: a missing one would shift the rest.
func TestTableHalvesHaveTheSameLength(t *testing.T) {
	if a, p := utf8.RuneCountInString(Accented), utf8.RuneCountInString(Plain); a != p || a == 0 {
		t.Fatalf("table halves differ: %d accented, %d plain", a, p)
	}
}

func TestContains(t *testing.T) {
	if !Contains("Fuite de données", "donnees") {
		t.Error("an accented text must match its plain spelling")
	}
	if Contains("Fuite de données", "phishing") {
		t.Error("unrelated text must not match")
	}
}
