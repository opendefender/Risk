// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package report

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/application/risk"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/crq"
)

// fakeRisks serves each tenant only its own risks, as the GORM repository does
// with its tenant_id filter.
type fakeRisks struct {
	byTenant map[uuid.UUID][]domain.Risk
	asked    []uuid.UUID
}

func (f *fakeRisks) ListRisksForFinancial(_ context.Context, tenantID uuid.UUID) ([]domain.Risk, error) {
	f.asked = append(f.asked, tenantID)
	return f.byTenant[tenantID], nil
}

// ListActiveRisksForFinancial leaves the closed risks out, as the repository's
// activeRisks predicate does (#1864).
func (f *fakeRisks) ListActiveRisksForFinancial(_ context.Context, tenantID uuid.UUID) ([]domain.Risk, error) {
	f.asked = append(f.asked, tenantID)
	var out []domain.Risk
	for _, r := range f.byTenant[tenantID] {
		if st := strings.ToLower(string(r.Status)); st != "closed" && st != "done" {
			out = append(out, r)
		}
	}
	return out, nil
}

func ptr(v float64) *float64 { return &v }

// The issue's case: one risk with its own loss figures (SLE 20 M × ARO 0.5 =
// 10 M) and one nobody quantified.
func issueRisks(tenantID uuid.UUID) []domain.Risk {
	return []domain.Risk{
		{ID: uuid.New(), TenantID: tenantID, Name: "Ransomware ERP", Criticality: "medium",
			Score: 5, SLEXAF: ptr(20_000_000), ARO: ptr(0.5)},
		{ID: uuid.New(), TenantID: tenantID, Name: "Phishing", Criticality: "medium", Score: 3},
	}
}

func unquantifiedRisks(tenantID uuid.UUID) []domain.Risk {
	return []domain.Risk{
		{ID: uuid.New(), TenantID: tenantID, Name: "Phishing", Criticality: "medium", Score: 3},
		{ID: uuid.New(), TenantID: tenantID, Name: "Insider", Criticality: "high", Score: 6},
	}
}

func execRequest(tenantID uuid.UUID, t domain.ReportType) Request {
	tpl, _ := TemplateFor(t)
	return Request{TenantID: tenantID, Type: t, Locale: domain.ReportLocaleFR, Template: tpl}
}

func summaryValue(c Content, label string) string {
	for _, kv := range c.Summary {
		if kv.Label == label {
			return kv.Value
		}
	}
	return ""
}

func registerALE(t *testing.T, c Content) map[string]string {
	t.Helper()
	require.Len(t, c.Sections, 1)
	require.NotNil(t, c.Sections[0].Table)
	out := map[string]string{}
	for _, row := range c.Sections[0].Table.Rows {
		out[row[0]] = row[4]
	}
	return out
}

// screenTotalALE is total_ale as /analytics/financial computes it for the same
// risks: the figure the report must equal.
func screenTotalALE(t *testing.T, q *crq.Quantifier, risks []domain.Risk) float64 {
	t.Helper()
	tenantID := risks[0].TenantID
	uc := risk.NewFinancialSummaryUseCase(&fakeRisks{byTenant: map[uuid.UUID][]domain.Risk{tenantID: risks}}, q)
	sum, err := uc.Execute(context.Background(), tenantID)
	require.NoError(t, err)
	return sum.TotalALE.XAF
}

func TestBuildExecutive_Success(t *testing.T) {
	tenantID := uuid.New()
	risks := issueRisks(tenantID)
	q := crq.NewQuantifier(crq.DefaultXAFPerUSD)
	src := Sources{Risks: &fakeRisks{byTenant: map[uuid.UUID][]domain.Risk{tenantID: risks}}, Quantifier: q}

	c, err := Build(context.Background(), src, execRequest(tenantID, domain.ReportTypeExecutiveSummary), nil)
	require.NoError(t, err)

	// Only the quantified risk, and the same total the financial screen shows.
	assert.InDelta(t, 10_000_000, screenTotalALE(t, q, risks), 0.01)
	assert.Equal(t, "10 000 000 FCFA", summaryValue(c, "Exposition annuelle estimée"))
	assert.Equal(t, "1 / 2", summaryValue(c, "Risques chiffrés"))
	body := strings.Join(c.Sections[0].Body, "\n")
	assert.Contains(t, body, "exposition annuelle : 10 000 000 FCFA (1 risque sur 2 chiffré)")
	assert.Contains(t, body, "Méthode : perte annuelle = perte par occurrence")
}

