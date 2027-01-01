// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/application/board"
	"github.com/opendefender/openrisk/internal/application/dashboard"
	appreport "github.com/opendefender/openrisk/internal/application/report"
	"github.com/opendefender/openrisk/internal/application/risk"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/middleware"
	"github.com/opendefender/openrisk/pkg/crq"
)

// BUG-007 / #1880 — one rule for money, one source, the organisation's currency.
// The same register is read through the five screens that show an exposure
// (register, risk drawer, quantification, executive dashboard, board report with
// its PDF) and through the generated reports, over HTTP and the real repository.

type tenantCurrencies map[uuid.UUID]string

func (c tenantCurrencies) OrgCurrency(_ context.Context, tenant uuid.UUID) (string, error) {
	return c[tenant], nil
}

type noComplianceFrameworks struct{ domain.ComplianceRepository }

func (noComplianceFrameworks) ListFrameworks(context.Context, uuid.UUID) ([]domain.ComplianceFramework, error) {
	return nil, nil
}

type moneyScreens struct {
	*tenantRiskApp
	app        *fiber.App
	repo       *repository.GormRiskRepository
	quantifier *crq.Quantifier
	presenters *risk.FinancialPresenterFactory
}

func newMoneyScreens(t *testing.T, currencies tenantCurrencies) *moneyScreens {
	t.Helper()
	h := newTenantRiskApp(t)
	q := crq.NewQuantifier(600)
	repo := repository.NewGormRiskRepository(h.db)
	presenters := risk.NewFinancialPresenterFactory(q).WithCurrency(currencies)
	summary := risk.NewFinancialSummaryUseCase(repo, q).WithPresenters(presenters).WithCoverageCounter(repo)

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		middleware.SetContext(c, &middleware.RequestContext{UserID: uuid.New(), OrganizationID: *h.acting})
		return c.Next()
	})
	risks := NewRiskHandler(nil, risk.NewGetRiskUseCase(repo), risk.NewListRisksUseCase(repo), nil, nil, nil, nil, nil, q).
		WithFinancialPresenters(presenters).
		WithSummary(risk.NewGetRiskSummaryUseCase(repo, q, nil).WithPresenters(presenters))
	app.Get("/risks", risks.GetRisks)
	app.Get("/risks/summary", risks.GetRiskSummary)
	app.Get("/risks/:id/financial", risks.GetRiskFinancial)
	app.Get("/analytics/financial", NewFinancialAnalyticsHandler(summary).GetFinancialSummary)
	app.Get("/analytics/executive", NewExecutiveDashboardHandler(dashboard.NewGetExecutiveDashboardUseCase().
		WithFinancial(summary).WithRisks(repo).WithQuantifier(q)).GetExecutiveDashboard)
	reports := &boardTestRepo{reports: map[uuid.UUID]*domain.BoardReport{}}
	boards := NewBoardReportHandler(
		board.NewGenerateBoardReportUseCase(reports, summary, noComplianceFrameworks{}, nil, nil),
		board.NewGetBoardReportUseCase(reports), nil, nil, nil, nil, nil)
	app.Post("/board", boards.Generate)
	app.Get("/board/:reportId/pdf", boards.DownloadPDF)
	return &moneyScreens{tenantRiskApp: h, app: app, repo: repo, quantifier: q, presenters: presenters}
}

func (m *moneyScreens) raw(t *testing.T, method, path string) []byte {
	t.Helper()
	resp, err := m.app.Test(httptest.NewRequest(method, path, nil), -1)
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Less(t, resp.StatusCode, 300, "%s %s: %s", method, path, body)
	return body
}

func (m *moneyScreens) get(t *testing.T, path string, into any) {
	t.Helper()
	require.NoError(t, json.Unmarshal(m.raw(t, http.MethodGet, path), into))
}

// report renders a generated report's text: figures, sentences and rows.
func (m *moneyScreens) report(t *testing.T, tenant uuid.UUID, kind domain.ReportType) string {
	t.Helper()
	tpl, err := appreport.TemplateFor(kind)
	require.NoError(t, err)
	c, err := appreport.Build(context.Background(),
		appreport.Sources{Risks: m.repo, Quantifier: m.quantifier, Presenters: m.presenters},
		appreport.Request{TenantID: tenant, Type: kind, Locale: domain.ReportLocaleFR, Template: tpl}, nil)
	require.NoError(t, err)
	text, err := json.Marshal(c)
	require.NoError(t, err)
	return string(text)
}

