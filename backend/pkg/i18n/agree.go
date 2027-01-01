// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package i18n

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Agree is fmt.Sprintf where each "(s)" of the format agrees with the last
// number before it: "%d risque(s)" reads "1 risque" or "3 risques". Only the
// format is changed, never a value, so a typed "(s)" stays. The format may hold
// only the verbs that verb knows (%s %q %d %v %f): another one would shift the
// count of the arguments.
func Agree(l Lang, format string, args ...any) string {
	arg := 0
	return fmt.Sprintf(agree(l, format, verb, func(v string) (int, bool) {
		if v == "%%" {
			return 0, false
		}
		arg++
		if !strings.HasSuffix(v, "d") || arg > len(args) {
			return 0, false
		}
		n, err := strconv.Atoi(fmt.Sprint(args[arg-1]))
		return n, err == nil
	}), args...)
}

// agree resolves the "(s)" of text. slot finds the places of its values and
// number says which of them are counts.
func agree(l Lang, text string, slot *regexp.Regexp, number func(string) (int, bool)) string {
	if !strings.Contains(text, "(s)") {
		return text
	}
	var out strings.Builder
	ending, last := "s", 0
	for _, loc := range slot.FindAllStringIndex(text, -1) {
		out.WriteString(strings.ReplaceAll(text[last:loc[0]], "(s)", ending))
		token := text[loc[0]:loc[1]]
		out.WriteString(token)
		if n, ok := number(token); ok {
			ending = "s"
			// French says "0 risque", English "0 risks".
			if n == 1 || (n == 0 && l == FR) {
				ending = ""
			}
		}
		last = loc[1]
	}
	out.WriteString(strings.ReplaceAll(text[last:], "(s)", ending))
	return out.String()
}

// asTemplate turns the verbs of a source into the {1}, {2} of a rendering.
func asTemplate(src string) string {
	n := 0
	return verb.ReplaceAllStringFunc(src, func(v string) string {
		if v == "%%" {
			return "%"
		}
		n++
		return "{" + strconv.Itoa(n) + "}"
	})
}
