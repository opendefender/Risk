// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package compliance

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func umoaCyberControl(t *testing.T, code string) CatalogControl {
	t.Helper()
	cat, ok := Get("umoa-cyber-2026")
	if !ok {
		t.Fatal("umoa-cyber-2026 catalogue not registered")
	}
	for _, c := range cat.Controls {
		if c.ReferenceCode == code {
			return c
		}
	}
	t.Fatalf("umoa-cyber-2026: control %s not found", code)
	return CatalogControl{}
}

// Every article that binds the institution (4 to 46, and 49) has a control, the
// others have none, and each code carries the number of the article it cites.
func TestUMOACyber_CoversEveryBindingArticle(t *testing.T) {
	cat, _ := Get("umoa-cyber-2026")
	code := regexp.MustCompile(`^UMOA-CYB-(\d{2})[A-F]$`)
	covered := map[int]bool{}
	for _, c := range cat.Controls {
		m := code.FindStringSubmatch(c.ReferenceCode)
		if m == nil {
			t.Errorf("%q is not UMOA-CYB-<article><letter>", c.ReferenceCode)
			continue
		}
		n, _ := strconv.Atoi(m[1])
		covered[n] = true
		cite := regexp.MustCompile(fmt.Sprintf(`^Circulaire n°011-2026/CB/CS \(cybersécurité, UMOA\), art\. %d(,|$)`, n))
		if !cite.MatchString(c.SourceReference) {
			t.Errorf("%s cites %q, want article %d first", c.ReferenceCode, c.SourceReference, n)
		}
	}
	for n := 1; n <= 50; n++ {
		binding := (n >= 4 && n <= 46) || n == 49
		if covered[n] != binding {
			t.Errorf("art. %d: has a control = %v, want %v", n, covered[n], binding)
		}
	}
}

// A wrong deadline is worse than a missing one: each figure of the text is locked.
func TestUMOACyber_KeepsTheDeadlinesOfTheText(t *testing.T) {
	for code, wants := range map[string][]string{
		"UMOA-CYB-08C": {"au moins une fois par an"},
		"UMOA-CYB-09A": {"au moins une fois par an"},
		"UMOA-CYB-09C": {"au moins une fois par an"},
		"UMOA-CYB-09D": {"au moins une fois par an"},
		"UMOA-CYB-10C": {"sans délai", "chaque trimestre"},
		"UMOA-CYB-10D": {"au moins une fois par an"},
		"UMOA-CYB-13B": {"une fois par an", "tous les cinq ans", "tous les trois ans pour un EBIS"},
		"UMOA-CYB-15A": {"tous les trois ans"},
		"UMOA-CYB-17A": {"tous les trois ans"},
		"UMOA-CYB-19A": {"tous les deux ans"},
		"UMOA-CYB-21A": {"au moins une fois par an"},
		"UMOA-CYB-24A": {"une fois par trimestre", "une fois par an pour les autres"},
		"UMOA-CYB-24C": {"tous les deux ans"},
		"UMOA-CYB-25B": {"au moins une fois par an"},
		"UMOA-CYB-37B": {"annuels"},
		"UMOA-CYB-37E": {"tous les deux ans pour un EBIS", "tous les trois ans pour les autres"},
		"UMOA-CYB-38D": {"au moins une fois par an"},
		"UMOA-CYB-41A": {"une fois par an", "tous les cinq ans", "tous les trois ans pour un EBIS"},
		"UMOA-CYB-45A": {"30 avril"},
		"UMOA-CYB-46A": {"dix heures suivant sa détection", "Commission Bancaire et à la BCEAO"},
		"UMOA-CYB-46B": {"trente-six heures suivant la détection", "Commission Bancaire et à la BCEAO"},
		"UMOA-CYB-46C": {"soixante-douze heures suivant la notification", "Commission Bancaire et à la BCEAO"},
		"UMOA-CYB-46D": {"trente jours calendaires après l'envoi du rapport détaillé", "Commission Bancaire et à la BCEAO"},
		"UMOA-CYB-49A": {"six mois suivant l'entrée en vigueur du 1er janvier 2027", "dix-huit mois"},
		"UMOA-CYB-49B": {"chaque trimestre"},
	} {
		c := umoaCyberControl(t, code)
		for _, want := range wants {
			if !strings.Contains(c.Description, want) {
				t.Errorf("%s description lacks %q", code, want)
			}
		}
	}
}

// A duty that binds only some institutions, or some cases, says which.
func TestUMOACyber_NamesTheInstitutionsBound(t *testing.T) {
	for code, want := range map[string]string{
		"UMOA-CYB-04B": "ni aux EBIS, ni aux holdings bancaires",
		"UMOA-CYB-05C": "Pour une compagnie financière ou une holding bancaire",
		"UMOA-CYB-06B": "filiale d'une compagnie financière ou d'une holding bancaire",
		"UMOA-CYB-31B": "caractère obligatoire pour les accès privilégiés",
		"UMOA-CYB-34D": "ne vise pas les droits d'audit et d'accès de la Commission Bancaire",
		"UMOA-CYB-34A": "En cas de recours au cloud pour des fonctions essentielles ou des données sensibles",
		"UMOA-CYB-35E": "Pour un EBIS régional",
	} {
		if c := umoaCyberControl(t, code); !strings.Contains(c.Description, want) {
			t.Errorf("%s must say whom it binds: %q", code, want)
		}
	}
	cat, _ := Get("umoa-cyber-2026")
	if !strings.Contains(cat.Description, "microfinance ne sont pas visées") {
		t.Error("the catalogue description must say microfinance institutions are out of scope")
	}
}
