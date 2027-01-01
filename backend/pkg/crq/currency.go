// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

// currency.go gives the CRQ engine a tenant-level display currency. Amounts are
// always STORED in XAF (FCFA — the target market's base) and converted for
// display at a dated reference rate. The rate table carries an AsOf date so the
// UI can show "1 EUR = 655.96 XAF (as of 2027-01-01)" next to every figure — a
// converted amount without its reference date is not defensible to a CFO.
package crq

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// Currency is an ISO-4217 code the platform can display. The base/store currency
// is always XAF; the others are display targets converted at the reference rate.
type Currency string

const (
	CurrencyXAF Currency = "XAF" // Central African CFA franc (base)
	CurrencyXOF Currency = "XOF" // West African CFA franc
	CurrencyEUR Currency = "EUR"
	CurrencyUSD Currency = "USD"
	CurrencyNGN Currency = "NGN" // Nigerian naira
	CurrencyMAD Currency = "MAD" // Moroccan dirham
	CurrencyTND Currency = "TND" // Tunisian dinar
	CurrencyDZD Currency = "DZD" // Algerian dinar
	CurrencyCAD Currency = "CAD" // Canadian dollar
	CurrencyGHS Currency = "GHS" // Ghanaian cedi
	CurrencyZAR Currency = "ZAR" // South African rand
)

// SupportedCurrencies is the closed set the tenant may pick (spec §3). Onboarding
// and the currency picker offer the same list, SUPPORTED_CURRENCIES in the
// frontend; a test compares the two.
var SupportedCurrencies = []Currency{
	CurrencyXAF, CurrencyXOF, CurrencyEUR, CurrencyUSD,
	CurrencyNGN, CurrencyMAD, CurrencyTND, CurrencyDZD, CurrencyCAD,
	CurrencyGHS, CurrencyZAR,
}

// IsSupportedCurrency reports whether code is one the platform can display.
// Comparison is case-insensitive and trims spaces.
func IsSupportedCurrency(code string) bool {
	c := Currency(strings.ToUpper(strings.TrimSpace(code)))
	for _, s := range SupportedCurrencies {
		if s == c {
			return true
		}
	}
	return false
}

// Label is what an amount in this currency is written with. The Central African
// CFA franc reads as FCFA; every other currency keeps its ISO code.
func (c Currency) Label() string {
	if c == CurrencyXAF || c == "" {
		return "FCFA"
	}
	return string(c)
}

// Format writes a whole amount grouped in thousands with a plain space and the
// currency after it: "1 500 000 FCFA", "15 245 EUR". A plain space (not U+00A0)
// keeps it safe for the core-font PDF renderer.
func (c Currency) Format(amount float64) string {
	digits := strconv.FormatFloat(math.Abs(math.Round(amount)), 'f', 0, 64) // int64 would overflow
	var b strings.Builder
	if math.Round(amount) < 0 {
		b.WriteByte('-')
	}
	for i := range len(digits) {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(' ')
		}
		b.WriteByte(digits[i])
	}
	return b.String() + " " + c.Label()
}

// NormalizeCurrency returns a supported currency for an arbitrary string,
// falling back to XAF (the base) when the code is empty or unknown.
func NormalizeCurrency(code string) Currency {
	c := Currency(strings.ToUpper(strings.TrimSpace(code)))
	if IsSupportedCurrency(string(c)) {
		return c
	}
	return CurrencyXAF
}

// RateTable maps each display currency to the number of XAF that equal ONE unit
// of that currency (so "XAFPer[EUR] = 655.957" means 1 EUR = 655.957 XAF). This
// direction keeps XAF as the base and matches DefaultXAFPerUSD. AsOf is the date
// the rates were captured — surfaced next to every converted amount.
type RateTable struct {
	Base   Currency             `json:"base"`    // always XAF
	AsOf   time.Time            `json:"as_of"`   // reference date of the rates
	Source string               `json:"source"`  // provider label ("static", "ecb", …)
	XAFPer map[Currency]float64 `json:"xaf_per"` // XAF per 1 unit of currency

	overridden map[Currency]time.Time // rates the operator set, and the date each is cited with
}

// Rate sources. A client words them; see SourceLabel for the documents.
const (
	SourceStatic   = "static-reference"
	SourceOperator = "operator-configured"
)

// Override replaces one rate by the operator's own. Its origin changes with it:
// citing the built-in table for a rate that is not in it would be false.
func (t *RateTable) Override(c Currency, xafPer float64, at time.Time) {
	t.XAFPer[c] = xafPer
	if t.overridden == nil {
		t.overridden = map[Currency]time.Time{}
	}
	t.overridden[c] = at
}

// Origin is the date and the source of the rate of one currency.
func (t *RateTable) Origin(c Currency) (asOf time.Time, source string) {
	if at, ok := t.overridden[c]; ok {
		return at, SourceOperator
	}
	return t.AsOf, t.Source
}

// referenceRatesAsOf dates the built-in table. XAF and XOF are pegged to the euro
// at the fixed parity 1 EUR = 655.957 CFA. Every other rate is that parity divided
// by the European Commission's InforEuro rate for the month, kept to six
// significant digits:
// https://ec.europa.eu/budg/inforeuro/api/public/monthly-rates?year=2027&month=1
// To move to another month, change the date, the rates, DefaultXAFPerUSD and the
// extract in testdata together: TestDefaultRates_InforEuro compares them.
var referenceRatesAsOf = time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)

// DefaultRateTable returns the built-in reference rates (XAF per 1 unit). It is a
// deterministic fallback used when no live FX rate is available.
func DefaultRateTable() *RateTable {
	return &RateTable{
		Base:   CurrencyXAF,
		AsOf:   referenceRatesAsOf,
		Source: SourceStatic,
		XAFPer: map[Currency]float64{
			CurrencyXAF: 1.0,
			CurrencyXOF: 1.0,     // XAF and XOF share the fixed CFA parity
			CurrencyEUR: 655.957, // fixed BCEAO/BEAC euro peg
			CurrencyUSD: DefaultXAFPerUSD,
			CurrencyNGN: 0.442526, // 655.957 / 1482.3
			CurrencyMAD: 59.9461,  // 655.957 / 10.94245
			CurrencyTND: 196.586,  // 655.957 / 3.33675
			CurrencyDZD: 4.38494,  // 655.957 / 149.5933
			CurrencyCAD: 428.646,  // 655.957 / 1.5303
			CurrencyGHS: 52.4258,  // 655.957 / 12.5121
			CurrencyZAR: 34.5043,  // 655.957 / 19.0109
		},
	}
}

// xafPer returns the XAF-per-unit rate for a currency, defaulting to 1.0 (XAF)
// when the currency is missing from the table.
func (t *RateTable) xafPer(c Currency) float64 {
	if t == nil {
		return 1.0
	}
	if v, ok := t.XAFPer[c]; ok && v > 0 {
		return v
	}
	return 1.0
}

// Convert turns an amount expressed in XAF into the target currency at the
// table's reference rate. XAF→XAF is the identity.
func (t *RateTable) Convert(xaf float64, target Currency) float64 {
	if target == CurrencyXAF || target == "" {
		return round2(xaf)
	}
	return round2(xaf / t.xafPer(target))
}

// RateFor returns the "1 <currency> = N XAF" rate, unrounded: clients convert
// with it, and a rate cut to 655.96 gives other euros than Convert does.
func (t *RateTable) RateFor(c Currency) float64 {
	return t.xafPer(c)
}
