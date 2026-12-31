// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package ai

import (
	"regexp"
	"strings"
)

var (
	amountInText = regexp.MustCompile(`(?i)(\d[\d.,\s]*(fcfa|f cfa|xaf|xof|eur|euros?|usd|us dollars?|dollars?|ngn|nairas?|mad|dirhams?|ghs|cedis?|zar|rands?|millions?|milliards?|billions?)\b|\d[\d.,\s]*(k|m|md)?\s*[€$£]|[€$£]\s*\d)`)
	allSpaces    = regexp.MustCompile(`[\s\x{00A0}\x{202F}]+`)
)

// HasForeignAmount reports whether the narrative states an amount of money other
// than the report's own exposure. A language model may add one (a rounding, a
// sector average); such a text is discarded for the template, because the board
// would read an amount nobody entered (ADR 0019).
func (n BoardNarrative) HasForeignAmount(p BoardPosture) bool {
	parts := append([]string{n.ExecutiveSummary, n.RiskCommentary, n.ComplianceCommentary, n.FinancialCommentary}, n.Recommendations...)
	for _, text := range parts {
		text = allSpaces.ReplaceAllString(text, " ")
		if p.Exposure.Quantified() {
			text = strings.ReplaceAll(text, p.Exposure.Label(p.Locale.Normalize() == LocaleEN), "")
		}
		if amountInText.MatchString(text) {
			return true
		}
	}
	return false
}
