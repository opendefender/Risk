// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

// financial.go extends the CRQ engine (crq.go) from a bare ALE = SLE × ARO into
// the full quantitative model expected by spec §9 "Quantification financière":
// downtime cost, a composed SLE (downtime + fines + data loss + other direct
// cost), worst-case / average loss modelling (triangular / PERT), remediation
// cost and ROSI (Return on Security Investment). Every function here is pure and
// deterministic so the whole model is unit-testable and explainable to a CFO —
// no actuarial black box.
package crq

import "time"

// Loss-band spread factors used when a risk only carries a most-likely SLE (no
// explicit min/max). They give a defensible worst/best envelope around the point
// estimate: best = SLE × 0.5, worst = SLE × 2.0. Documented and deliberately
// conservative — a real deployment tunes these per sector.
const (
	DefaultBestFactor  = 0.5
	DefaultWorstFactor = 2.0
)

// FinancialInputs are the raw, per-risk monetary drivers. Every field is a
// pointer so "not provided" is distinct from "zero"; the engine composes what it
// can and leaves the risk unquantified otherwise. Amounts are XAF (FCFA).
type FinancialInputs struct {
	// Single Loss Expectancy, when known explicitly (overrides the composed SLE).
	SLEXAF *float64
	// Annualized Rate of Occurrence (events/year, e.g. 0.5 = once every 2 years).
	ARO *float64

	// SLE components (spec: "coût des interruptions, amendes, perte de données").
	DowntimeHours         *float64 // business hours lost per incident
	HourlyDowntimeCostXAF *float64 // cost of one hour of downtime (XAF/h)
	DataLossCostXAF       *float64 // data recovery / breach-notification cost
	FinesXAF              *float64 // regulatory fines / penalties
	OtherDirectCostXAF    *float64 // any other direct per-incident cost

	// Optional explicit loss band (worst / best single-event loss). When absent,
	// the band is derived from SLE via the spread factors above.
	SLEBestXAF  *float64
	SLEWorstXAF *float64

	// Treatment / investment.
	RemediationCostXAF      *float64 // budget to fix the vuln / deploy the control
	MitigationEffectiveness *float64 // [0,1] share of ALE the control removes
}

// MethodologyInput is one intrant surfaced in the explainability panel: what
// value went into the model, in what unit, and where it came from.
type MethodologyInput struct {
	Key    string  `json:"key"`
	Label  string  `json:"label"`
	Value  float64 `json:"value"`
	Unit   string  `json:"unit"`
	Source string  `json:"source"` // "risk-input" | "derived"
}

// Methodology is the audit trail for a quantified figure (spec §4): the model,
// its exact intrants, assumptions, run parameters and the exchange rate used,
// with its date and its source.
// ComputedAt is stamped by the caller (handler/use case), not the pure engine.
type Methodology struct {
	FormulaVersion string             `json:"formula_version"`
	Model          string             `json:"model"`
	Iterations     int                `json:"iterations"`
	Seed           int64              `json:"seed"`
	ComputedAt     time.Time          `json:"computed_at"`
	DocURL         string             `json:"doc_url"`
	Currency       Currency           `json:"currency"`
	FXAsOf         time.Time          `json:"fx_as_of"`
	FXRateXAF      float64            `json:"fx_rate_xaf"` // XAF per 1 unit of Currency
	FXSource       string             `json:"fx_source"`   // where the rate comes from
	Inputs         []MethodologyInput `json:"inputs"`
	Assumptions    []string           `json:"assumptions"`
}

