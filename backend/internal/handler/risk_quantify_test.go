// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/application/risk"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/crq"
)

// #1867 — a register row carries the ALE GET /risks/:id/financial gives for
// the same risk, including one quantified only by its loss components.
func TestRiskHandlerQuantify_MatchesFinancialAssessment(t *testing.T) {
	q := crq.NewQuantifier(600)
	h := &RiskHandler{crq: q}
	fp := func(v float64) *float64 { return &v }
	risks := map[string]*domain.Risk{
		"component only": {Criticality: domain.RiskCriticalityCritical, FinesXAF: fp(2_000_000),
			DowntimeHours: fp(8), HourlyDowntimeCostXAF: fp(250_000), ARO: fp(0.5)},
		"explicit": {Criticality: domain.RiskCriticalityHigh, SLEXAF: fp(20_000_000), ARO: fp(0.5)},
	}
	for name, r := range risks {
		t.Run(name, func(t *testing.T) {
			h.quantify(r)
			a := q.AssessDeterministic(risk.FinancialInputsFor(r))
			require.NotNil(t, r.ALEXAF)
			require.NotNil(t, r.ALEUSD)
			assert.Equal(t, a.ALE.XAF, *r.ALEXAF)
			assert.Equal(t, a.ALE.USD, *r.ALEUSD)
			assert.Equal(t, string(a.ALEBasis), r.ALEBasis)
		})
	}
	assert.InDelta(t, 2_000_000, *risks["component only"].ALEXAF, 0.01, "(2 M fines + 8 h × 250 k) × 0.5")
}

// A row without an amount or without a frequency carries no figure at all: a
// zero would read as "this risk costs nothing".
func TestRiskHandlerQuantify_NotQuantified(t *testing.T) {
	h := &RiskHandler{crq: crq.NewQuantifier(600)}
	fp := func(v float64) *float64 { return &v }
	for name, r := range map[string]*domain.Risk{
		"nothing entered": {Criticality: domain.RiskCriticalityCritical},
		"no frequency":    {Criticality: domain.RiskCriticalityHigh, SLEXAF: fp(1_000_000)},
		"no amount":       {Criticality: domain.RiskCriticalityLow, ARO: fp(2)},
	} {
		t.Run(name, func(t *testing.T) {
			h.quantify(r)
			assert.Nil(t, r.ALEXAF)
			assert.Nil(t, r.ALEUSD)
			assert.Equal(t, "none", r.ALEBasis)
		})
	}
}

func TestRiskHandlerQuantify_NilSafe(t *testing.T) {
	(&RiskHandler{}).quantify(&domain.Risk{})
	(&RiskHandler{crq: crq.NewQuantifier(600)}).quantify(nil)
}
