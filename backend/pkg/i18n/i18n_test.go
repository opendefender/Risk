// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package i18n

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParse(t *testing.T) {
	for header, want := range map[string]Lang{
		"": FR, "fr": FR, "fr-FR,en;q=0.5": FR, "de": FR,
		"en": EN, "en-GB": EN, " EN-us,fr": EN,
	} {
		assert.Equal(t, want, Parse(header), header)
	}
}

func TestTranslate(t *testing.T) {
	for _, tc := range []struct{ name, src, fr, en string }{
		{"exact", "invalid credentials",
			"E-mail ou mot de passe incorrect. Vérifiez-les, puis réessayez.",
			"Wrong email or password. Check them and try again."},
		{"resource", "risk not found",
			"Risque introuvable. Actualisez la page, puis réessayez.",
			"Risk not found. Reload the page and try again."},
		{"number", "name is longer than 80 characters",
			"Raccourcissez le nom à 80 caractères au plus.",
			"Shorten the name to 80 characters or fewer."},
		{"quoted value", `invalid date: 31/02`,
			"La date « 31/02 » n'est pas valide. Utilisez le format AAAA-MM-JJ.",
			`The date "31/02" is not valid. Use YYYY-MM-DD.`},
		{"nested", "question 3: question text is required",
			"Question 3 : Saisissez le texte de la question.",
			"Question 3: Enter the question text."},
		{"field name", "sms_gateway_url: target address is not allowed (must be a public https host)",
			"Adresse de la passerelle SMS : cette adresse n'est pas autorisée. Utilisez une adresse https publique.",
			"sms_gateway_url: this address is not allowed. Use a public https address."},
		{"unknown stays", "Nom d'hôte is required by nobody", "Nom d'hôte is required by nobody", "Nom d'hôte is required by nobody"},
		{"empty", "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.fr, Translate(FR, tc.src))
			assert.Equal(t, tc.en, Translate(EN, tc.src))
		})
	}
}

func TestTranslateText_KeepsWhatAPersonTyped(t *testing.T) {
	body := "A request is waiting for your decision.\n\nTitle: Close port 22\nWorkflow: CISO"
	assert.Equal(t,
		"Une demande attend votre décision.\n\nTitre : Close port 22\nCircuit : CISO",
		TranslateText(FR, body))
	assert.Equal(t, body, TranslateText(EN, body))
}

// Every rendering refers only to values its source captures, and no source is
// listed twice with two wordings.
func TestCatalogue_IsConsistent(t *testing.T) {
	seen := map[string]entry{}
	for _, group := range [][]entry{apiEntries, validationEntries, resourceEntries(), noticeEntries, planEntries, termEntries} {
		for _, e := range group {
			if prev, ok := seen[e.src]; ok {
				assert.Equal(t, prev, e, "two wordings for %q", e.src)
			}
			seen[e.src] = e
			captured := 0
			for _, v := range verb.FindAllString(e.src, -1) {
				if v != "%%" {
					captured++
				}
			}
			for _, out := range []string{e.fr, e.en} {
				for _, ref := range placeholder.FindAllStringSubmatch(out, -1) {
					n, _ := strconv.Atoi(ref[1])
					assert.LessOrEqual(t, n, captured, "%q refers to {%d}", e.src, n)
				}
			}
		}
	}
}

// The sign-in and reset wording never says whether an account exists.
func TestCatalogue_SignInDoesNotRevealAccounts(t *testing.T) {
	for _, l := range []Lang{FR, EN} {
		got := Translate(l, "invalid credentials")
		for _, hint := range []string{"introuvable", "n'existe", "not found", "does not exist", "no account"} {
			assert.NotContains(t, got, hint)
		}
	}
}
