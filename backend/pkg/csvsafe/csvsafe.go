// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Package csvsafe keeps text typed by a user from becoming a formula in the
// spreadsheet that opens one of our CSV files.
//
// A cell starting with = + - @ is executed by Excel and Sheets on open. An
// apostrophe in front makes the cell text. encoding/csv quotes cells, which does
// not prevent this.
//
// The rules are those of escapeCell in frontend/src/shared/datatable/exportCsv.ts.
// Change both together.
package csvsafe

import (
	"regexp"
	"strings"
)

var negativeNumber = regexp.MustCompile(`^-\d+(?:[.,]\d+)?$`)

// Row guards the cells of one record, in order. Pass the result to a csv.Writer,
// which does the quoting.
func Row(cells ...string) []string {
	out := make([]string, len(cells))
	for i, s := range cells {
		out[i] = Cell(s, i)
	}
	return out
}

// Cell guards the text of the cell at the given column, counted from 0.
//
// The start of our cell is not the only start of a cell. We separate with commas,
// but Excel splits on ";" in a French locale, and there a quote in the middle of a
// line protects nothing: what follows a ";", a tab or a line break (bare CR
// included) inside our cell can open a cell of its own.
//
// A plain negative number stays a number, except in the first column: split on
// ";", the line `-5,2+cmd|…` is a single cell, and a formula.
func Cell(s string, column int) string {
	if column > 0 && negativeNumber.MatchString(s) {
		return s
	}
	var b strings.Builder
	if strings.HasPrefix(s, "\t") || strings.HasPrefix(s, "\r") || opensFormula(s) {
		b.WriteByte('\'')
	}
	for i := 0; i < len(s); i++ {
		b.WriteByte(s[i])
		if strings.IndexByte(";\t\r\n", s[i]) >= 0 && opensFormula(s[i+1:]) {
			b.WriteByte('\'')
		}
	}
	return b.String()
}

// opensFormula ignores leading quotes: the reader drops them.
func opensFormula(s string) bool {
	s = strings.TrimLeft(s, `"`)
	return s != "" && strings.IndexByte("=+-@", s[0]) >= 0
}
