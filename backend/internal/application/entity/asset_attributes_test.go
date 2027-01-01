// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A list attribute reaches the panel as items, so each can carry its label
// (#1989), and never as Go's "[a b]".
func TestAttrList(t *testing.T) {
	assert.Equal(t, []string{"clients", "mineurs"}, attrList([]interface{}{"clients", "", "mineurs"}))
	assert.Equal(t, []string{"a"}, attrList([]string{"a"}))
	assert.Nil(t, attrList("a"))
	assert.Empty(t, attrString([]interface{}{}))
	assert.Equal(t, "Yes", attrString(true))
}
