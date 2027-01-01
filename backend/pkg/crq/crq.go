// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

// Package crq is OpenRisk's Cyber Risk Quantification engine. It turns a risk's
// qualitative posture (or explicit loss inputs) into a monetary figure in both
// XAF (FCFA — the target market's currency) and USD.
//
// Model (classic quantitative risk analysis, à la FAIR/NIST):
//
//	ALE = SLE × ARO
//
// where SLE is the Single Loss Expectancy (the cost of one occurrence, in XAF)
// and ARO is the Annualized Rate of Occurrence (expected events per year, e.g.
// 0.5 = once every two years). Both come from the organisation. A risk missing
// either one has NO annual loss: the engine never fills the gap with a value of
// its own (ADR 0019). This is deliberately simple and explainable — not an
// actuarial certainty.
package crq

import "math"

// DefaultXAFPerUSD is the XAF for 1 USD of the built-in table: 655.957 / 1.0597,
// InforEuro January 2027 (see referenceRatesAsOf). The XAF_USD_RATE env var
// replaces it in the composition root.
const DefaultXAFPerUSD = 619.003

// Basis records how a figure was derived, so the UI can be honest about it.
type Basis string

const (
	BasisExplicit Basis = "explicit" // from the risk's own loss figures × ARO
	// BasisNone means the organisation has not entered what the figure needs: a
	// loss amount for an SLE, a loss amount and a frequency for an ALE. The
	// amount beside it is not a figure and must not be displayed.
	BasisNone Basis = "none"
)

// Money is an amount expressed in both currencies.
type Money struct {
	XAF float64 `json:"xaf"`
	USD float64 `json:"usd"`
}

// Quantification is the full monetary view of a single risk.
type Quantification struct {
	SLEXAF *float64 `json:"sle_xaf,omitempty"` // single loss expectancy (XAF), if provided
	ARO    *float64 `json:"aro,omitempty"`     // annualized rate of occurrence, if provided
	ALE    Money    `json:"ale"`               // annual loss expectancy, XAF + USD
	Basis  Basis    `json:"basis"`             // explicit | none
}

// Quantifier computes ALE and currency conversion with a fixed rate.
type Quantifier struct {
	XAFPerUSD float64
}

// NewQuantifier builds a Quantifier; a rate that is not positive falls back to
// DefaultXAFPerUSD.
func NewQuantifier(xafPerUSD float64) *Quantifier {
	if xafPerUSD <= 0 {
		xafPerUSD = DefaultXAFPerUSD
	}
	return &Quantifier{XAFPerUSD: xafPerUSD}
}

// ALEXAF computes the annual loss expectancy in XAF: SLE × ARO when both are
// present, otherwise nothing (BasisNone).
func (q *Quantifier) ALEXAF(sleXAF, aro *float64) (float64, Basis) {
	if sleXAF != nil && aro != nil && *sleXAF > 0 && *aro > 0 {
		return round2(*sleXAF * *aro), BasisExplicit
	}
	return 0, BasisNone
}

// ToUSD converts an XAF amount to USD at the configured rate.
func (q *Quantifier) ToUSD(xaf float64) float64 {
	return round2(xaf / q.XAFPerUSD)
}

// Money wraps an XAF amount with its USD conversion.
func (q *Quantifier) Money(xaf float64) Money {
	return Money{XAF: round2(xaf), USD: q.ToUSD(xaf)}
}

// Quantify returns the full monetary view for a risk.
func (q *Quantifier) Quantify(sleXAF, aro *float64) Quantification {
	aleXAF, basis := q.ALEXAF(sleXAF, aro)
	return Quantification{
		SLEXAF: sleXAF,
		ARO:    aro,
		ALE:    q.Money(aleXAF),
		Basis:  basis,
	}
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
