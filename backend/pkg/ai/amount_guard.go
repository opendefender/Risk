// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package ai

import (
	"regexp"
	"strings"
)

// The ways a sum is written in French and English: "103,5 M FCFA", "3 MFCFA",
// "200 k€", "EUR 2.5M", "$2", "4,5 millions", "dix millions de francs CFA", "41 327 DT", "5 000 DH", "5,000 Canadian dollars".
const (
	amountNumber     = `\d[\d.,'’ ]*`
	amountMultiplier = `(?:k|m|md|mds|mn|mrds?|b|bn|tn|mille|thousand|millions?|milliards?|billions?|trillions?)`
	amountCode       = `(?:f ?cfa|xaf|xof|eur|usd|us ?dollars?|ngn|mad|ghs|zar|cad|chf|gbp|tnd|dzd|dt|da|dhs?|kes)`
	amountName       = `(?:(?:american|canadian|tunisian|algerian|moroccan|nigerian|ghanaian|south african) )?(?:cfa|francs?|euros?|dollars?|nairas?|dirhams?|cedis?|rands?|pounds?|livres?|dinars?)`
	amountSymbol     = `[€$£₦₵]`
	amountOf         = `(?:de |d['’]|of |\()?`
	amountWord       = `(?:un|deux|trois|quatre|cinq|six|sept|huit|neuf|dix|onze|douze|quinze|vingt|trente|quarante|cinquante|soixante|cents?|one|two|three|four|five|seven|eight|nine|ten|eleven|twelve|fifteen|twenty|thirty|forty|fifty|hundred)`
)

var (
	amountInText = regexp.MustCompile(`(?i)` + strings.Join([]string{
		amountNumber + amountMultiplier + `? ?` + amountOf + `(?:` + amountCode + `|` + amountName + `)\b`,
		`\b` + amountCode + ` ?:? ?\d`,
		`\d{1,3}(?:[ .]\d{3})+ ?F\b`,
		`\b` + amountWord + ` (?:millions?|milliards?|billions?|trillions?)\b`,
		amountNumber + amountMultiplier + `? ?` + amountSymbol,
		amountSymbol + ` ?\d`,
		amountNumber + `(?:millions?|milliards?|billions?|trillions?)\b`,
		`\b(?:cents?|mille|hundred|thousand|millions?|milliards?|billions?|trillions?) ` + amountOf + `(?:` + amountCode + `|` + amountName + `)\b`,
	}, `|`))
	emphasis  = strings.NewReplacer("*", "", "_", "") // Markdown a model may add
	allSpaces = regexp.MustCompile(`[\s\x{00A0}\x{202F}]+`)
	// digitBefore: what precedes is part of the same number, so "21 500 000 FCFA"
	// is not read as "2" followed by the report's own "1 500 000 FCFA".
	digitBefore = regexp.MustCompile(`(?:\d ?|\d[.,'’])$`)
)

// HasForeignAmount reports whether the narrative states an amount of money other
// than the report's own exposure. A language model may add one (a rounding, a
// sector average); such a text is discarded for the template, because the board
// would read an amount nobody entered (ADR 0019).
func (n BoardNarrative) HasForeignAmount(p BoardPosture) bool {
	parts := append([]string{n.ExecutiveSummary, n.RiskCommentary, n.ComplianceCommentary, n.FinancialCommentary}, n.Recommendations...)
	for _, text := range parts {
		text = allSpaces.ReplaceAllString(emphasis.Replace(text), " ")
		if p.Exposure.Quantified() {
			text = withoutAmount(text, p.Exposure.Label(p.Locale.Normalize() == LocaleEN))
		}
		if amountInText.MatchString(text) {
			return true
		}
	}
	return false
}

// withoutAmount removes the report's own amount, where it stands as a number of
// its own.
func withoutAmount(text, label string) string {
	var b strings.Builder
	for {
		i := strings.Index(text, label)
		if i < 0 {
			return b.String() + text
		}
		b.WriteString(text[:i])
		if digitBefore.MatchString(text[:i]) {
			b.WriteString(label)
		}
		text = text[i+len(label):]
	}
}
