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

// catalogue is a set of entries that can be matched against a message.
type catalogue struct {
	exact    map[string]entry
	patterns []pattern
	// nested words the values captured by {n:t}.
	nested *catalogue
}

var (
	// all words what the server answers to a request.
	all *catalogue
	// notices words the lines of a notification or an e-mail. Those carry text
	// people typed, so only the sentences the server writes in them are matched,
	// never the API or validation messages and their open patterns.
	notices *catalogue

	verb        = regexp.MustCompile(`%%|%[-+# 0]*[0-9]*(?:\.[0-9]+)?[sqdvf]`)
	placeholder = regexp.MustCompile(`\{([0-9]+)(:t)?\}`)
)

func init() {
	all = newCatalogue(apiEntries, validationEntries, resourceEntries(), errorEntries, noticeEntries, screenEntries, planEntries, termEntries, fieldRuleEntries())
	all.nested = all
	notices = newCatalogue(noticeEntries)
	notices.nested = newCatalogue(termEntries)
}

func newCatalogue(groups ...[]entry) *catalogue {
	c := &catalogue{exact: map[string]entry{}}
	for _, group := range groups {
		for _, e := range group {
			c.add(e)
		}
	}
	// A source that opens with fixed text is matched before one that opens with
	// a value, which would otherwise swallow that opening.
	sort.SliceStable(c.patterns, func(i, j int) bool {
		a, b := opensWithValue(c.patterns[i].src), opensWithValue(c.patterns[j].src)
		if a != b {
			return b
		}
		return c.patterns[i].literal > c.patterns[j].literal
	})
	return c
}

func opensWithValue(src string) bool {
	loc := verb.FindStringIndex(src)
	return loc != nil && loc[0] == 0
}

func (c *catalogue) add(e entry) {
	if !verb.MatchString(e.src) {
		c.exact[e.src] = e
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
	c.patterns = append(c.patterns, pattern{entry: e, re: regexp.MustCompile(re.String()), literal: literal})
}

// Translate returns msg worded in l, or msg unchanged when the catalogue does
// not know it.
func Translate(l Lang, msg string) string {
	if out, ok := all.lookup(l, msg, 0); ok {
		return out
	}
	return msg
}

// Known reports whether the catalogue has wording for msg.
func Known(msg string) bool {
	_, ok := all.lookup(FR, msg, 0)
	return ok
}

// The two control characters that enclose typed text inside a notice.
const (
	openMark  = "\x02"
	closeMark = "\x03"
)

var (
	marked = regexp.MustCompile("\x02([^\x02\x03]*)\x03")
	marks  = strings.NewReplacer(openMark, "", closeMark, "")
)

// Verbatim marks text a person typed, so TranslateText leaves it exactly as it
// is. A producer of a notice wraps such values in it; TranslateText and Plain
// remove the marks.
func Verbatim(s string) string {
	s = marks.Replace(s)
	if s == "" {
		return ""
	}
	return openMark + s + closeMark
}

// Plain removes the Verbatim marks, for a text sent as it was written (a chat
// message, a ticket).
func Plain(s string) string { return marks.Replace(s) }

// TranslateText translates the subject or body of a notice line by line, with
// the notice sentences only. Text marked Verbatim is never matched.
func TranslateText(l Lang, text string) string {
	var typed []string
	text = marked.ReplaceAllStringFunc(text, func(m string) string {
		typed = append(typed, Plain(m))
		return openMark + strconv.Itoa(len(typed)-1) + closeMark
	})
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if out, ok := notices.lookup(l, line, 0); ok {
			lines[i] = out
		}
	}
	text = marked.ReplaceAllStringFunc(strings.Join(lines, "\n"), func(m string) string {
		n, err := strconv.Atoi(Plain(m))
		if err != nil || n < 0 || n >= len(typed) {
			return Plain(m)
		}
		return typed[n]
	})
	return Plain(text)
}

// maxMatched is the longest text, in bytes, the patterns are run against.
const maxMatched = 4096

// maxDepth bounds the recursion of {n:t}.
const maxDepth = 3

func (c *catalogue) lookup(l Lang, msg string, depth int) (string, bool) {
	if msg == "" {
		return msg, false
	}
	if e, ok := c.exact[msg]; ok {
		if out := e.rendering(l); out != "" {
			return out, true
		}
		return msg, true
	}
	// A longer text is not one of the server's sentences, and running every
	// pattern over it would cost for nothing.
	if len(msg) > maxMatched {
		return msg, false
	}
	for _, p := range c.patterns {
		m := p.re.FindStringSubmatch(msg)
		if m == nil {
			continue
		}
		out := p.rendering(l)
		if out == "" && strings.Contains(p.src, "(s)") {
			out = asTemplate(p.src) // right language, but the count has to agree
		}
		if out == "" {
			return msg, true
		}
		out = agree(l, out, placeholder, func(ph string) (int, bool) {
			i, err := strconv.Atoi(placeholder.FindStringSubmatch(ph)[1])
			if err != nil || i < 1 || i >= len(m) {
				return 0, false
			}
			n, err := strconv.Atoi(m[i])
			return n, err == nil
		})
		return placeholder.ReplaceAllStringFunc(out, func(ph string) string {
			parts := placeholder.FindStringSubmatch(ph)
			n, _ := strconv.Atoi(parts[1])
			if n < 1 || n >= len(m) {
				return ph
			}
			if parts[2] != "" && depth < maxDepth {
				if out, ok := c.nested.lookup(l, m[n], depth+1); ok {
					return out
				}
			}
			return m[n]
		}), true
	}
	return msg, false
}
