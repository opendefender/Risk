// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package crq

import (
	"math"
	"os"
	"regexp"
	"slices"
	"testing"
)

func TestConvert_Currencies(t *testing.T) {
	rt := DefaultRateTable()
	const xaf = 655_957_000.0 // exactly 1,000,000 EUR at the fixed peg
	cases := []struct {
		cur  Currency
		want float64
	}{
		{CurrencyXAF, xaf},
		{CurrencyXOF, xaf}, // same CFA parity
		{CurrencyEUR, 1_000_000.0},
		{CurrencyUSD, round2(xaf / DefaultXAFPerUSD)},
		{CurrencyNGN, round2(xaf / 0.40)},
		{CurrencyZAR, round2(xaf / 33.0)},
	}
	for _, c := range cases {
		got := rt.Convert(xaf, c.cur)
		if math.Abs(got-c.want) > 0.01 {
			t.Fatalf("%s: got %.2f want %.2f", c.cur, got, c.want)
		}
	}
}

func TestConvert_XAFIdentity(t *testing.T) {
	rt := DefaultRateTable()
	if got := rt.Convert(42_000, CurrencyXAF); got != 42_000 {
		t.Fatalf("XAF identity broken: %.2f", got)
	}
	if got := rt.Convert(42_000, ""); got != 42_000 {
		t.Fatalf("empty currency should be XAF identity: %.2f", got)
	}
}

func TestConvert_UnknownCurrencyDefaultsToXAF(t *testing.T) {
	rt := DefaultRateTable()
	// A currency missing from the table falls back to rate 1.0 (XAF).
	if got := rt.Convert(1000, Currency("JPY")); got != 1000 {
		t.Fatalf("unknown currency should default to identity: %.2f", got)
	}
}

func TestIsSupportedAndNormalize(t *testing.T) {
	if !IsSupportedCurrency("eur") || !IsSupportedCurrency(" ZAR ") {
		t.Fatalf("case/space-insensitive support check failed")
	}
	if IsSupportedCurrency("JPY") {
		t.Fatalf("JPY should not be supported")
	}
	if NormalizeCurrency("ghs") != CurrencyGHS {
		t.Fatalf("normalize lower-case failed")
	}
	if NormalizeCurrency("") != CurrencyXAF || NormalizeCurrency("nope") != CurrencyXAF {
		t.Fatalf("normalize fallback to XAF failed")
	}
}

func TestRateFor(t *testing.T) {
	rt := DefaultRateTable()
	if rt.RateFor(CurrencyEUR) != 655.957 {
		t.Fatalf("EUR rate display: got %.2f want 655.957", rt.RateFor(CurrencyEUR))
	}
	if rt.RateFor(CurrencyXAF) != 1.0 {
		t.Fatalf("XAF self-rate should be 1")
	}
}

func TestAmount_AllThreeCurrencies(t *testing.T) {
	p := NewPresenter(CurrencyUSD, DefaultRateTable(), DefaultXAFPerUSD)
	a := p.Amount(1_200_000)
	if a.XAF != 1_200_000 {
		t.Fatalf("XAF preserved: %.2f", a.XAF)
	}
	if a.USD != 2000 { // 1.2M / 600
		t.Fatalf("USD: got %.2f want 2000", a.USD)
	}
	if a.Value != 2000 || a.Currency != CurrencyUSD {
		t.Fatalf("display currency: got %.2f %s", a.Value, a.Currency)
	}
}

// Onboarding and the currency picker offer the frontend's list. A currency that
// is offered and not supported here reads as FCFA with no error (#1821).
func TestSupportedCurrencies_MatchTheFrontend(t *testing.T) {
	read := func(path string) string {
		t.Helper()
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(src)
	}
	codes := func(src string, pattern *regexp.Regexp) (out []string) {
		for _, m := range pattern.FindAllStringSubmatch(src, -1) {
			out = append(out, m[1])
		}
		return out
	}

	service := read("../../../frontend/src/features/financial/financialService.ts")
	list := regexp.MustCompile(`(?s)SUPPORTED_CURRENCIES = \[(.*?)\]`).FindStringSubmatch(service)
	if list == nil {
		t.Fatal("SUPPORTED_CURRENCIES not found in financialService.ts")
	}
	offered := codes(list[1], regexp.MustCompile(`'([A-Z]{3})'`))
	var supported []string
	for _, c := range SupportedCurrencies {
		supported = append(supported, string(c))
	}
	if !slices.Equal(offered, supported) {
		t.Fatalf("frontend offers %v, the calculation supports %v", offered, supported)
	}

	countries := codes(read("../../../frontend/src/features/onboarding/countries.ts"), regexp.MustCompile(`currency: '([A-Z]{3})'`))
	if len(countries) == 0 {
		t.Fatal("no currency found in countries.ts")
	}
	for _, c := range countries {
		if !IsSupportedCurrency(c) {
			t.Errorf("onboarding pre-fills %s, which the calculation does not support", c)
		}
	}
}

// A currency missing from the table would convert at 1, silently.
func TestSupportedCurrencies_AllHaveARate(t *testing.T) {
	rt := DefaultRateTable()
	for _, c := range SupportedCurrencies {
		if rt.XAFPer[c] <= 0 {
			t.Errorf("%s has no rate", c)
		}
	}
}

// The rates of #1821 come from InforEuro, August 2026: units per euro, crossed
// with the fixed CFA parity.
func TestDefaultRates_InforEuro(t *testing.T) {
	rt := DefaultRateTable()
	for c, perEuro := range map[Currency]float64{CurrencyCAD: 1.6119, CurrencyTND: 3.3885, CurrencyDZD: 152.518} {
		if want := 655.957 / perEuro; math.Abs(rt.RateFor(c)-want) > 0.0005 {
			t.Errorf("%s: got %v, want %.3f", c, rt.RateFor(c), want)
		}
		if asOf, source := rt.Origin(c); asOf.Format("2006-01-02") != "2026-08-01" || source != SourceStatic {
			t.Errorf("%s cited as %s, %s", c, asOf, source)
		}
	}
}

// An amount typed in a currency is stored in XAF to the cent and read back the same.
func TestConvert_RoundTrip(t *testing.T) {
	rt := DefaultRateTable()
	for _, c := range SupportedCurrencies {
		for _, typed := range []float64{1, 999, 12_345, 30_000, 7_654_321} {
			if got := rt.Convert(round2(typed*rt.RateFor(c)), c); math.Round(got) != typed {
				t.Errorf("%s: typed %v, read back %v", c, typed, got)
			}
		}
	}
}
