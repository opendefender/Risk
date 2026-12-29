// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import "testing"

func TestFileSlug_TransliteratesAccents(t *testing.T) {
	cases := []struct{ in, want string }{
		{"COBAC (CEMAC) — Contrôle interne", "cobac-cemac-controle-interne"},
		{"Référentiel été", "referentiel-ete"},
		{"ISO/IEC 27001", "iso-iec-27001"},
		{"", ""},
	}
	for _, c := range cases {
		if got := fileSlug(c.in); got != c.want {
			t.Errorf("fileSlug(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	if got := reportFilename("COBAC (CEMAC) — Contrôle interne", "2022"); got != "compliance-report-cobac-cemac-controle-interne-2022.pdf" {
		t.Errorf("reportFilename = %q", got)
	}
}
