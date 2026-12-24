// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package compliance

import (
	"strings"
	"testing"
)

func bceaoControl(t *testing.T, code string) CatalogControl {
	t.Helper()
	cat, ok := Get("bceao")
	if !ok {
		t.Fatal("bceao catalogue not registered")
	}
	for _, c := range cat.Controls {
		if c.ReferenceCode == code {
			return c
		}
	}
	t.Fatalf("bceao: control %s not found", code)
	return CatalogControl{}
}

// ME-5 must test the ceilings of Instruction n°020, in force 2026-11-02 (#1182).
func TestBCEAO_ME5_FollowsInstruction020(t *testing.T) {
	c := bceaoControl(t, "BCEAO-ME-5")
	if !strings.Contains(c.SourceReference, "modifiée par l'Instruction n°020 du 08/10/2026") || !strings.HasSuffix(c.SourceReference, "art. 31") {
		t.Errorf("ME-5 cites %q, want 008-05-2015 as amended by n°020, art. 31", c.SourceReference)
	}
	for _, want := range []string{"quatre millions", "quinze millions", "autorisation préalable"} {
		if !strings.Contains(c.Description, want) {
			t.Errorf("ME-5 description lacks %q", want)
		}
	}
	for _, stale := range []string{"deux millions", "dix millions", "deux cent mille", "autorisation expresse"} {
		if strings.Contains(c.Description, stale) {
			t.Errorf("ME-5 still carries the superseded %q", stale)
		}
	}
}

// Article 34 (placement of the counterpart funds) is modelled (#1182 criterion 3).
func TestBCEAO_ME12_ModelsArticle34(t *testing.T) {
	c := bceaoControl(t, "BCEAO-ME-12")
	if !strings.Contains(c.SourceReference, "Instruction n°020 du 08/10/2026") || !strings.HasSuffix(c.SourceReference, "art. 34") {
		t.Errorf("ME-12 cites %q, want art. 34 as amended by n°020", c.SourceReference)
	}
	if !strings.Contains(c.Description, "65 %") {
		t.Error("ME-12 must state the 65 % demand-deposit floor")
	}
}

// SURV-1/2 must not cite Instruction 127-07-08, repealed by 001-03-2021 art. 16 (#1189).
func TestBCEAO_NoRepealedSurveillanceInstruction(t *testing.T) {
	cat, _ := Get("bceao")
	for _, c := range cat.Controls {
		if strings.Contains(c.SourceReference, "127-07-08") {
			t.Errorf("%s cites the repealed Instruction 127-07-08", c.ReferenceCode)
		}
	}
	c := bceaoControl(t, "BCEAO-SURV-2")
	if !strings.Contains(c.Description, "deux heures") || !strings.Contains(c.Description, "trois jours calendaires") {
		t.Error("SURV-2 must give the 2-hour threshold and the 3-day report of 001-03-2021 art. 10")
	}
}

// The 2.0.0 changelog must account for every row: each control is added, changed
// or carried over unchanged, and the retired code is gone for good.
func TestBCEAO_Changelog2_0_0AccountsForEveryRow(t *testing.T) {
	cat, _ := Get("bceao")
	if cat.ContentVersion != "2.0.0" {
		t.Fatalf("bceao ContentVersion = %q, want 2.0.0", cat.ContentVersion)
	}
	var entry *ChangelogEntry
	for i := range cat.Changelog {
		if cat.Changelog[i].Version == "2.0.0" {
			entry = &cat.Changelog[i]
		}
	}
	if entry == nil {
		t.Fatal("bceao has no 2.0.0 changelog entry")
	}
	unchanged := []string{
		"BCEAO-CHQ-1", "BCEAO-CARTE-1", "BCEAO-CARTE-3", "BCEAO-VIR-1", "BCEAO-VIR-2",
		"BCEAO-ME-4", "BCEAO-ME-7", "BCEAO-ME-8", "BCEAO-ME-9", "BCEAO-ME-11",
	}
	seen := map[string]string{}
	for kind, codes := range map[string][]string{"added": entry.Added, "changed": entry.Changed, "unchanged": unchanged} {
		for _, code := range codes {
			if prev, dup := seen[code]; dup {
				t.Errorf("%s listed as both %s and %s", code, prev, kind)
			}
			seen[code] = kind
		}
	}
	live := map[string]bool{}
	for _, c := range cat.Controls {
		live[c.ReferenceCode] = true
		if _, ok := seen[c.ReferenceCode]; !ok {
			t.Errorf("%s is in the catalogue but not accounted for in 2.0.0", c.ReferenceCode)
		}
	}
	for code := range seen {
		if !live[code] {
			t.Errorf("%s is listed in 2.0.0 but not in the catalogue", code)
		}
	}
	for _, code := range entry.Retired {
		if live[code] {
			t.Errorf("%s is retired but still in the catalogue", code)
		}
	}
	if len(entry.Retired) != 1 || entry.Retired[0] != "BCEAO-CARTE-4" {
		t.Errorf("Retired = %v, want [BCEAO-CARTE-4]", entry.Retired)
	}
}
