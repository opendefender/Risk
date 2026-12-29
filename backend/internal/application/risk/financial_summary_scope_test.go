// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package risk

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/crq"
)

// #1864 — GET /risks/summary and GET /financial/summary read the same tenant
// through the same not-closed scope, so they give the same data status and,
// for risks with an explicit SLE and ARO, the same ALE.

// sharedRegister is one tenant-scoped register behind both endpoints' ports.
// Each read leaves the closed risks out, as the repository's activeRisks
// predicate does (status lower-cased, both stored vocabularies).
type sharedRegister struct {
	byTenant map[uuid.UUID][]domain.Risk
}

func isClosedStatus(s domain.RiskStatus) bool {
	st := strings.ToLower(string(s))
	return st == "closed" || st == "done"
}

func (r *sharedRegister) active(tenant uuid.UUID) []domain.Risk {
	var out []domain.Risk
	for _, rk := range r.byTenant[tenant] {
		if !isClosedStatus(rk.Status) {
			out = append(out, rk)
		}
	}
	return out
}

func (r *sharedRegister) ListActiveRisksForFinancial(_ context.Context, tenant uuid.UUID) ([]domain.Risk, error) {
	return r.active(tenant), nil
}

func (r *sharedRegister) CountFinancialCoverage(_ context.Context, tenant uuid.UUID) (int, int, error) {
	rs := r.active(tenant)
	q := 0
	for i := range rs {
		if rs[i].HasLossFigures() {
			q++
		}
	}
	return len(rs), q, nil
}

func (r *sharedRegister) ViewCounts(context.Context, uuid.UUID, uuid.UUID) (map[domain.RiskView]int64, error) {
	return map[domain.RiskView]int64{}, nil
}

func (r *sharedRegister) CriticalityCounts(context.Context, uuid.UUID, uuid.UUID, domain.RiskView, string) (map[domain.CriticalityLevel]int64, error) {
	return map[domain.CriticalityLevel]int64{}, nil
}

func (r *sharedRegister) CountActive(_ context.Context, tenant uuid.UUID) (int64, error) {
	return int64(len(r.active(tenant))), nil
}

func (r *sharedRegister) ActiveExposureInputs(_ context.Context, tenant uuid.UUID) ([]domain.RiskExposureInput, error) {
	rs := r.active(tenant)
	out := make([]domain.RiskExposureInput, len(rs))
	for i := range rs {
		out[i] = domain.RiskExposureInput{SLEXAF: rs[i].SLEXAF, ARO: rs[i].ARO,
			Criticality: domain.CriticalityLevel(rs[i].Criticality), Quantified: rs[i].HasLossFigures()}
	}
	return out, nil
}

func bothSummaries(t *testing.T, reg *sharedRegister, tenant uuid.UUID) (*domain.RiskSummary, *FinancialSummary) {
	t.Helper()
	q := crq.NewQuantifier(600, crq.DefaultReference())
	register, err := NewGetRiskSummaryUseCase(reg, q, fakeEntitlement{allowed: true}).
		Execute(context.Background(), tenant, uuid.New(), domain.RiskViewAll, "")
	require.NoError(t, err)
	fin, err := NewFinancialSummaryUseCase(reg, q).WithCoverageCounter(reg).
		Execute(context.Background(), tenant)
	require.NoError(t, err)
	return register, fin
}

