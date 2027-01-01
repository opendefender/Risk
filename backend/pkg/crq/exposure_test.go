// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package crq

import (
	"strings"
	"testing"
	"time"
)

func TestExposure_NotQuantifiedPrintsNoAmount(t *testing.T) {
	e := Exposure{TotalRisks: 12, Currency: CurrencyEUR, FXRateXAF: 655.957}
	if e.Label(false) != "Non quantifiée" || e.Label(true) != "Not quantified" {
		t.Fatalf("labels = %q / %q", e.Label(false), e.Label(true))
	}
	if got := e.Coverage(false); got != "12 risques à chiffrer" {
		t.Fatalf("coverage = %q", got)
	}
	for _, s := range []string{e.Label(false), e.Coverage(false), e.Method(false), e.Method(true)} {
		if strings.Contains(s, "EUR") || strings.Contains(s, "FCFA") {
			t.Errorf("a currency appears without an amount: %q", s)
		}
	}
}

func TestExposure_Quantified(t *testing.T) {
	amount := 12_195.92
	e := Exposure{QuantifiedRisks: 3, TotalRisks: 12, Amount: &amount, Currency: CurrencyEUR, FXRateXAF: 655.957,
		FXAsOf: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), FXSource: "static-reference"}
	if got := e.Label(false); got != "12 196 EUR" {
		t.Fatalf("label = %q", got)
	}
	if got := e.Coverage(false); got != "3 risques sur 12 chiffrés" {
		t.Fatalf("coverage = %q", got)
	}
	if got := e.Coverage(true); got != "3 of 12 risks quantified" {
		t.Fatalf("coverage = %q", got)
	}
	for _, want := range []string{"perte par occurrence × occurrences par an", "1 EUR = 655,957 FCFA au 01/08/2026", "table de référence intégrée", "non un chiffre comptable", "le total est donc partiel"} {
		if !strings.Contains(e.Method(false), want) {
			t.Errorf("method misses %q: %q", want, e.Method(false))
		}
	}

	// The rate is printed as used: cut to three decimals, a reader of a naira
	// report would not find the amount again.
	e.Currency, e.FXRateXAF = CurrencyNGN, 0.442526
	if m := e.Method(false); !strings.Contains(m, "1 NGN = 0,442526 FCFA") {
		t.Errorf("rate not printed in full: %q", m)
	}

	e.QuantifiedRisks, e.TotalRisks, e.Currency = 1, 1, CurrencyXAF
	if got := e.Coverage(false); got != "1 risque sur 1 chiffré" {
		t.Fatalf("coverage = %q", got)
	}
	if m := e.Method(false); strings.Contains(m, "Conversion") || strings.Contains(m, "partiel") {
		t.Errorf("CFA francs need no conversion and nothing is missing: %q", m)
	}
}

func TestCurrencyFormat(t *testing.T) {
	if got := CurrencyXAF.Format(1e20); got != "100 000 000 000 000 000 000 FCFA" {
		t.Errorf("beyond int64: %q", got)
	}
	for want, got := range map[string]string{
		"1 500 000 FCFA": CurrencyXAF.Format(1_500_000),
		"500 FCFA":       CurrencyXAF.Format(500),
		"0 FCFA":         CurrencyXAF.Format(0),
		"15 245 EUR":     CurrencyEUR.Format(15_244.9),
		"-1 000 USD":     CurrencyUSD.Format(-1000),
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