// A closed risk carries no expected loss: the report's exposure leaves it out,
// as the financial screen does, and both still agree (#1864).
func TestBuildExecutive_ClosedRisksOutOfExposure(t *testing.T) {
	tenantID := uuid.New()
	closed := domain.Risk{ID: uuid.New(), TenantID: tenantID, Name: "Old breach", Criticality: "critical",
		Score: 9, SLEXAF: ptr(500_000_000), ARO: ptr(1), Status: domain.RiskClosed}
	legacy := domain.Risk{ID: uuid.New(), TenantID: tenantID, Name: "Legacy done", Criticality: "high",
		Score: 7, SLEXAF: ptr(100_000_000), ARO: ptr(1), Status: "DONE"}
	risks := append(issueRisks(tenantID), closed, legacy)
	q := crq.NewQuantifier(crq.DefaultXAFPerUSD)
	src := Sources{Risks: &fakeRisks{byTenant: map[uuid.UUID][]domain.Risk{tenantID: risks}}, Quantifier: q}

	c, err := Build(context.Background(), src, execRequest(tenantID, domain.ReportTypeExecutiveSummary), nil)
	require.NoError(t, err)

	assert.InDelta(t, 10_000_000, screenTotalALE(t, q, risks), 0.01)
	assert.Equal(t, "10 000 000 FCFA", summaryValue(c, "Exposition annuelle estimée"))
}

