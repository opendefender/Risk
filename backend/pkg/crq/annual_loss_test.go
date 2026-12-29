// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package crq

import "testing"

// #1867 — AnnualLoss is the ALE every assessment carries: the register reads it
// alone, the financial screens read it inside AssessDeterministic / AssessP.
func TestAnnualLoss_MatchesAssessment(t *testing.T) {
	q := NewQuantifier(600, DefaultReference())
	cases := []struct {
		name      string
		in        FinancialInputs
		crit      string
		wantXAF   float64
		wantBasis Basis
	}{
		{"explicit SLE and ARO", FinancialInputs{SLEXAF: f(20_000_000), ARO: f(0.5)}, "high", 10_000_000, BasisExplicit},
		{"fines only with ARO", FinancialInputs{FinesXAF: f(2_000_000), ARO: f(0.5)}, "critical", 1_000_000, BasisExplicit},
		{"downtime pair with ARO", FinancialInputs{DowntimeHours: f(4), HourlyDowntimeCostXAF: f(500_000), ARO: f(2)}, "high", 4_000_000, BasisExplicit},
		{"all components with ARO", FinancialInputs{FinesXAF: f(1), DataLossCostXAF: f(2), OtherDirectCostXAF: f(3), DowntimeHours: f(1), HourlyDowntimeCostXAF: f(4), ARO: f(10)}, "low", 100, BasisExplicit},
		{"components without ARO", FinancialInputs{DataLossCostXAF: f(3_000_000)}, "high", 15_000_000, BasisReference},
		{"ARO only", FinancialInputs{ARO: f(0.2)}, "medium", 600_000, BasisExplicit},
		{"explicit SLE wins over components", FinancialInputs{SLEXAF: f(1_000), FinesXAF: f(9_000_000), ARO: f(1)}, "low", 1_000, BasisExplicit},
		{"nothing", FinancialInputs{}, "critical", 50_000_000, BasisReference},
		{"zero amounts are not figures", FinancialInputs{SLEXAF: f(0), FinesXAF: f(0), ARO: f(0)}, "low", 500_000, BasisReference},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, basis := q.AnnualLoss(tc.in, tc.crit)
			if got != tc.wantXAF || basis != tc.wantBasis {
				t.Fatalf("AnnualLoss = %v %s, want %v %s", got, basis, tc.wantXAF, tc.wantBasis)
			}
			a := q.AssessDeterministic(tc.in, tc.crit)
			if a.ALE.XAF != got || a.ALEBasis != basis {
				t.Fatalf("assessment ALE = %v %s, AnnualLoss = %v %s", a.ALE.XAF, a.ALEBasis, got, basis)
			}
		})
	}
}
