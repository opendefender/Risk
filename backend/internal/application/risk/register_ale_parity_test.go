// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package risk

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/crq"
)

// #1867 — the register (GET /risks/summary) and GET /financial/summary value a
// risk with the same function, so a risk quantified only by its loss
// components (fines, data loss, other direct cost, downtime) no longer reads as
// the reference amount on one screen and its composed SLE on the other.

func TestRegisterALEParity_Success(t *testing.T) {
	tenant, other := uuid.New(), uuid.New()
	reg := &sharedRegister{byTenant: map[uuid.UUID][]domain.Risk{
		tenant: {
			// explicit SLE × ARO: 10 M
			{ID: uuid.New(), Title: "Ransomware", Criticality: domain.RiskCriticalityHigh,
				SLEXAF: fp(20_000_000), ARO: fp(0.5), Status: domain.RiskOpen},
			// components only, with ARO: (2 M fines + 8 h × 250 k) × 0.5 = 2 M
			{ID: uuid.New(), Title: "GDPR fine", Criticality: domain.RiskCriticalityCritical,
				FinesXAF: fp(2_000_000), DowntimeHours: fp(8), HourlyDowntimeCostXAF: fp(250_000), ARO: fp(0.5)},
			// components only, no ARO: the reference amount on both screens
			{ID: uuid.New(), Title: "Data leak", Criticality: domain.RiskCriticalityHigh,
				DataLossCostXAF: fp(3_000_000), OtherDirectCostXAF: fp(1_000_000)},
			// ARO only: reference SLE annualized, as the assessment does
			{ID: uuid.New(), Title: "DDoS", Criticality: domain.RiskCriticalityMedium, ARO: fp(0.2)},
			// nothing: reference
			{ID: uuid.New(), Title: "Phishing", Criticality: domain.RiskCriticalityLow},
			// closed: out of both
			{ID: uuid.New(), Title: "Old fine", Criticality: domain.RiskCriticalityCritical,
				FinesXAF: fp(900_000_000), ARO: fp(1), Status: domain.RiskClosed},
		},
		other: {{ID: uuid.New(), Title: "Foreign", Criticality: domain.RiskCriticalityCritical,
			FinesXAF: fp(1e12), ARO: fp(1)}},
	}}

	register, fin := bothSummaries(t, reg, tenant)

	ref := crq.DefaultReference()
	want := 10_000_000 + 2_000_000 + ref.For("high") + ref.For("medium")*0.2 + ref.For("low")
	require.Equal(t, FinancialDataOK, fin.DataStatus)
	require.Equal(t, FinancialDataOK, register.Active.DataStatus)
	require.NotNil(t, register.Active.ALEXAF)
	assert.InDelta(t, want, fin.TotalALE.XAF, 0.01)
	assert.InDelta(t, fin.TotalALE.XAF, *register.Active.ALEXAF, 0.01,
		"register and financial summary give one exposure for a mixed register")
}

// The issue's case: every quantified risk carries components only.
func TestRegisterALEParity_ComponentOnly(t *testing.T) {
	tenant := uuid.New()
	reg := &sharedRegister{byTenant: map[uuid.UUID][]domain.Risk{tenant: {
		{ID: uuid.New(), Title: "GDPR fine", Criticality: domain.RiskCriticalityCritical,
			FinesXAF: fp(2_000_000), ARO: fp(0.5), Status: domain.RiskOpen},
		{ID: uuid.New(), Title: "Outage", Criticality: domain.RiskCriticalityHigh,
			DowntimeHours: fp(4), HourlyDowntimeCostXAF: fp(500_000), ARO: fp(2)},
	}}}

	register, fin := bothSummaries(t, reg, tenant)

	require.NotNil(t, register.Active.ALEXAF)
	assert.InDelta(t, 1_000_000+4_000_000, *register.Active.ALEXAF, 0.01,
		"composed SLE × ARO, not the 50 M + 15 M reference amounts")
	assert.InDelta(t, fin.TotalALE.XAF, *register.Active.ALEXAF, 0.01)
}

func TestRegisterALEParity_NotFound(t *testing.T) {
	// A tenant with no risk at all: zero on both, no figure on either.
	reg := &sharedRegister{byTenant: map[uuid.UUID][]domain.Risk{}}

	register, fin := bothSummaries(t, reg, uuid.New())

	assert.Zero(t, register.Active.Count)
	assert.Nil(t, register.Active.ALEXAF)
	assert.Zero(t, fin.TotalALE.XAF)
	assert.Equal(t, FinancialDataInsufficient, register.Active.DataStatus)
	assert.Equal(t, FinancialDataInsufficient, fin.DataStatus)
}

func TestRegisterALEParity_Unauthorized(t *testing.T) {
	repo := &fakeSummaryRepo{}
	uc := NewGetRiskSummaryUseCase(repo, crq.NewQuantifier(600, crq.DefaultReference()), fakeEntitlement{allowed: true})

	got, err := uc.Execute(context.Background(), uuid.Nil, uuid.New(), domain.RiskViewAll, "")

	require.ErrorIs(t, err, domain.ErrUnauthorized)
	assert.Nil(t, got)
	assert.False(t, repo.exposureRead, "no exposure is read for a nil tenant")
}
