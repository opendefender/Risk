// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package domain

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func servedAttribute(t *testing.T, d AttributeDef) map[string]any {
	t.Helper()
	raw, err := json.Marshal(d)
	require.NoError(t, err)
	out := map[string]any{}
	require.NoError(t, json.Unmarshal(raw, &out))
	return out
}

// Every group and help the shipped schemas carry has its English (#1989).
func TestShippedAttributes_HaveEnglishGroupAndHelp(t *testing.T) {
	seen := 0
	for _, cat := range AssetCategories {
		for _, d := range DefaultAttributes(cat) {
			got := servedAttribute(t, d)
			if d.Group != "" {
				seen++
				assert.NotEmpty(t, got["group_en"], "group %q of %s/%s has no English", d.Group, cat, d.Key)
			}
			if d.Help != "" {
				seen++
				assert.NotEmpty(t, got["help_en"], "help %q of %s/%s has no English", d.Help, cat, d.Key)
			}
			assert.Equal(t, d.LabelEN, got["label_en"], "%s/%s", cat, d.Key)
		}
	}
	assert.Positive(t, seen)
}

// A schema stored before the help was reworded still gets its English.
func TestAttribute_OldStoredHelpKeepsItsEnglish(t *testing.T) {
	got := servedAttribute(t, AttributeDef{
		Key: "cpes", Label: "Logiciels (CPE)", Type: AttrStringList,
		Help: "cpe:2.3:a:apache:log4j:2.14.1 — sert à corréler les CVE à cet actif.",
	})
	assert.Contains(t, got["help_en"], "Used to match CVEs")
}

// What the organisation wrote itself is served as written, with no English of ours.
func TestAttribute_OwnWordingIsLeftAlone(t *testing.T) {
	shipped := DefaultAttributes(AssetCategories[0])[0]
	require.NotEmpty(t, shipped.LabelEN)
	shipped.Label = "Nom choisi par le client"
	shipped.Group = "Groupe du client"
	shipped.Help = "Aide du client"

	got := servedAttribute(t, shipped)
	assert.Equal(t, "Nom choisi par le client", got["label"])
	assert.NotContains(t, got, "label_en")
	assert.NotContains(t, got, "group_en")
	assert.NotContains(t, got, "help_en")
}

// An attribute the organisation created keeps its English even when it reads
// like one of ours.
func TestAttribute_OwnAttributeKeepsItsEnglish(t *testing.T) {
	shipped := DefaultAttributes(AssetCategories[0])[0]
	got := servedAttribute(t, AttributeDef{
		Key: "own_attribute", Label: "Nom interne", LabelEN: shipped.LabelEN, Type: AttrString,
	})
	assert.Equal(t, shipped.LabelEN, got["label_en"])
}