func (m *moneyScreens) seed(t *testing.T, tenant uuid.UUID, quantified, total int) {
	t.Helper()
	m.as(tenant)
	for i := range total {
		body := map[string]any{"title": fmt.Sprintf("R%d", i), "description": "x", "impact": 9, "probability": 0.9}
		if i < quantified {
			body["sle_xaf"], body["aro"] = 4_000_000, 2
		}
		status, got := m.do(t, http.MethodPost, "/api/v1/risks", body)
		require.Equal(t, http.StatusCreated, status, "%v", got)
	}
}

type screenFigures struct {
	Summary struct {
		Active struct {
			Count           int              `json:"count"`
			QuantifiedRisks int              `json:"quantified_risks"`
			ALEXAF          *float64         `json:"ale_xaf"`
			FX              *crq.FXReference `json:"fx"`
		} `json:"active"`
	}
	Rows struct {
		Items []domain.Risk `json:"items"`
	}
	Financial risk.FinancialSummary
	Executive dashboard.ExecutiveDashboard
	Drawers   []crq.FinancialAssessment
	Board     domain.BoardReport
	Exposure  crq.Exposure
	PDF       string
}

func (m *moneyScreens) read(t *testing.T, tenant uuid.UUID) screenFigures {
	t.Helper()
	m.as(tenant)
	var f screenFigures
	m.get(t, "/risks/summary", &f.Summary)
	m.get(t, "/risks?limit=100", &f.Rows)
	m.get(t, "/analytics/financial", &f.Financial)
	m.get(t, "/analytics/executive", &f.Executive)
	for _, r := range f.Rows.Items {
		var a crq.FinancialAssessment
		m.get(t, "/risks/"+r.ID.String()+"/financial", &a)
		f.Drawers = append(f.Drawers, a)
	}
	require.NoError(t, json.Unmarshal(m.raw(t, http.MethodPost, "/board"), &f.Board))
	require.NoError(t, json.Unmarshal(f.Board.ExposureSnapshot, &f.Exposure))
	f.PDF = pdfText(t, m.raw(t, http.MethodGet, "/board/"+f.Board.ID.String()+"/pdf"))
	return f
}

func TestMoneyRule_FiveScreensAgree(t *testing.T) {
	eur, cad, xaf, other := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	m := newMoneyScreens(t, tenantCurrencies{eur: "EUR", cad: "CAD", xaf: "XAF", other: "EUR"})
	m.seed(t, other, 3, 3) // another organisation's amounts must appear nowhere

	for _, tc := range []struct {
		name          string
		tenant        uuid.UUID
		currency      string
		amount        float64
		label, absent string
	}{
		{"EUR", eur, "EUR", 12_195.92, "12 196 EUR", "8 000 000 FCFA"},
		{"CAD", cad, "CAD", 19_658.63, "19 659 CAD", "8 000 000 FCFA"},
		{"XAF", xaf, "XAF", 8_000_000, "8 000 000 FCFA", "EUR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m.seed(t, tc.tenant, 1, 5) // 1 risk of 5: 4 000 000 FCFA twice a year
			f := m.read(t, tc.tenant)

			// 1. Register: total, coverage, currency, and rows that add up to it.
			require.NotNil(t, f.Summary.Active.ALEXAF)
			require.NotNil(t, f.Summary.Active.FX)
			assert.Equal(t, tc.currency, string(f.Summary.Active.FX.Currency))
			inCurrency := func(xaf float64) float64 { return xaf / f.Summary.Active.FX.RateXAF }
			assert.InDelta(t, tc.amount, inCurrency(*f.Summary.Active.ALEXAF), 0.01, "register")
			rows := 0.0
			for _, r := range f.Rows.Items {
				if r.ALEXAF != nil {
					rows += *r.ALEXAF
				}
			}
			assert.InDelta(t, tc.amount, inCurrency(rows), 0.01, "register rows")
			assert.Equal(t, []int{1, 5}, []int{f.Summary.Active.QuantifiedRisks, f.Summary.Active.Count})

			// 2. Risk drawers.
			drawers, quantified := 0.0, 0
			for _, a := range f.Drawers {
				require.NotNil(t, a.FX)
				assert.Equal(t, tc.currency, string(a.FX.Currency))
				drawers += a.ALE.XAF
				if a.Quantified {
					quantified++
				}
			}
			assert.InDelta(t, tc.amount, inCurrency(drawers), 0.01, "drawers")
			assert.Equal(t, 1, quantified)

			// 3. Quantification.
			assert.Equal(t, tc.currency, f.Financial.Currency)
			assert.InDelta(t, tc.amount, f.Financial.TotalALE.XAF/f.Financial.FXRateXAF, 0.01, "quantification")
			assert.Equal(t, []int{1, 5}, []int{f.Financial.QuantifiedRisks, f.Financial.TotalRisks})
			assert.NotEmpty(t, f.Financial.FXSource)
			assert.False(t, f.Financial.FXAsOf.IsZero())

			// 4. Executive dashboard.
			assert.Equal(t, tc.currency, f.Executive.Currency)
			assert.InDelta(t, tc.amount, inCurrency(f.Executive.Financial.TotalALE.XAF), 0.01, "executive")
			assert.Equal(t, []int{1, 5}, []int{f.Executive.Financial.QuantifiedRisks, f.Executive.Financial.TotalRisks})

			// 5. Board report, frozen figures and PDF.
			require.NotNil(t, f.Exposure.Amount)
			assert.InDelta(t, tc.amount, *f.Exposure.Amount, 0.01, "board report")
			assert.Equal(t, tc.currency, string(f.Exposure.Currency))
			assert.Contains(t, f.PDF, tc.label)
			assert.Contains(t, f.PDF, "1 risque sur 5")
			assert.Contains(t, f.PDF, "perte par occurrence", "the report cites its method")
			assert.NotContains(t, f.PDF, tc.absent)

			// Generated reports.
			for _, kind := range []domain.ReportType{domain.ReportTypeExecutiveSummary, domain.ReportTypeBoard, domain.ReportTypeRiskRegister} {
				text := m.report(t, tc.tenant, kind)
				assert.Contains(t, text, tc.label, string(kind))
				assert.NotContains(t, text, tc.absent, string(kind))
			}
		})
	}
}