// FinancialAssessment is the full monetary view of a single risk — the object a
// CISO/CFO dashboard renders. Every monetary field carries both currencies.
type FinancialAssessment struct {
	// Quantified is false until the risk has a loss amount AND an annual
	// frequency. Below that the annual figures are absent, not zero: the ALE,
	// the band and the ROSI carry no information and must not be displayed.
	// SLEBasis and ALEBasis say which input is missing.
	Quantified bool `json:"quantified"`
	// FX is the rate the amounts are converted at, served whether or not the
	// risk is quantified: the entry form needs it before any amount exists.
	FX *FXReference `json:"fx,omitempty"`

	// --- FAIR-lite loss distribution (spec §2: P10/P50/P90, never one number) ---
	Distribution *DistributionAmounts `json:"distribution,omitempty"`
	// --- Explainability (spec §4) ---
	Methodology *Methodology `json:"methodology,omitempty"`
	// --- The closed-form figures in the tenant's display currency ---
	Display *AssessmentAmounts `json:"display,omitempty"`

	// --- Single-event loss magnitude ---
	SLE          Money `json:"sle"`           // effective single loss expectancy
	SLEAverage   Money `json:"sle_average"`   // PERT-expected single loss
	SLEWorst     Money `json:"sle_worst"`     // worst-case single loss
	DowntimeCost Money `json:"downtime_cost"` // downtime hours × hourly cost
	SLEBasis     Basis `json:"sle_basis"`     // explicit | composed | none

	// --- Frequency ---
	ARO float64 `json:"aro"`

	// --- Annualized loss ---
	ALE        Money `json:"ale"`         // SLE × ARO
	ALEAverage Money `json:"ale_average"` // average single loss × ARO
	ALEWorst   Money `json:"ale_worst"`   // worst single loss × ARO
	ALEBasis   Basis `json:"ale_basis"`   // explicit | none

	// --- Treatment / investment (ROSI) ---
	RemediationCost Money   `json:"remediation_cost"`
	Effectiveness   float64 `json:"mitigation_effectiveness"` // [0,1]
	ALEAfter        Money   `json:"ale_after"`                // residual ALE post-control
	RiskReduction   Money   `json:"risk_reduction"`           // ALE − ALEAfter (benefit)
	ROSI            float64 `json:"rosi"`                     // ratio, e.g. 2.5 = +250%
	ROSIComputable  bool    `json:"rosi_computable"`          // false when remediation cost ≤ 0
}

const (
	// BasisComposed marks an SLE built from its components rather than supplied
	// as a single figure.
	BasisComposed Basis = "composed"
)

// DowntimeCostXAF returns the interruption cost for one incident: hours × hourly
// rate. Missing either driver yields 0.
func DowntimeCostXAF(hours, hourlyCostXAF *float64) float64 {
	if hours == nil || hourlyCostXAF == nil || *hours <= 0 || *hourlyCostXAF <= 0 {
		return 0
	}
	return round2(*hours * *hourlyCostXAF)
}

// ROSI computes the Return on Security Investment:
//
//	ROSI = (ALE_before − ALE_after − remediationCost) / remediationCost
//
// which is equivalently (riskReduction − remediationCost) / remediationCost.
// A ROSI of 1.0 means the control returns 100% on its cost over a year. The bool
// is false when remediationCost ≤ 0 (ratio undefined — no investment to divide by).
func ROSI(aleBefore, aleAfter, remediationCost float64) (float64, bool) {
	if remediationCost <= 0 {
		return 0, false
	}
	return round2((aleBefore - aleAfter - remediationCost) / remediationCost), true
}

// Assess runs the full financial model for one risk in XAF only (no tenant
// currency). Kept for callers that don't present a currency; delegates to AssessP
// with a plain XAF presenter.
func (q *Quantifier) Assess(in FinancialInputs) FinancialAssessment {
	return q.AssessP(in, NewPresenter(CurrencyXAF, DefaultRateTable(), q.XAFPerUSD))
}

// SimulationInputFor derives the FAIR-lite Monte Carlo parameters (LEF + PERT
// loss-magnitude band) from a risk's stored drivers. LEF is the ARO, 0 when it is
// not entered: an unknown frequency adds nothing to a simulation. The PERT band is the composed/explicit SLE as the mode with the loss-band
// best/worst as the bounds.
func (q *Quantifier) SimulationInputFor(in FinancialInputs) SimulationInput {
	downtime := DowntimeCostXAF(in.DowntimeHours, in.HourlyDowntimeCostXAF)
	sleXAF, _ := q.effectiveSLE(in, downtime)
	best, worst := q.lossBand(in, sleXAF)
	lef := 0.0
	if in.ARO != nil && *in.ARO > 0 {
		lef = *in.ARO
	}
	return SimulationInput{
		LEF:        lef,
		LM:         PERT{Min: best, Mode: sleXAF, Max: worst},
		Iterations: DefaultIterations,
		Seed:       DefaultSeed,
	}
}

