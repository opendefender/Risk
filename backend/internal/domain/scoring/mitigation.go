// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package scoring

// AssumedEffectiveness is the reduction credited to a risk's plans when nobody
// declared what they should achieve (ADR 0020). Below 1 on purpose: a treatment
// reduces a risk, it does not erase it.
const AssumedEffectiveness = 0.9

// PlanCounts describes the plans of one risk. Total leaves cancelled plans out.
type PlanCounts struct {
	Finished int
	Total    int
}

// Credit separates what the plans have achieved from what they are expected to
// achieve. Both are shares of the exposure in [0,1].
type Credit struct {
	Achieved float64
	Planned  float64
	Plans    PlanCounts
	// UndeclaredRisks counts the risks that have plans and no declared
	// effectiveness, so rest on AssumedEffectiveness.
	UndeclaredRisks int
	// UnplannedRisks counts the risks that declare a reduction and have no plan
	// to achieve it.
	UnplannedRisks int
}

// CreditFor is the one rule for the mitigation credit of a risk (ADR 0020):
//
//	planned  = the declared effectiveness, or AssumedEffectiveness when the risk
//	           has plans and nobody declared one
//	achieved = planned x finished plans / total plans
//
// A declared effectiveness is an expectation. Without a finished plan it
// removes nothing.
func CreditFor(declared *float64, plans PlanCounts) Credit {
	if plans.Total < 0 {
		plans.Total = 0
	}
	plans.Finished = min(max(plans.Finished, 0), plans.Total)

	c := Credit{Plans: plans}
	switch {
	case declared != nil:
		c.Planned = clampShare(*declared)
		if c.Planned > 0 && plans.Total == 0 {
			c.UnplannedRisks = 1
		}
	case plans.Total > 0:
		c.Planned = AssumedEffectiveness
		c.UndeclaredRisks = 1
	}
	if plans.Total > 0 {
		c.Achieved = c.Planned * float64(plans.Finished) / float64(plans.Total)
	}
	return c
}

// MeanCredit is the credit of a register: the mean over all its risks, treated
// or not. One well-treated risk does not mitigate the organisation.
func MeanCredit(credits []Credit) Credit {
	var out Credit
	if len(credits) == 0 {
		return out
	}
	for _, c := range credits {
		out.Achieved += c.Achieved
		out.Planned += c.Planned
		out.Plans.Finished += c.Plans.Finished
		out.Plans.Total += c.Plans.Total
		out.UndeclaredRisks += c.UndeclaredRisks
		out.UnplannedRisks += c.UnplannedRisks
	}
	out.Achieved /= float64(len(credits))
	out.Planned /= float64(len(credits))
	return out
}

// Mitigation is the part of a Result that explains the credit: how many plans
// are finished, and where the score goes once every expected reduction is
// achieved, including those of risks that have no plan yet.
type Mitigation struct {
	FinishedPlans int `json:"finished_plans"`
	TotalPlans    int `json:"total_plans"`
	// PlannedEffectiveness is the expected reduction. It is never applied to the
	// displayed value.
	PlannedEffectiveness float64 `json:"planned_effectiveness"`
	PlannedResidual      float64 `json:"planned_residual"`
	PlannedResidualBand  Band    `json:"planned_residual_band"`
	UndeclaredRisks      int     `json:"undeclared_risks"`
	UnplannedRisks       int     `json:"unplanned_risks"`
	AssumedEffectiveness float64 `json:"assumed_effectiveness"`
}

// withCredit attaches the explanation of the credit to a result. A nil credit
// (plans that could not be read) leaves it out: unknown is not "no plan".
func withCredit(r Result, c *Credit) Result {
	if c == nil {
		return r
	}
	planned := clampShare(c.Planned)
	residual := Round1(Clamp(r.Inherent * (1 - planned)))
	r.Mitigation = &Mitigation{
		FinishedPlans:        c.Plans.Finished,
		TotalPlans:           c.Plans.Total,
		PlannedEffectiveness: Round1(planned*100) / 100,
		PlannedResidual:      residual,
		PlannedResidualBand:  BandFor(residual),
		UndeclaredRisks:      c.UndeclaredRisks,
		UnplannedRisks:       c.UnplannedRisks,
		AssumedEffectiveness: AssumedEffectiveness,
	}
	return r
}

func clampShare(v float64) float64 {
	// The negated comparison also sends NaN to 0.
	if !(v > 0) {
		return 0
	}
	return min(v, 1)
}
