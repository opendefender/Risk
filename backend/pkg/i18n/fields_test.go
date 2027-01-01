// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package i18n

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/pkg/validation"
)

// Every rule HumanizeErrors words has its own sentence in both languages.
func TestFieldRules_AreWorded(t *testing.T) {
	src, err := os.ReadFile("../validation/validator.go")
	require.NoError(t, err)
	found := regexp.MustCompile(`Sprintf\("(%s [^"]+)"`).FindAllStringSubmatch(string(src), -1)
	require.NotEmpty(t, found)
	for _, m := range found {
		msg := strings.Replace(strings.Replace(m[1], "%s", "Title", 1), "%s", "3", 1)
		fr := Translate(FR, msg)
		assert.True(t, strings.HasPrefix(fr, "Titre : "), "%q reads %q in French", msg, fr)
		assert.NotContains(t, fr, "{")
	}
}

// The risk forms answer with these sentences: each field they check has a name.
func TestFieldRules_NameTheRiskFields(t *testing.T) {
	src, err := os.ReadFile("../../internal/handler/risk_handler.go")
	require.NoError(t, err)
	fields := regexp.MustCompile(`json:"([a-z_]+)" validate:"[^"]*(?:required|min|max|uuid|oneof)[^"]*"`).FindAllStringSubmatch(string(src), -1)
	require.NotEmpty(t, fields)
	for _, m := range fields {
		label := strings.ReplaceAll(m[1], "_", " ")
		label = strings.ToUpper(label[:1]) + label[1:]
		_, ok := all.exact[label+" is required."]
		assert.True(t, ok, "no name for the field %q", label)
	}
}

func TestFieldRules_FromTheValidator(t *testing.T) {
	type form struct {
		Title       string  `json:"title" validate:"required"`
		Probability float64 `json:"probability" validate:"max=1"`
	}
	msgs := validation.HumanizeErrors(validation.ValidateStruct(form{Probability: 2}))
	assert.Equal(t, "Titre : ce champ est obligatoire.", Translate(FR, msgs["title"]))
	assert.Equal(t, "Title is required.", Translate(EN, msgs["title"]))
	assert.Equal(t, "Probabilité : la valeur maximale est 1.", Translate(FR, msgs["probability"]))
}

// A sentence that only ends like a rule is not taken for one.
func TestFieldRules_LeaveOtherSentencesAlone(t *testing.T) {
	const other = "The password must be at least 12 characters."
	assert.False(t, Known(other))
	assert.Equal(t, other, Translate(FR, other))
	assert.Equal(t, "Étiquettes : ce champ est obligatoire.", Translate(FR, "Tags[0] is required."))
}