// AssessDeterministic runs the closed-form part of the model (SLE, downtime,
// ALE, worst/average, ROSI) WITHOUT the Monte Carlo distribution or methodology.
// It is the cheap path the portfolio summary uses per risk, since the summary
// runs a single shared portfolio simulation instead of one per risk.
func (q *Quantifier) AssessDeterministic(in FinancialInputs) FinancialAssessment {
	return q.assessCore(in)
}

// AssessmentAmounts is the closed-form part of an assessment presented in the
// tenant's display currency, so a plan without the simulation still reads its
// exposure in euros (or whatever it chose), not only in XAF/USD (#613).
type AssessmentAmounts struct {
	SLE             Amount `json:"sle"`
	ALE             Amount `json:"ale"`
	ALEWorst        Amount `json:"ale_worst"`
	ALEAfter        Amount `json:"ale_after"`
	RiskReduction   Amount `json:"risk_reduction"`
	RemediationCost Amount `json:"remediation_cost"`
}

func presentAssessment(fa FinancialAssessment, p Presenter) *AssessmentAmounts {
	return &AssessmentAmounts{
		SLE:             p.Amount(fa.SLE.XAF),
		ALE:             p.Amount(fa.ALE.XAF),
		ALEWorst:        p.Amount(fa.ALEWorst.XAF),
		ALEAfter:        p.Amount(fa.ALEAfter.XAF),
		RiskReduction:   p.Amount(fa.RiskReduction.XAF),
		RemediationCost: p.Amount(fa.RemediationCost.XAF),
	}
}

// AssessDeterministicP is AssessDeterministic with the figures also presented in
// the tenant's display currency via p. It is what a plan below the Monte-Carlo
// depth receives for one risk: real numbers, no simulation.
func (q *Quantifier) AssessDeterministicP(in FinancialInputs, p Presenter) FinancialAssessment {
	fa := q.assessCore(in)
	fa.FX = p.FX()
	fa.Display = presentAssessment(fa, p)
	return fa
}

// AssessP runs the full financial model for one risk and presents every figure in
// the tenant's display currency via p, including the FAIR-lite loss distribution
// and the explainability methodology. It never errors: a risk that is not
// quantified comes back with Quantified false, no distribution and no
// methodology, since there is no figure to spread or to explain.
func (q *Quantifier) AssessP(in FinancialInputs, p Presenter) FinancialAssessment {
	fa := q.AssessDeterministicP(in, p)
	if !fa.Quantified {
		return fa
	}
	sim := q.SimulationInputFor(in)
	dist := p.Present(Simulate(sim))
	fa.Distribution = &dist
	fa.Methodology = q.methodology(in, sim, p, fa.SLEBasis)
	return fa
}

