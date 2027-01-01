// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package repository

import (
	"strings"

	"gorm.io/gorm"

	"github.com/opendefender/openrisk/pkg/textfold"
)

// likeAnyFolded builds "one of these columns contains q", whatever the case and
// the accents, as one parenthesised condition: the OR never escapes the tenant
// scope it is added to.
//
// columns are SQL written in this package, never user input. q is bound.
func likeAnyFolded(db *gorm.DB, q string, columns ...string) (string, []any) {
	postgres := db.Dialector.Name() == "postgres"
	text := strings.TrimSpace(q)
	if postgres {
		text = textfold.Fold(text)
	} else {
		// sqlite (unit tests) has no translate(): case only.
		text = strings.ToLower(text)
	}
	like := "%" + text + "%"

	parts := make([]string, 0, len(columns))
	args := make([]any, 0, 3*len(columns))
	for _, col := range columns {
		if postgres {
			parts = append(parts, "LOWER(translate("+col+", ?, ?)) LIKE ?")
			args = append(args, textfold.Accented, textfold.Plain, like)
		} else {
			parts = append(parts, "LOWER("+col+") LIKE ?")
			args = append(args, like)
		}
	}
	return "(" + strings.Join(parts, " OR ") + ")", args
}
