// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"fmt"
	"strings"
)

// corrigendum is one correction to the French text of an act, published in the
// Official Journal after the act. The Publications Office serves the act as first
// published, so without these the catalogues would ship text the Official Journal
// has since corrected (#1893). Only corrections that touch an article a catalogue
// quotes are listed; the act's EUR-Lex page ("Document information") lists them all.
type corrigendum struct {
	Ref  string // Official Journal reference
	Old  string // text as first published, after textLines normalisation
	New  string // text as corrected
	Arts []int  // articles it applies to; nil means every article body
}

var corrigenda = map[string][]corrigendum{
	celexNIS2: {
		{Ref: "JO L, 2025/90613, 24.7.2025", Old: "à compter du traitement de l’incident", New: "à compter de la gestion de l’incident", Arts: []int{23}},
	},
	celexDORA: {
		{Ref: "JO L, 2024/90634, 25.10.2024", Old: "test de pénétration", New: "test d’intrusion"},
		{Ref: "JO L, 2024/90634, 25.10.2024", Old: "tests de pénétration", New: "tests d’intrusion"},
		{Ref: "JO L, 2025/90620, 30.7.2025", Old: "indicateurs de compromis,", New: "indicateurs de compromission,", Arts: []int{45}},
	},
}

// applyCorrigenda rewrites the articles in place. A correction that matches
// nothing is an error: either the source now carries it, and the entry must go,
// or the entry is wrong.
func applyCorrigenda(a act, cs []corrigendum) error {
	for _, c := range cs {
		n := 0
		arts := c.Arts
		if arts == nil {
			for k := range a.articles {
				arts = append(arts, k)
			}
		}
		for _, k := range arts {
			for i, l := range a.articles[k].body {
				n += strings.Count(l, c.Old)
				a.articles[k].body[i] = strings.ReplaceAll(l, c.Old, c.New)
			}
		}
		if n == 0 {
			return fmt.Errorf("corrigendum %s: %q not found in the source", c.Ref, c.Old)
		}
	}
	return nil
}

// corrigendaLine states the corrections applied, for the provenance block.
func corrigendaLine(celex string) string {
	var refs []string
	seen := map[string]bool{}
	for _, c := range corrigenda[celex] {
		if !seen[c.Ref] {
			seen[c.Ref] = true
			refs = append(refs, c.Ref)
		}
	}
	return "Corrected by: " + strings.Join(refs, "; ") + " (corrigenda applied by catalogsync)"
}
