// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Every origin explains itself in both languages (#1989).
func TestIncidentOrigins_BothLanguages(t *testing.T) {
	for _, o := range IncidentOrigins() {
		assert.NotEmpty(t, o.Label, o.Key)
		assert.NotEmpty(t, o.LabelEN, o.Key)
		assert.NotEmpty(t, o.Description, o.Key)
		assert.NotEmpty(t, o.DescriptionEN, o.Key)
		assert.NotEqual(t, o.Description, o.DescriptionEN, o.Key)
	}
}
