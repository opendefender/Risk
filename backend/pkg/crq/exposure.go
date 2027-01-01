// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package crq

import (
	"fmt"
	"strings"
	"time"
)

// Exposure is a tenant's total annual loss as a document states it: the amount
// in the organisation's currency, how many of the active risks it adds up, and
// the rate it was converted at. The board report freezes it, and every report
// writes it through the methods below, so no document words it its own way.
//
// Amount is nil when no risk is quantified: there is nothing to print, and a
// zero would read as "no exposure" (ADR 0019).
type Exposure struct {
	QuantifiedRisks int       `json:"quantified_risks"`
	TotalRisks      int       `json:"total_risks"`
	Amount          *float64  `json:"amount"`
	AmountXAF       *float64  `json:"amount_xaf"`
	Currency        Currency  `json:"currency"`
	FXRateXAF       float64   `json:"fx_rate_xaf"`
	FXAsOf          time.Time `json:"fx_as_of"`
	FXSource        string    `json:"fx_source"`
	FormulaVersion  string    `json:"formula_version"`
	ComputedAt      time.Time `json:"computed_at"`
}

// Quantified reports whether there is an amount to print.
func (e Exposure) Quantified() bool { return e.Amount != nil }

// Missing is the number of active risks still to quantify.
func (e Exposure) Missing() int { return max(e.TotalRisks-e.QuantifiedRisks, 0) }

// Label is the amount ("15 245 EUR"), or "Non quantifiée".
func (e Exposure) Label(english bool) string {
	switch {
	case e.Amount != nil:
		return e.Currency.Format(*e.Amount)
	case english:
		return "Not quantified"
	default:
		return "Non quantifiée"
	}
}

// Coverage goes beside every total: "3 risques sur 12 chiffrés". Without an
// amount it says how many risks are to be quantified.
func (e Exposure) Coverage(english bool) string {
	n, total := e.QuantifiedRisks, e.TotalRisks
	switch {
	case !e.Quantified() && english:
		return fmt.Sprintf("%d %s to quantify", e.Missing(), plural(e.Missing(), "risk", english))
	case !e.Quantified():
		return fmt.Sprintf("%d %s à chiffrer", e.Missing(), plural(e.Missing(), "risque", english))
	case english:
		return fmt.Sprintf("%d of %d %s quantified", n, total, plural(total, "risk", english))
	default:
		return fmt.Sprintf("%d %s sur %d %s", n, plural(n, "risque", english), total, plural(n, "chiffré", english))
	}
}

// Method states how the amount is obtained and on which assumptions.
func (e Exposure) Method(english bool) string {
	if english {
		if !e.Quantified() {
			return "Method: a risk counts only once its loss amount and annual frequency are entered. No value is assumed for the others."
		}
		s := "Method: annual loss = loss per occurrence × occurrences per year, added over the quantified risks. " +
			"It is an average per year estimated from the figures the organisation entered, not an accounting figure: a given year can cost less, or much more. " +
			"An event that hits several risks may be counted more than once"
		if e.Missing() > 0 {
			s += "; risks not quantified are left out, so the total is partial"
		}
		return s + "." + e.conversion(true)
	}
	if !e.Quantified() {
		return "Méthode : un risque ne compte qu'une fois son montant de perte et sa fréquence annuelle saisis. Aucune valeur n'est supposée pour les autres."
	}
	s := "Méthode : perte annuelle = perte par occurrence × occurrences par an, additionnée sur les risques chiffrés. " +
		"C'est une moyenne annuelle estimée d'après les chiffres saisis par l'organisation, non un chiffre comptable : une année donnée peut coûter moins, ou beaucoup plus. " +
		"Un événement qui touche plusieurs risques peut être compté plusieurs fois"
	if e.Missing() > 0 {
		s += " ; les risques non chiffrés sont exclus, le total est donc partiel"
	}
	return s + "." + e.conversion(false)
}

// conversion cites the rate, its date and its source. Amounts are stored in
// CFA francs, so an organisation that uses them has nothing to convert.
func (e Exposure) conversion(english bool) string {
	if e.Currency == CurrencyXAF || e.Currency == CurrencyXOF || e.Currency == "" {
		return ""
	}
	rate := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.6f", e.FXRateXAF), "0"), ".")
	if english {
		return fmt.Sprintf(" Conversion: 1 %s = %s FCFA on %s (source: %s).",
			e.Currency, rate, e.FXAsOf.Format("2006-01-02"), SourceLabel(e.FXSource, true))
	}
	return fmt.Sprintf(" Conversion : 1 %s = %s FCFA au %s (source : %s).",
		e.Currency, strings.Replace(rate, ".", ",", 1), e.FXAsOf.Format("02/01/2006"), SourceLabel(e.FXSource, false))
}

// SourceLabel names a rate source for a reader; an unknown one is shown as is.
func SourceLabel(source string, english bool) string {
	switch {
	case source == SourceStatic && english:
		return "built-in reference table"
	case source == SourceStatic:
		return "table de référence intégrée"
	case source == SourceOperator && english:
		return "rate set by the administrator"
	case source == SourceOperator:
		return "taux fixé par l'administrateur"
	default:
		return source
	}
}

// plural adds the s: from two in French, for anything but one in English.
func plural(n int, word string, english bool) string {
	if n > 1 || (english && n == 0) {
		return word + "s"
	}
	return word
}
