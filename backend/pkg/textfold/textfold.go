// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Package textfold compares text the way people type it: without case and
// without accents. "defaillance" and "DÉFAILLANCE" fold to the same string.
//
// Go and SQL fold with the SAME table. A search folds the typed text here and
// the stored text in the database, so the two must never disagree on a letter.
package textfold

import "strings"

// Accented and Plain are the two halves of one table, letter by letter: the
// accented Latin letters (Latin-1 and Latin Extended-A) and what each becomes.
// They are handed as they are to PostgreSQL's translate().
const (
	Accented = "ÀÁÂÃÄÅÇÈÉÊËÌÍÎÏÑÒÓÔÕÖÙÚÛÜÝàáâãäåçèéêëìíîïñòóôõöùúûüýÿĀāĂăĄąĆćĈĉĊċČčĎďĒēĔĕĖėĘęĚěĜĝĞğĠġĢģĤĥĨĩĪīĬĭĮįİĴĵĶķĹĺĻļĽľŃńŅņŇňŌōŎŏŐőŔŕŖŗŘřŚśŜŝŞşŠšŢţŤťŨũŪūŬŭŮůŰűŲųŴŵŶŷŸŹźŻżŽž"
	Plain    = "aaaaaaceeeeiiiinooooouuuuyaaaaaaceeeeiiiinooooouuuuyyaaaaaaccccccccddeeeeeeeeeegggggggghhiiiiiiiiijjkkllllllnnnnnnoooooorrrrrrssssssssttttuuuuuuuuuuuuwwyyyzzzzzz"
)

var folder = func() *strings.Replacer {
	from, to := []rune(Accented), []rune(Plain)
	pairs := make([]string, 0, 2*len(from))
	for i, r := range from {
		pairs = append(pairs, string(r), string(to[i]))
	}
	return strings.NewReplacer(pairs...)
}()

// Fold lower-cases s and drops its accents.
func Fold(s string) string { return strings.ToLower(folder.Replace(s)) }

// Contains reports whether s contains the already folded text q.
func Contains(s, q string) bool { return strings.Contains(Fold(s), q) }
