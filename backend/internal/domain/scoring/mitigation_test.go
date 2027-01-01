// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package scoring

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreditFor(t *testing.T) {
	v := func(f float64) *float64 { return &f }
	for name, tc := range map[string]struct {
		declared          *float64
		plans             PlanCounts
		achieved, planned float64
		undeclared        int
	}{
		"declared, no plan":            {v(0.6), PlanCounts{}, 0, 0.6, 0},
		"declared, none finished":      {v(0.6), PlanCounts{0, 3}, 0, 0.6, 0},
		"declared, half finished":      {v(0.6), PlanCounts{1, 2}, 0.3, 0.6, 0},
		"declared, all finished":       {v(0.6), PlanCounts{2, 2}, 0.6, 0.6, 0},
		"declared as zero":             {v(0), PlanCounts{1, 1}, 0, 0, 0},
		"undeclared, no plan":          {nil, PlanCounts{}, 0, 0, 0},
		"undeclared, all finished":     {nil, PlanCounts{1, 1}, 0.9, 0.9, 1},
		"out of range declaration":     {v(7), PlanCounts{1, 1}, 1, 1, 0},
		"not a number":                 {v(math.NaN()), PlanCounts{1, 1}, 0, 0, 0},
		"more finished than there are": {v(0.5), PlanCounts{9, 2}, 0.5, 0.5, 0},
	} {
		t.Run(name, func(t *testing.T) {
			c := CreditFor(tc.declared, tc.plans)
			assert.InDelta(t, tc.achieved, c.Achieved, 1e-9)
			assert.InDelta(t, tc.planned, c.Planned, 1e-9)
			assert.Equal(t, tc.undeclared, c.UndeclaredRisks)
		})
	}
}

func TestMeanCredit(t *testing.T) {
	v := 0.8
	m := MeanCredit([]Credit{
		CreditFor(&v, PlanCounts{1, 2}), CreditFor(nil, PlanCounts{1, 1}), CreditFor(nil, PlanCounts{}), CreditFor(&v, PlanCounts{}),
	})
	assert.InDelta(t, (0.4+0.9)/4, m.Achieved, 1e-9)
	assert.InDelta(t, (0.8+0.9+0.8)/4, m.Planned, 1e-9)
	assert.Equal(t, PlanCounts{2, 3}, m.Plans)
	assert.Equal(t, 1, m.UndeclaredRisks)
	assert.Equal(t, 1, m.UnplannedRisks, "declares a reduction, has no plan")
	assert.Equal(t, Credit{}, MeanCredit(nil))
}

func TestComputeTenant_ExpectedReductionIsNotApplied(t *testing.T) {
	r := ComputeTenant(TenantInput{
		CriticalRisks: 2, TotalRisks: 4, HasRiskData: true,
		Credit: &Credit{Planned: 0.25, Plans: PlanCounts{0, 2}},
	}, time.Now())
	assert.Equal(t, r.Inherent, r.Residual)
	assert.Equal(t, r.Residual, r.Value)
	require.NotNil(t, r.Mitigation)
	assert.InDelta(t, r.Inherent*0.75, r.Mitigation.PlannedResidual, 0.06)
	assert.Equal(t, BandFor(r.Mitigation.PlannedResidual), r.Mitigation.PlannedResidualBand)
}

func TestComputeTenant_FloorBoundsTheExpectedScore(t *testing.T) {
	r := ComputeTenant(TenantInput{
		CriticalRisks: 4, TotalRisks: 4, HasRiskData: true,
		OpenCriticalIncidents: 1, HasIncidentData: true,
		Credit: &Credit{Planned: 0.9, Plans: PlanCounts{0, 1}},
	}, time.Now())
	// The displayed value is above the floor, the expected one would not be.
	require.Greater(t, r.Value, CriticalIncidentFloor)
	assert.Equal(t, CriticalIncidentFloor, r.Mitigation.PlannedResidual)
	assert.Equal(t, BandMedium, r.Mitigation.PlannedResidualBand)
}

func TestComputeRisk_NoCreditLeavesMitigationOut(t *testing.T) {
	r := ComputeRisk(RiskInput{Probability: 0.5, Impact: 5, MitigationEffectiveness: 0.5}, time.Now())
	assert.Nil(t, r.Mitigation)
	assert.Less(t, r.Residual, r.Inherent, "the form preview still applies the typed hypothesis")
}

func TestComputeTenant_UnmeasuredCarriesNoExpectedScore(t *testing.T) {
	r := ComputeTenant(TenantInput{Credit: &Credit{}}, time.Now())
	assert.False(t, r.Measured)
	assert.Nil(t, r.Mitigation)
}
