// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Every shipped enum value must have a hand-written label; a missing one would
// render as the raw unaccented key.
func TestEnumLabels_CoverEveryShippedValue(t *testing.T) {
	for _, cat := range AssetCategories {
		for _, d := range DefaultAttributes(cat) {
			for _, v := range d.Enum {
				if _, ok := enumValueLabels[v]; !ok {
					t.Errorf("%s.%s: enum value %q has no display label", cat, d.Key, v)
				}
			}
		}
	}
}

func TestAttributeDef_SerialisesAccentedLabelsAndKeepsStoredValues(t *testing.T) {
	var env AttributeDef
	for _, d := range DefaultAttributes(CategoryServer) {
		if d.Key == "environment" {
			env = d
		}
	}
	raw, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Enum       []string             `json:"enum"`
		EnumLabels map[string]EnumLabel `json:"enum_labels"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(got.Enum, "developpement") {
		t.Fatalf("stored value must stay unaccented, got %v", got.Enum)
	}
	if l := got.EnumLabels["developpement"]; l.FR != "Développement" || l.EN != "Development" {
		t.Errorf("label = %+v", l)
	}
	if got := EnumLabelFor("repartiteur-de-charge").FR; got != "Répartiteur de charge" {
		t.Errorf("label = %q", got)
	}
	if got := EnumLabelFor("tenant-defined").FR; got != "tenant-defined" {
		t.Errorf("unknown value must fall back to itself, got %q", got)
	}
}

func TestNetworkDeviceType_AllowsOperatorLinkAndOther(t *testing.T) {
	for _, d := range DefaultAttributes(CategoryNetwork) {
		if d.Key != "device_type" {
			continue
		}
		for _, want := range []string{"lien-operateur", "autre"} {
			if !slices.Contains(d.Enum, want) {
				t.Errorf("device_type must allow %q, got %v", want, d.Enum)
			}
		}
		return
	}
	t.Fatal("network schema has no device_type")
}

// #1868 review — the derived labels are an API concern; the JSONB column keeps
// only the definitions, so a corrected label is never shadowed by a stale copy.
func TestAttributeDefList_ValueStoresNoEnumLabels(t *testing.T) {
	l := AttributeDefList{{Key: "environment", Type: AttrEnum, Enum: []string{"developpement"}}}
	v, err := l.Value()
	if err != nil {
		t.Fatal(err)
	}
	s, ok := v.(string)
	if !ok {
		t.Fatalf("Value() returned %T, want string", v)
	}
	if strings.Contains(s, "enum_labels") {
		t.Fatalf("stored JSON carries enum_labels: %s", s)
	}
	if !strings.Contains(s, "developpement") {
		t.Fatalf("stored JSON lost the enum value: %s", s)
	}
}