// assessCore computes the deterministic XAF figures shared by both paths.
func (q *Quantifier) assessCore(in FinancialInputs) FinancialAssessment {
	downtime := DowntimeCostXAF(in.DowntimeHours, in.HourlyDowntimeCostXAF)

	// 1. Effective single-loss expectancy (XAF) + how we got it.
	sleXAF, sleBasis := q.effectiveSLE(in, downtime)

	// 2. Loss band around the point estimate → average (PERT) and worst case.
	best, worst := q.lossBand(in, sleXAF)
	// PERT expected value: (best + 4×mostLikely + worst) / 6.
	avg := round2((best + 4*sleXAF + worst) / 6)

	// 3. Frequency.
	aro := 0.0
	if in.ARO != nil && *in.ARO > 0 {
		aro = *in.ARO
	}

	// 4. Annualized loss: the one per-risk ALE definition (AnnualLoss), so the
	//    register and the financial screens value a risk the same way (#1867).
	aleXAF, aleBasis := q.annualLoss(in, sleXAF)
	// Annualized worst/average loss preserve the single-event loss-band ratio
	// applied to ALE: worst×ARO / avg×ARO.
	aleWorst := aleXAF
	aleAvg := aleXAF
	if sleXAF > 0 {
		aleWorst = round2(aleXAF * worst / sleXAF)
		aleAvg = round2(aleXAF * avg / sleXAF)
	}

	// 5. Treatment / investment → residual ALE, benefit, ROSI.
	eff := clamp01(in.MitigationEffectiveness)
	aleAfter := round2(aleXAF * (1 - eff))
	reduction := round2(aleXAF - aleAfter)
	remediation := 0.0
	if in.RemediationCostXAF != nil && *in.RemediationCostXAF > 0 {
		remediation = *in.RemediationCostXAF
	}
	rosi, rosiOK := ROSI(aleXAF, aleAfter, remediation)

	return FinancialAssessment{
		Quantified: aleBasis != BasisNone,

		SLE:          q.Money(sleXAF),
		SLEAverage:   q.Money(avg),
		SLEWorst:     q.Money(worst),
		DowntimeCost: q.Money(downtime),
		SLEBasis:     sleBasis,

		ARO: aro,

		ALE:        q.Money(aleXAF),
		ALEAverage: q.Money(aleAvg),
		ALEWorst:   q.Money(aleWorst),
		ALEBasis:   aleBasis,

		RemediationCost: q.Money(remediation),
		Effectiveness:   eff,
		ALEAfter:        q.Money(aleAfter),
		RiskReduction:   q.Money(reduction),
		ROSI:            rosi,
		ROSIComputable:  rosiOK,
	}
}

// AnnualLoss is a risk's annual loss expectancy (XAF) from its full monetary
// drivers: the explicit SLE × ARO; else the SLE composed from the loss
// components (downtime + fines + data loss + other) × ARO; else nothing
// (BasisNone). It is the ALE every assessment carries, exposed on its own so
// GET /risks/summary and the register rows, which do not need the rest of the
// model, give the figure GET /analytics/financial gives (#1867).
func (q *Quantifier) AnnualLoss(in FinancialInputs) (float64, Basis) {
	sleXAF, _ := q.effectiveSLE(in, DowntimeCostXAF(in.DowntimeHours, in.HourlyDowntimeCostXAF))
	return q.annualLoss(in, sleXAF)
}

// annualLoss annualizes an already-resolved effective SLE. Without a loss
// amount or without a frequency there is no annual loss to state.
func (q *Quantifier) annualLoss(in FinancialInputs, sleXAF float64) (float64, Basis) {
	return q.ALEXAF(&sleXAF, in.ARO)
}

// effectiveSLE resolves the single-loss expectancy: an explicit figure wins;
// otherwise the components (downtime + fines + data loss + other) are summed.
// With no amount entered there is none (BasisNone).
func (q *Quantifier) effectiveSLE(in FinancialInputs, downtime float64) (float64, Basis) {
	if in.SLEXAF != nil && *in.SLEXAF > 0 {
		return round2(*in.SLEXAF), BasisExplicit
	}
	composed := downtime + val(in.DataLossCostXAF) + val(in.FinesXAF) + val(in.OtherDirectCostXAF)
	if composed > 0 {
		return round2(composed), BasisComposed
	}
	return 0, BasisNone
}

// lossBand returns (best, worst) single-event loss. Explicit bounds win; missing
// ones are derived from the point estimate via the spread factors.
func (q *Quantifier) lossBand(in FinancialInputs, sleXAF float64) (best, worst float64) {
	best = round2(sleXAF * DefaultBestFactor)
	worst = round2(sleXAF * DefaultWorstFactor)
	if in.SLEBestXAF != nil && *in.SLEBestXAF > 0 {
		best = round2(*in.SLEBestXAF)
	}
	if in.SLEWorstXAF != nil && *in.SLEWorstXAF > 0 {
		worst = round2(*in.SLEWorstXAF)
	}
	// Keep the band coherent: worst must not sit below the point estimate, best
	// not above it.
	if worst < sleXAF {
		worst = sleXAF
	}
	if best > sleXAF {
		best = sleXAF
	}
	return best, worst
}

