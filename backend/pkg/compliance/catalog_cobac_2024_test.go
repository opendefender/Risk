// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package compliance

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// cobac2024Articles is the outcome of each of the 42 articles of Règlement COBAC
// R-2024/01, as recorded in docs/compliance/reviews/cobac-r-2024-01-2026-12-28.md:
// true when the article carries at least one control.
func cobac2024Articles() map[int]bool {
	out := make(map[int]bool, 42)
	for n := 1; n <= 42; n++ {
		out[n] = true
	}
	for _, n := range []int{
		1, 3, // purpose, definitions
		10,     // definition; its text is cut short in the copy read
		42,     // publication
		35, 41, // not in the copy read: never write them from memory
	} {
		out[n] = false
	}
	return out
}

// TestCOBAC2024_CitesOnlyArticlesRead ties every control to one article, and every
// article to its recorded outcome (#1892). A control citing art. 35 or 41 fails here
// until their text has been read and this table is changed with the review record.
func TestCOBAC2024_CitesOnlyArticlesRead(t *testing.T) {
	cat, ok := Get("cobac-r-2024-01")
	if !ok {
		t.Fatal("cobac-r-2024-01 not registered")
	}
	code := regexp.MustCompile(`^COBAC-R24-(\d+)\.\d+$`)
	cited := map[int]bool{}
	for _, c := range cat.Controls {
		m := code.FindStringSubmatch(c.ReferenceCode)
		if m == nil {
			t.Errorf("%q does not follow COBAC-R24-<article>.<n>", c.ReferenceCode)
			continue
		}
		if want := "Règlement COBAC R-2024/01, art. " + m[1]; c.SourceReference != want {
			t.Errorf("%s: source %q, want %q", c.ReferenceCode, c.SourceReference, want)
		}
		if strings.TrimSpace(c.Description) == "" {
			t.Errorf("%s: no text", c.ReferenceCode)
		}
		n, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatal(err)
		}
		cited[n] = true
	}
	articles := cobac2024Articles()
	for n := range cited {
		if _, exists := articles[n]; !exists {
			t.Errorf("art. %d does not exist: the regulation has 42 articles", n)
		}
	}
	for n, want := range articles {
		if cited[n] != want {
			t.Errorf("art. %d: has a control = %v, recorded outcome = %v", n, cited[n], want)
		}
	}
}

// The gap opens the description, which the import picker shows in full and the onboarding
// step cuts after two lines: it has to be read before the import, not after.
func TestCOBAC2024_DescriptionNamesTheMissingArticles(t *testing.T) {
	cat, _ := Get("cobac-r-2024-01")
	if want := "Articles 35 et 41 non couverts ; rédigé d'après une reproduction non officielle du texte."; !strings.HasPrefix(cat.Description, want) {
		t.Errorf("description must open with %q, got %s", want, cat.Description)
	}
}

// R-2024/01 adds to R-2016/04 (art. 1): two frameworks, no shared code, so a tenant
// that imported "cobac" sees nothing change.
func TestCOBAC2024_IsSeparateFromR2016(t *testing.T) {
	old, _ := Get("cobac")
	cat, _ := Get("cobac-r-2024-01")
	if old.Version != "R-2016/04" || cat.Version != "R-2024/01" || old.Name == cat.Name {
		t.Errorf("the two COBAC catalogues are not told apart: %q %q / %q %q", old.Name, old.Version, cat.Name, cat.Version)
	}
	codes := map[string]bool{}
	for _, c := range old.Controls {
		codes[c.ReferenceCode] = true
	}
	for _, c := range cat.Controls {
		if codes[c.ReferenceCode] {
			t.Errorf("%s is used by both COBAC catalogues", c.ReferenceCode)
		}
	}
}
