// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/application/governance"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/middleware"
	"github.com/opendefender/openrisk/internal/service"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// Text chosen by a member must not become a formula in the spreadsheet of the
// admin who opens one of our CSV files (#2028).

// requireNoFormula reads the file with every list separator a spreadsheet uses.
func requireNoFormula(t *testing.T, file string) {
	t.Helper()
	for _, separator := range []rune{',', ';', '\t'} {
		r := csv.NewReader(strings.NewReader(file))
		r.Comma, r.LazyQuotes, r.FieldsPerRecord = separator, true, -1
		records, err := r.ReadAll()
		require.NoError(t, err)
		for _, record := range records {
			for _, cell := range record {
				if cell != "" {
					require.NotContainsf(t, "=+-@", cell[:1], "separator %q: cell %q is a formula", separator, cell)
				}
			}
		}
	}
}

func auditExportApp(t *testing.T) (*fiber.App, *repository.GormAuditChainRepository, uuid.UUID) {
	t.Helper()
	db, err := testdb.Open(t, sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&domain.AuditEvent{}, &domain.AuditChainSeal{}))
	chain := repository.NewGormAuditChainRepository(db)
	h := NewGovernanceHandler(GovernanceDeps{
		Recorder:    governance.NewAuditRecorder(chain),
		ExportAudit: governance.NewExportAuditTrailUseCase(chain),
	})
	tenant, actor := uuid.New(), uuid.New()
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		middleware.SetContext(c, &middleware.RequestContext{UserID: actor, OrganizationID: tenant})
		return c.Next()
	})
	app.Get("/export", h.ExportAuditEvents)
	return app, chain, tenant
}

func download(t *testing.T, app *fiber.App, path, userAgent string) (*http.Response, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("User-Agent", userAgent)
	resp, err := app.Test(req, 5000)
	require.NoError(t, err)
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(raw))
	return resp, string(raw)
}

func TestExportAuditEvents_CSV_NeutralisesFormulas(t *testing.T) {
	const link = `=HYPERLINK("http://evil.example","open")`
	app, chain, tenant := auditExportApp(t)

	// The export is itself audited, with the User-Agent of whoever sends it.
	download(t, app, "/export", link)
	download(t, app, "/export", "x;"+link)
	require.NoError(t, chain.Append(t.Context(), &domain.AuditEvent{
		TenantID: tenant, Action: domain.AuditActionUpdate, EntityType: "widget",
		EntityID: "@SUM(A1)", Summary: "-cmd|' /C calc'!A0;+1", RequestID: "+1+1",
		Path: "/widgets/x;=1+1", UserAgent: "Mozilla/5.0 (X11; Linux x86_64)",
	}))

	_, file := download(t, app, "/export", "test")

	r := csv.NewReader(strings.NewReader(file))
	r.Comment = '#'
	rows, err := r.ReadAll()
	require.NoError(t, err)
	require.Len(t, rows, 4, "a header and three events")
	col := map[string]int{}
	for i, name := range rows[0] {
		col[name] = i
	}
	require.Equal(t, "'"+link, rows[1][col["user_agent"]])
	require.Equal(t, "x;'"+link, rows[2][col["user_agent"]])
	require.Equal(t, "'-cmd|' /C calc'!A0;'+1", rows[3][col["summary"]])
	require.Equal(t, "'@SUM(A1)", rows[3][col["entity_id"]])
	require.Equal(t, "'+1+1", rows[3][col["request_id"]])
	require.Equal(t, "/widgets/x;'=1+1", rows[3][col["path"]])
	require.Equal(t, "Mozilla/5.0 (X11; Linux x86_64)", rows[3][col["user_agent"]], "ordinary text is unchanged")
	requireNoFormula(t, file)
}

// The signature and the hash chain cover the events, not the CSV text: the guard
// must leave both, and the JSON export, as they are.
func TestExportAuditEvents_GuardKeepsTheTrailVerifiable(t *testing.T) {
	t.Setenv("AUDIT_EXPORT_KEY", strings.Repeat("k", 32))
	app, _, _ := auditExportApp(t)
	download(t, app, "/export", "=1+1")

	resp, file := download(t, app, "/export", "=2+2")
	require.Equal(t, "true", resp.Header.Get("X-OpenRisk-Chain-Valid"))
	require.Contains(t, file, "# signature=HMAC-SHA256:"+resp.Header.Get("X-OpenRisk-Signature"))

	_, body := download(t, app, "/export?format=json", "test")
	var exp governance.AuditExport
	require.NoError(t, json.Unmarshal([]byte(body), &exp))
	require.Len(t, exp.Events, 2)
	require.Equal(t, "=1+1", exp.Events[0].UserAgent, "the JSON export keeps the recorded value")
	require.True(t, exp.Verification.Valid)
	require.True(t, governance.VerifyExportSignature(&exp))
}

func TestExportAnalytics_CSV_GuardsTheFrameworkName(t *testing.T) {
	app := fiber.New()
	h := NewAnalyticsHandler(nil)
	app.Get("/export", func(c *fiber.Ctx) error {
		return h.exportAsCSV(c, &service.DashboardSnapshot{
			RiskMetrics:       &service.RiskMetrics{},
			MitigationMetrics: &service.MitigationMetrics{},
			FrameworkAnalytics: []service.FrameworkAnalytics{
				{Framework: "ISO 27001", AssociatedRisks: 3, AverageRiskScore: 4.5},
				{Framework: "=1+1", AssociatedRisks: 1, AverageRiskScore: 2},
				{Framework: "x;=1+1", AssociatedRisks: 1, AverageRiskScore: 2},
				{Framework: "a,b\n\"c\"", AssociatedRisks: 1, AverageRiskScore: 2},
			},
		})
	})

	_, file := download(t, app, "/export", "test")
	requireNoFormula(t, file)
	_, table, found := strings.Cut(file, "Framework Compliance\n")
	require.True(t, found)
	rows, err := csv.NewReader(strings.NewReader(table)).ReadAll()
	require.NoError(t, err)
	require.Equal(t, [][]string{
		{"Framework", "Associated Risks", "Average Score"},
		{"ISO 27001", "3", "4.50"},
		{"'=1+1", "1", "2.00"},
		{"x;'=1+1", "1", "2.00"},
		{"a,b\n\"c\"", "1", "2.00"},
	}, rows)
}