// methodology assembles the explainability payload for one risk: the model, the
// exact intrants that fed it (with their provenance), the assumptions, the run
// parameters and the reference FX rate. ComputedAt is left zero here (pure
// engine) and stamped by the caller.
func (q *Quantifier) methodology(in FinancialInputs, sim SimulationInput, p Presenter, sleBasis Basis) *Methodology {
	inputs := []MethodologyInput{
		{Key: "lef", Label: "Loss Event Frequency", Value: round2(sim.LEF), Unit: "events/year", Source: "risk-input"},
		{Key: "lm_min", Label: "Loss Magnitude (min)", Value: round2(sim.LM.Min), Unit: "XAF", Source: "derived"},
		{Key: "lm_mode", Label: "Loss Magnitude (most likely)", Value: round2(sim.LM.Mode), Unit: "XAF", Source: sleSource(sleBasis)},
		{Key: "lm_max", Label: "Loss Magnitude (max)", Value: round2(sim.LM.Max), Unit: "XAF", Source: "derived"},
	}
	// Surface the specific loss drivers that were actually provided.
	if v := val(in.DowntimeHours); v > 0 {
		inputs = append(inputs, MethodologyInput{Key: "downtime_hours", Label: "Downtime", Value: v, Unit: "hours", Source: "risk-input"})
	}
	if v := val(in.HourlyDowntimeCostXAF); v > 0 {
		inputs = append(inputs, MethodologyInput{Key: "hourly_downtime_cost", Label: "Downtime cost", Value: v, Unit: "XAF/hour", Source: "risk-input"})
	}
	if v := val(in.FinesXAF); v > 0 {
		inputs = append(inputs, MethodologyInput{Key: "fines", Label: "Regulatory fines", Value: v, Unit: "XAF", Source: "risk-input"})
	}
	if v := val(in.DataLossCostXAF); v > 0 {
		inputs = append(inputs, MethodologyInput{Key: "data_loss", Label: "Data-loss cost", Value: v, Unit: "XAF", Source: "risk-input"})
	}

	assumptions := []string{
		"ALE = LEF × LM ; LM follows a 3-point PERT distribution (min / most-likely / max).",
		"Loss magnitude sampled by Monte Carlo; percentiles are P10 / P50 (median) / P90.",
	}
	if in.SLEBestXAF == nil || in.SLEWorstXAF == nil {
		assumptions = append(assumptions, "Loss band derived from the point estimate (best = ×0.5, worst = ×2.0).")
	}

	asOf, source := p.Rates.Origin(p.Currency)
	return &Methodology{
		FormulaVersion: FormulaVersion,
		Model:          "FAIR-lite: ALE = LEF × LM (PERT), Monte Carlo",
		Iterations:     sim.Iterations,
		Seed:           sim.Seed,
		DocURL:         DocURL,
		Currency:       p.Currency,
		FXAsOf:         asOf,
		FXRateXAF:      p.Rates.RateFor(p.Currency),
		FXSource:       source,
		Inputs:         inputs,
		Assumptions:    assumptions,
	}
}

// sleSource labels where the loss-magnitude mode came from: typed in, or summed
// from the components typed in.
func sleSource(b Basis) string {
	if b == BasisComposed {
		return "derived"
	}
	return "risk-input"
}

// val safely dereferences an optional positive amount (nil / negative → 0).
func val(p *float64) float64 {
	if p == nil || *p <= 0 {
		return 0
	}
	return *p
}

// clamp01 coerces an optional effectiveness into [0,1] (nil → 0).
func clamp01(p *float64) float64 {
	if p == nil {
		return 0
	}
	v := *p
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