// Nothing entered: no screen, export or PDF states a sum, in any currency.
func TestMoneyRule_NothingEntered_NoAmountAnywhere(t *testing.T) {
	for _, currency := range []string{"EUR", "XAF"} {
		t.Run(currency, func(t *testing.T) {
			tenant, other := uuid.New(), uuid.New()
			m := newMoneyScreens(t, tenantCurrencies{tenant: currency, other: currency})
			m.seed(t, other, 2, 2)
			m.seed(t, tenant, 0, 12)
			f := m.read(t, tenant)

			assert.Nil(t, f.Summary.Active.ALEXAF)
			for _, r := range f.Rows.Items {
				assert.Nil(t, r.ALEXAF)
				assert.Nil(t, r.ALEUSD)
			}
			require.Len(t, f.Drawers, 12)
			for _, a := range f.Drawers {
				assert.False(t, a.Quantified)
				assert.Zero(t, a.SLE.XAF+a.ALE.XAF+a.ALEWorst.XAF)
				assert.Nil(t, a.Distribution)
			}
			assert.Equal(t, risk.FinancialDataInsufficient, f.Financial.DataStatus)
			assert.Zero(t, f.Financial.TotalALE.XAF)
			assert.Empty(t, f.Financial.TopRisks)
			assert.Equal(t, risk.FinancialDataInsufficient, f.Executive.Financial.DataStatus)
			for _, r := range f.Executive.TopRisks {
				assert.Nil(t, r.ALE)
			}
			assert.Nil(t, f.Exposure.Amount)

			texts := map[string]string{"pdf": f.PDF,
				"narrative": strings.Join(append([]string{f.Board.ExecutiveSummary, f.Board.FinancialCommentary, f.Board.RiskCommentary}, f.Board.Recommendations...), "\n")}
			for _, kind := range []domain.ReportType{domain.ReportTypeExecutiveSummary, domain.ReportTypeBoard, domain.ReportTypeRiskRegister} {
				texts[string(kind)] = m.report(t, tenant, kind)
			}
			for name, text := range texts {
				assert.NotContains(t, text, "FCFA", name)
				assert.NotContains(t, text, "EUR", name)
			}
			assert.Contains(t, f.PDF, "12 risques", "the report says how many risks are to quantify")
			assert.Contains(t, texts["narrative"], "Exposition non quantifiée : 12 risques à chiffrer")
		})
	}
}

// A board report of the former method keeps its text, which was signed, but its
// PDF shows no total and says what an amount in the text is worth.
func TestBoardPDF_FormerMethodReport(t *testing.T) {
	h := &BoardReportHandler{}
	data := h.toReportData(context.Background(), &domain.BoardReport{Locale: "fr", RisksTotal: 4, FinancialExposureFCFA: 103_500_000})
	assert.Equal(t, "Non quantifiée", data.FinancialExposureLabel)
	assert.Equal(t, "Montant retiré (ancienne méthode)", data.FinancialExposureNote)
	assert.Contains(t, data.FinancialMethod, "valeur fixe par niveau de criticité")
}