// The only quantified risk is closed: the report says the exposure is not
// quantified, the screen says insufficient_data (#1864).
func TestBuildExecutive_ClosedOnlyQuantified(t *testing.T) {
	tenantID := uuid.New()
	closed := domain.Risk{ID: uuid.New(), TenantID: tenantID, Name: "Old breach", Criticality: "critical",
		Score: 9, SLEXAF: ptr(500_000_000), ARO: ptr(1), Status: domain.RiskClosed}
	risks := append(unquantifiedRisks(tenantID), closed)
	q := crq.NewQuantifier(crq.DefaultXAFPerUSD)
	src := Sources{Risks: &fakeRisks{byTenant: map[uuid.UUID][]domain.Risk{tenantID: risks}}, Quantifier: q}

	c, err := Build(context.Background(), src, execRequest(tenantID, domain.ReportTypeExecutiveSummary), nil)
	require.NoError(t, err)
	assert.Equal(t, "Non quantifiée", summaryValue(c, "Exposition annuelle estimée"))

	sum, err := risk.NewFinancialSummaryUseCase(&fakeRisks{byTenant: map[uuid.UUID][]domain.Risk{tenantID: risks}}, q).
		Execute(context.Background(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, risk.FinancialDataInsufficient, sum.DataStatus)
}

func TestBuildExecutive_NotFound(t *testing.T) {
	// No quantified risk: the report says so and prints no amount.
	tenantID := uuid.New()
	src := Sources{Risks: &fakeRisks{byTenant: map[uuid.UUID][]domain.Risk{tenantID: unquantifiedRisks(tenantID)}}}

	c, err := Build(context.Background(), src, execRequest(tenantID, domain.ReportTypeExecutiveSummary), nil)
	require.NoError(t, err)

	assert.Equal(t, "Non quantifiée", summaryValue(c, "Exposition annuelle estimée"))
	body := strings.Join(c.Sections[0].Body, "\n")
	assert.Contains(t, body, "exposition annuelle : Non quantifiée (2 risques à chiffrer)")
	assert.NotContains(t, body, "FCFA")

	// An empty register is not quantified either.
	empty, err := Build(context.Background(), Sources{Risks: &fakeRisks{}},
		execRequest(uuid.New(), domain.ReportTypeExecutiveSummary), nil)
	require.NoError(t, err)
	assert.Equal(t, "Non quantifiée", summaryValue(empty, "Exposition annuelle estimée"))
}

func TestBuildExecutive_Unauthorized(t *testing.T) {
	// Another tenant's quantified risks never reach this tenant's total.
	mine, other := uuid.New(), uuid.New()
	src := &fakeRisks{byTenant: map[uuid.UUID][]domain.Risk{
		mine:  unquantifiedRisks(mine),
		other: issueRisks(other),
	}}

	c, err := Build(context.Background(), Sources{Risks: src}, execRequest(mine, domain.ReportTypeExecutiveSummary), nil)
	require.NoError(t, err)

	assert.Equal(t, []uuid.UUID{mine}, src.asked)
	assert.Equal(t, "Non quantifiée", summaryValue(c, "Exposition annuelle estimée"))
}

func TestBuildRiskRegister_Success(t *testing.T) {
	tenantID := uuid.New()
	src := Sources{Risks: &fakeRisks{byTenant: map[uuid.UUID][]domain.Risk{tenantID: issueRisks(tenantID)}}}

	c, err := Build(context.Background(), src, execRequest(tenantID, domain.ReportTypeRiskRegister), nil)
	require.NoError(t, err)

	ale := registerALE(t, c)
	assert.Equal(t, "10 000 000 FCFA", ale["Ransomware ERP"])
	assert.Equal(t, "Non quantifié", ale["Phishing"])

	en := execRequest(tenantID, domain.ReportTypeRiskRegister)
	en.Locale = domain.ReportLocaleEN
	c, err = Build(context.Background(), src, en, nil)
	require.NoError(t, err)
	assert.Equal(t, "Not quantified", registerALE(t, c)["Phishing"])
}

func TestBuildRiskRegister_NotFound(t *testing.T) {
	// A register with no quantified risk prints no amount on any row.
	tenantID := uuid.New()
	src := Sources{Risks: &fakeRisks{byTenant: map[uuid.UUID][]domain.Risk{tenantID: unquantifiedRisks(tenantID)}}}

	c, err := Build(context.Background(), src, execRequest(tenantID, domain.ReportTypeRiskRegister), nil)
	require.NoError(t, err)

	for name, v := range registerALE(t, c) {
		assert.Equal(t, "Non quantifié", v, name)
		assert.NotContains(t, v, "FCFA", name)
	}

	// Without a risk source the register is refused, not printed empty.
	_, err = Build(context.Background(), Sources{}, execRequest(tenantID, domain.ReportTypeRiskRegister), nil)
	require.Error(t, err)
}

func TestBuildRiskRegister_Unauthorized(t *testing.T) {
	mine, other := uuid.New(), uuid.New()
	src := &fakeRisks{byTenant: map[uuid.UUID][]domain.Risk{
		mine:  issueRisks(mine)[:1],
		other: unquantifiedRisks(other),
	}}

	c, err := Build(context.Background(), Sources{Risks: src}, execRequest(mine, domain.ReportTypeRiskRegister), nil)
	require.NoError(t, err)

	assert.Equal(t, []uuid.UUID{mine}, src.asked)
	ale := registerALE(t, c)
	assert.Len(t, ale, 1)
	assert.NotContains(t, ale, "Insider")
}

// An amount without a frequency, or a frequency without an amount, makes no
// annual loss: the row says so and no total adds it.
func TestBuildRiskRegister_IncompleteFigures(t *testing.T) {
	tenantID := uuid.New()
	risks := []domain.Risk{
		{ID: uuid.New(), TenantID: tenantID, Name: "Amende CNIL", Criticality: "medium", Score: 4, FinesXAF: ptr(8_000_000)},
		{ID: uuid.New(), TenantID: tenantID, Name: "Fréquence seule", Criticality: "medium", Score: 3, ARO: ptr(0.5)},
		{ID: uuid.New(), TenantID: tenantID, Name: "Zéro", Criticality: "medium", Score: 2, SLEXAF: ptr(0), ARO: ptr(0.5)},
	}
	src := Sources{Risks: &fakeRisks{byTenant: map[uuid.UUID][]domain.Risk{tenantID: risks}}}

	c, err := Build(context.Background(), src, execRequest(tenantID, domain.ReportTypeRiskRegister), nil)
	require.NoError(t, err)
	for name, v := range registerALE(t, c) {
		assert.Equal(t, "Non quantifié", v, name)
	}
	c, err = Build(context.Background(), src, execRequest(tenantID, domain.ReportTypeBoard), nil)
	require.NoError(t, err)
	assert.Equal(t, "Non quantifiée", summaryValue(c, "Exposition annuelle estimée"))
}

// A failing query fails the report: it must not come out as "not quantified".
func TestBuildExecutive_RiskQueryFails(t *testing.T) {
	_, err := Build(context.Background(), Sources{Risks: failingRisks{}},
		execRequest(uuid.New(), domain.ReportTypeExecutiveSummary), nil)
	require.Error(t, err)
}

type failingRisks struct{}

func (failingRisks) ListRisksForFinancial(context.Context, uuid.UUID) ([]domain.Risk, error) {
	return nil, errors.New("db down")
}
func (failingRisks) ListActiveRisksForFinancial(context.Context, uuid.UUID) ([]domain.Risk, error) {
	return nil, errors.New("db down")
}
