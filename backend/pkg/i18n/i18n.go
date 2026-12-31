// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

// Package i18n words the text the server sends to a person in French or English.
//
// The code keeps writing its messages once, where the failure happens. The
// catalogue maps that source string to the wording of each language, and the
// translation is applied where the text leaves the server: the HTTP response
// and the notification recorded for one recipient. A string the catalogue does
// not know is returned as it is.
//
// A source holding fmt verbs (%s, %q, %d, %v) matches any value in that place.
// Its renderings refer to the captured values as {1}, {2}; {1:t} translates the
// captured value too, for a field label or a nested message.
package i18n

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Lang is a supported interface language.
type Lang string

const (
	// FR is the default language of the product.
	FR Lang = "fr"
	// EN is English.
	EN Lang = "en"
)

// Parse reads the first language of an Accept-Language header or a stored
// locale ("en-GB", "en,fr;q=0.8"). Anything that is not English is French, the
// product's default.
func Parse(s string) Lang {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(s)), "en") {
		return EN
	}
	return FR
}

// entry is one source string and its two renderings. An empty rendering means
// the source already reads well in that language: the message is left as is.
type entry struct{ src, fr, en string }

func (e entry) rendering(l Lang) string {
	if l == EN {
		return e.en
	}
	return e.fr
}

type pattern struct {
	entry
	re      *regexp.Regexp
	literal int // bytes of fixed text: the more, the more specific
}

var (
	exact    = map[string]entry{}
	patterns []pattern

	verb        = regexp.MustCompile(`%%|%[-+# 0]*[0-9]*(?:\.[0-9]+)?[sqdvf]`)
	placeholder = regexp.MustCompile(`\{([0-9]+)(:t)?\}`)
)

func init() {
	for _, group := range [][]entry{apiEntries, validationEntries, resourceEntries(), noticeEntries, planEntries, termEntries} {
		for _, e := range group {
			add(e)
		}
	}
	// A source that opens with fixed text is matched before one that opens with
	// a value, which would otherwise swallow that opening.
	sort.SliceStable(patterns, func(i, j int) bool {
		a, b := opensWithValue(patterns[i].src), opensWithValue(patterns[j].src)
		if a != b {
			return b
		}
		return patterns[i].literal > patterns[j].literal
	})
}

func opensWithValue(src string) bool {
	loc := verb.FindStringIndex(src)
	return loc != nil && loc[0] == 0
}

func add(e entry) {
	if !verb.MatchString(e.src) {
		exact[e.src] = e
		return
	}
	var re strings.Builder
	re.WriteString(`(?s)^`)
	literal, last := 0, 0
	for _, loc := range verb.FindAllStringIndex(e.src, -1) {
		fixed := e.src[last:loc[0]]
		literal += len(fixed)
		re.WriteString(regexp.QuoteMeta(fixed))
		switch v := e.src[loc[0]:loc[1]]; {
		case v == "%%":
			re.WriteString("%")
		case strings.HasSuffix(v, "d"):
			re.WriteString(`(-?[0-9]+)`)
		case strings.HasSuffix(v, "q"):
			re.WriteString(`"(.*?)"`)
		default:
			re.WriteString(`(.+?)`)
		}
		last = loc[1]
	}
	literal += len(e.src) - last
	re.WriteString(regexp.QuoteMeta(e.src[last:]) + `$`)
	patterns = append(patterns, pattern{entry: e, re: regexp.MustCompile(re.String()), literal: literal})
}

// Translate returns msg worded in l, or msg unchanged when the catalogue does
// not know it.
func Translate(l Lang, msg string) string {
	if out, ok := lookup(l, msg, 0); ok {
		return out
	}
	return msg
}

// Known reports whether the catalogue has wording for msg.
func Known(msg string) bool {
	_, ok := lookup(FR, msg, 0)
	return ok
}

// TranslateText translates a message of several lines (a notification body)
// line by line, so each fixed sentence is matched on its own and whatever a
// person typed stays as they typed it.
func TranslateText(l Lang, text string) string {
	if out, ok := lookup(l, text, 0); ok {
		return out
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = Translate(l, line)
	}
	return strings.Join(lines, "\n")
}

// maxDepth bounds the recursion of {n:t}.
const maxDepth = 3

func lookup(l Lang, msg string, depth int) (string, bool) {
	if msg == "" {
		return msg, false
	}
	if e, ok := exact[msg]; ok {
		if out := e.rendering(l); out != "" {
			return out, true
		}
		return msg, true
	}
	for _, p := range patterns {
		m := p.re.FindStringSubmatch(msg)
		if m == nil {
			continue
		}
		out := p.rendering(l)
		if out == "" {
			return msg, true
		}
		return placeholder.ReplaceAllStringFunc(out, func(ph string) string {
			parts := placeholder.FindStringSubmatch(ph)
			n, _ := strconv.Atoi(parts[1])
			if n < 1 || n >= len(m) {
				return ph
			}
			if parts[2] != "" && depth < maxDepth {
				if out, ok := lookup(l, m[n], depth+1); ok {
					return out
				}
			}
			return m[n]
		}), true
	}
	return msg, false
}