func TestFinancialSummaryScope_Success(t *testing.T) {
	tenant, other := uuid.New(), uuid.New()
	reg := &sharedRegister{byTenant: map[uuid.UUID][]domain.Risk{
		tenant: {
			{ID: uuid.New(), Title: "Ransomware", Criticality: domain.RiskCriticalityHigh,
				SLEXAF: fp(20_000_000), ARO: fp(0.5), Status: domain.RiskOpen}, // 10 M
			{ID: uuid.New(), Title: "Phishing", Criticality: domain.RiskCriticalityMedium}, // reference, NULL status reads open
			{ID: uuid.New(), Title: "Old breach", Criticality: domain.RiskCriticalityCritical,
				SLEXAF: fp(900_000_000), ARO: fp(1), Status: domain.RiskClosed},
			{ID: uuid.New(), Title: "Legacy", Criticality: domain.RiskCriticalityCritical,
				SLEXAF: fp(700_000_000), ARO: fp(1), Status: "Done"},
		},
		other: {{ID: uuid.New(), Title: "Foreign", Criticality: domain.RiskCriticalityCritical,
			SLEXAF: fp(1e12), ARO: fp(1)}},
	}}

	register, fin := bothSummaries(t, reg, tenant)

	assert.Equal(t, 2, fin.TotalRisks, "closed risks are out of the coverage count")
	assert.Equal(t, 1, fin.QuantifiedRisks)
	assert.Equal(t, int64(fin.TotalRisks), register.Active.Count)
	require.NotNil(t, register.Active.QuantifiedRisks)
	assert.Equal(t, int64(fin.QuantifiedRisks), *register.Active.QuantifiedRisks)
	assert.Equal(t, FinancialDataOK, fin.DataStatus)
	assert.Equal(t, fin.DataStatus, register.Active.DataStatus)
	require.NotNil(t, register.Active.ALEXAF)
	want := 10_000_000 + crq.DefaultReference().For("medium")
	assert.InDelta(t, want, fin.TotalALE.XAF, 0.01, "closed risks are out of the portfolio ALE")
	assert.InDelta(t, fin.TotalALE.XAF, *register.Active.ALEXAF, 0.01, "both screens show one exposure")
	for _, top := range fin.TopRisks {
		assert.NotContains(t, []string{"Old breach", "Legacy"}, top.Title)
	}
}

// The issue's case: the only quantified risks are closed. Both endpoints say
// insufficient_data and neither shows a figure built from the reference model.
func TestFinancialSummaryScope_ClosedOnlyQuantified(t *testing.T) {
	tenant := uuid.New()
	reg := &sharedRegister{byTenant: map[uuid.UUID][]domain.Risk{tenant: {
		{ID: uuid.New(), Title: "Phishing", Criticality: domain.RiskCriticalityHigh, Status: domain.RiskOpen},
		{ID: uuid.New(), Title: "Old breach", Criticality: domain.RiskCriticalityCritical,
			SLEXAF: fp(900_000_000), ARO: fp(1), Status: domain.RiskClosed},
		{ID: uuid.New(), Title: "Legacy", Criticality: domain.RiskCriticalityHigh,
			FinesXAF: fp(5_000_000), Status: "done"},
	}}}

	register, fin := bothSummaries(t, reg, tenant)

	assert.Equal(t, FinancialDataInsufficient, fin.DataStatus)
	assert.Equal(t, FinancialDataInsufficient, register.Active.DataStatus)
	assert.Nil(t, register.Active.ALEXAF)
	assert.Equal(t, 1, fin.TotalRisks)
	assert.Equal(t, 0, fin.QuantifiedRisks)
	require.NotNil(t, register.Active.QuantifiedRisks)
	assert.Zero(t, *register.Active.QuantifiedRisks)
}

func TestFinancialSummaryScope_NotFound(t *testing.T) {
	// No object is missing: a tenant with only closed risks (or none) gets a
	// well-formed summary of zeros, the same on both endpoints.
	tenant := uuid.New()
	reg := &sharedRegister{byTenant: map[uuid.UUID][]domain.Risk{tenant: {
		{ID: uuid.New(), Title: "Old breach", Criticality: domain.RiskCriticalityCritical,
			SLEXAF: fp(900_000_000), ARO: fp(1), Status: domain.RiskClosed},
	}}}

	register, fin := bothSummaries(t, reg, tenant)

	assert.Zero(t, fin.TotalRisks)
	assert.Zero(t, fin.TotalALE.XAF)
	assert.Empty(t, fin.TopRisks)
	assert.Zero(t, register.Active.Count)
	assert.Equal(t, FinancialDataInsufficient, fin.DataStatus)
	assert.Equal(t, FinancialDataInsufficient, register.Active.DataStatus)
}

func TestFinancialSummaryScope_Unauthorized(t *testing.T) {
	lister := &mockFinancialLister{risks: []domain.Risk{{ID: uuid.New(), SLEXAF: fp(1), ARO: fp(1)}}}
	uc := NewFinancialSummaryUseCase(lister, crq.NewQuantifier(600, crq.DefaultReference()))

	got, err := uc.Execute(context.Background(), uuid.Nil)
	require.Error(t, err)
	assert.Nil(t, got)
	assert.ErrorIs(t, err, domain.ErrUnauthorized)
	assert.Equal(t, 401, domain.HTTPStatusFromError(err))
	assert.Zero(t, lister.asked, "nothing is read for a nil tenant")
}
