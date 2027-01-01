// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package board

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/application/risk"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/ai"
	"github.com/opendefender/openrisk/pkg/crq"
)

type riskLister map[uuid.UUID][]domain.Risk

func (l riskLister) ListActiveRisksForFinancial(_ context.Context, tenant uuid.UUID) ([]domain.Risk, error) {
	return l[tenant], nil
}

type orgCurrency string

func (c orgCurrency) OrgCurrency(context.Context, uuid.UUID) (string, error) { return string(c), nil }

// noFrameworks is a compliance register without any framework.
type noFrameworks struct{ domain.ComplianceRepository }

func (noFrameworks) ListFrameworks(context.Context, uuid.UUID) ([]domain.ComplianceFramework, error) {
	return nil, nil
}

// inventiveAdvisor writes an amount nobody entered.
type inventiveAdvisor struct{}

func (inventiveAdvisor) Name() string { return "llm" }
func (inventiveAdvisor) GenerateBoardNarrative(context.Context, ai.BoardPosture) (ai.BoardNarrative, error) {
	return ai.BoardNarrative{FinancialCommentary: "L'exposition est estimée à 3,2 millions d'euros."}, nil
}

func generate(t *testing.T, currency string, risks []domain.Risk, advisor ai.Advisor) (*domain.BoardReport, crq.Exposure) {
	t.Helper()
	tenant := uuid.New()
	q := crq.NewQuantifier(600)
	fin := risk.NewFinancialSummaryUseCase(riskLister{tenant: risks}, q).
		WithPresenters(risk.NewFinancialPresenterFactory(q).WithCurrency(orgCurrency(currency)))
	repo := &fakeBoardRepo{reports: map[uuid.UUID]*domain.BoardReport{}}
	br, err := NewGenerateBoardReportUseCase(repo, fin, noFrameworks{}, nil, advisor).
		Execute(context.Background(), tenant, uuid.New(), GenerateBoardReportInput{PeriodLabel: "décembre 2026"})
	require.NoError(t, err)
	var e crq.Exposure
	require.NoError(t, json.Unmarshal(br.ExposureSnapshot, &e))
	return br, e
}

func amount(v float64) *float64 { return &v }

func TestGenerateBoardReport_Success(t *testing.T) {
	risks := []domain.Risk{
		{ID: uuid.New(), Criticality: "critical", SLEXAF: amount(4_000_000), ARO: amount(2)},
		{ID: uuid.New(), Criticality: "critical"}, {ID: uuid.New(), Criticality: "high"},
		{ID: uuid.New(), Criticality: "medium"}, {ID: uuid.New(), Criticality: "low"},
	}
	br, e := generate(t, "EUR", risks, nil)
	assert.Equal(t, 5, br.RisksTotal)
	assert.Equal(t, 2, br.RisksCritical)
	assert.Equal(t, int64(8_000_000), br.FinancialExposureFCFA)
	assert.Equal(t, crq.CurrencyEUR, e.Currency)
	assert.InDelta(t, 12_195.92, *e.Amount, 0.01)
	assert.Contains(t, br.FinancialCommentary, "12 196 EUR, pour 1 risque sur 5 chiffré")
	assert.NotContains(t, br.ExecutiveSummary, "FCFA")

	_, xaf := generate(t, "XAF", risks, nil)
	assert.Equal(t, "8 000 000 FCFA", xaf.Label(false))
}

func TestGenerateBoardReport_NotFound(t *testing.T) {
	// Nothing quantified: no amount, whatever a language model writes.
	risks := []domain.Risk{{ID: uuid.New(), Criticality: "critical"}, {ID: uuid.New(), Criticality: "high", SLEXAF: amount(1e6)}}
	br, e := generate(t, "EUR", risks, inventiveAdvisor{})
	assert.Equal(t, "template", br.GeneratedByModel, "the invented amount discards the text")
	assert.Zero(t, br.FinancialExposureFCFA)
	assert.False(t, e.Quantified())
	assert.Equal(t, "2 risques à chiffrer", e.Coverage(false))
	assert.Contains(t, br.FinancialCommentary, "Exposition non quantifiée")
}

type failingFinancials struct{ err error }

func (f failingFinancials) Execute(context.Context, uuid.UUID) (*risk.FinancialSummary, error) {
	return nil, f.err
}

func TestGenerateBoardReport_Unauthorized(t *testing.T) {
	// A nil tenant is refused by the financial service and nothing is stored; any
	// other failure stops the report too, instead of reading "not quantified".
	repo := &fakeBoardRepo{reports: map[uuid.UUID]*domain.BoardReport{}}
	fin := risk.NewFinancialSummaryUseCase(riskLister{}, crq.NewQuantifier(600))
	_, err := NewGenerateBoardReportUseCase(repo, fin, noFrameworks{}, nil, nil).
		Execute(context.Background(), uuid.Nil, uuid.New(), GenerateBoardReportInput{})
	require.ErrorIs(t, err, domain.ErrUnauthorized)

	_, err = NewGenerateBoardReportUseCase(repo, failingFinancials{errors.New("db down")}, noFrameworks{}, nil, nil).
		Execute(context.Background(), uuid.New(), uuid.New(), GenerateBoardReportInput{})
	require.Error(t, err)
	assert.Empty(t, repo.reports)
}
