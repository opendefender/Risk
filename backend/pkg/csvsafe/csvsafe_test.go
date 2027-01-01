// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package csvsafe

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The file is comma-separated, but the reader may not split it on commas: Excel
// with a French locale splits on ";", and some readers end a line on a bare CR.

// write is how the handlers use the guard: Row, then encoding/csv.
func write(t *testing.T, cells ...string) string {
	t.Helper()
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	require.NoError(t, w.Write(Row(cells...)))
	w.Flush()
	require.NoError(t, w.Error())
	return buf.String()
}

// read splits on separator and on any line break; a quote only counts at the
// start of a field. Same reader as the one in exportCsv.test.ts.
func read(text string, separator byte) []string {
	var fields []string
	at := func(i int) byte {
		if i < len(text) {
			return text[i]
		}
		return 0
	}
	for i := 0; i <= len(text); i++ {
		var field strings.Builder
		if at(i) == '"' {
			i++
			for i < len(text) && (text[i] != '"' || at(i+1) == '"') {
				if text[i] == '"' {
					i++
				}
				field.WriteByte(text[i])
				i++
			}
			i++
		}
		for i < len(text) && text[i] != separator && text[i] != '\r' && text[i] != '\n' {
			field.WriteByte(text[i])
			i++
		}
		fields = append(fields, field.String())
	}
	return fields
}

func TestCell_NeutralisesFormulas(t *testing.T) {
	for in, want := range map[string]string{
		"=1+1":         "'=1+1",
		"+1":           "'+1",
		"-cmd":         "'-cmd",
		"@SUM(A1)":     "'@SUM(A1)",
		`"=1+1`:        `'"=1+1`,
		"\tx":          "'\tx",
		"\rx":          "'\rx",
		"x;=1+1;y":     "x;'=1+1;y",
		`x;""=1+1`:     `x;'""=1+1`,
		"x\t=1":        "x\t'=1",
		"x\r=1+1":      "x\r'=1+1",
		"x\n=1":        "x\n'=1",
		"x\r\n- item":  "x\r\n'- item",
		"x;;=1":        "x;;'=1",
		"\t=1":         "'\t'=1",
		"é;=1":         "é;'=1",
		"-5+1":         "'-5+1",
		"-5\n":         "'-5\n",
		"x;-5":         "x;'-5",
		"-1,5,2":       "'-1,5,2",
		"trailing;":    "trailing;",
		`trailing;""`:  `trailing;""`,
		"plain\ntext":  "plain\ntext",
		"Mozilla/5.0 ": "Mozilla/5.0 ",
	} {
		require.Equal(t, want, Cell(in, 1), "Cell(%q, 1)", in)
	}
}

func TestCell_LeavesOrdinaryTextAlone(t *testing.T) {
	for _, text := range []string{
		"",
		"Panne du SI - site de Lyon",
		"a = b",
		"contact@example.com",
		"3 + 4",
		"l'accès; puis le reste",
		"2027-01-01",
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36",
	} {
		require.Equal(t, text, Cell(text, 0))
		require.Equal(t, text, Cell(text, 1))
	}
}

func TestCell_NegativeNumber(t *testing.T) {
	for _, n := range []string{"-5", "-1.5", "-1,5"} {
		require.Equal(t, n, Cell(n, 1), "a negative number stays a number")
		// Split on ";", the line `-5,2+cmd|…` is a single cell, and a formula.
		require.Equal(t, "'"+n, Cell(n, 0), "except in the first column")
	}
}

func TestRow_LeavesNoCellStartingWithAFormula(t *testing.T) {
	prefixes := []string{"", "x;", "x\r", "x\n", "x\r\n", "x\t", `x;"`, `x;""`, `"`, "x\n\"", "x;;"}
	for _, char := range []string{"=", "+", "-", "@"} {
		for _, prefix := range prefixes {
			payload := prefix + char + "cmd|' /C calc'!A0"
			for _, text := range []string{
				write(t, payload, "z"),
				write(t, "a", payload),
				write(t, "a", payload, payload),
			} {
				for _, separator := range []byte{',', ';', '\t'} {
					for _, cell := range read(text, separator) {
						require.Falsef(t, strings.HasPrefix(cell, char),
							"payload %q, separator %q: cell %q", payload, separator, cell)
					}
				}
			}
		}
	}
}
