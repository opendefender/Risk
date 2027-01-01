// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package handler

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/datatypes"

	"github.com/opendefender/openrisk/internal/application/board"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/middleware"
	authpkg "github.com/opendefender/openrisk/pkg/auth"
)

// ---------------------------------------------------------------------------
// #1876 — the board report names its approver, a draft says it is one on
// every page, and the file is named in the report's language.
// ---------------------------------------------------------------------------

// boardTestRepo is a tenant-scoped in-memory BoardReportRepository.
type boardTestRepo struct {
	reports map[uuid.UUID]*domain.BoardReport
}

func (r *boardTestRepo) Create(_ context.Context, b *domain.BoardReport) error {
	r.reports[b.ID] = b
	return nil
}
func (r *boardTestRepo) GetByID(_ context.Context, id, tenant uuid.UUID) (*domain.BoardReport, error) {
	b, ok := r.reports[id]
	if !ok || b.TenantID != tenant {
		return nil, nil
	}
	cp := *b
	return &cp, nil
}
func (r *boardTestRepo) List(_ context.Context, tenant uuid.UUID) ([]domain.BoardReport, error) {
	var out []domain.BoardReport
	for _, b := range r.reports {
		if b.TenantID == tenant {
			out = append(out, *b)
		}
	}
	return out, nil
}
func (r *boardTestRepo) Update(_ context.Context, b *domain.BoardReport) error {
	cp := *b
	r.reports[b.ID] = &cp
	return nil
}
func (r *boardTestRepo) Delete(context.Context, uuid.UUID, uuid.UUID) error { return nil }

type boardTestUsers map[uuid.UUID]*domain.User

func (u boardTestUsers) GetByID(_ context.Context, id uuid.UUID) (*domain.User, error) {
	return u[id], nil
}

type boardFixture struct {
	app      *fiber.App
	repo     *boardTestRepo
	tenant   uuid.UUID
	approver uuid.UUID
}

const boardApprovePerm = "reports:board:approve"

// newBoardFixture mounts the approve and PDF routes with the guards main.go
// gives them. X-Test-Actor picks the caller: "approver" holds the right,
// "reader" can read board reports but not approve them, "outsider" is an
// approver of another tenant.
func newBoardFixture(t *testing.T) *boardFixture {
	t.Helper()
	f := &boardFixture{
		repo:     &boardTestRepo{reports: map[uuid.UUID]*domain.BoardReport{}},
		tenant:   uuid.New(),
		approver: uuid.New(),
	}
	users := boardTestUsers{f.approver: {ID: f.approver, FullName: "Awa Ndiaye", Email: "awa@example.test"}}
	h := NewBoardReportHandler(nil,
		board.NewGetBoardReportUseCase(f.repo), board.NewListBoardReportsUseCase(f.repo), nil,
		board.NewApproveBoardReportUseCase(f.repo, users), nil, users)

	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	protected := app.Group("/api/v1", func(c *fiber.Ctx) error {
		tenant, user := f.tenant, f.approver
		perms := []string{"reports:board:read", boardApprovePerm}
		switch c.Get("X-Test-Actor") {
		case "approver":
		case "reader":
			user, perms = uuid.New(), []string{"reports:board:read"}
		case "outsider":
			tenant, user = uuid.New(), uuid.New()
		default:
			return c.SendStatus(fiber.StatusUnauthorized)
		}
		c.Locals("permissions", perms)
		c.Locals("user", &authpkg.Claims{Sub: user, TenantID: tenant, Permissions: perms})
		middleware.SetContext(c, &middleware.RequestContext{UserID: user, OrganizationID: tenant})
		return c.Next()
	})
	protected.Post("/reports/board/:reportId/approve", middleware.RequirePermission(boardApprovePerm), h.Approve)
	protected.Get("/reports/board", middleware.RequirePermission("reports:board:read"), h.List)
	protected.Get("/reports/board/:reportId", middleware.RequirePermission("reports:board:read"), h.Get)
	protected.Get("/reports/board/:reportId/pdf", middleware.RequirePermission("reports:board:read"), h.DownloadPDF)
	f.app = app
	return f
}

func (f *boardFixture) seed(locale, period string, pages int) uuid.UUID {
	id := uuid.New()
	// A long enough narrative to spill over several pages.
	body := strings.Repeat("Le conseil suit l'avancement du plan de traitement des risques. ", 12*pages)
	f.repo.reports[id] = &domain.BoardReport{
		ID: id, TenantID: f.tenant, Status: domain.BoardReportDraft,
		Locale: locale, PeriodLabel: period, Title: "Rapport du conseil",
		OrganizationName: "Microfinance du Littoral",
		ExecutiveSummary: body, RiskCommentary: body,
		ExposureSnapshot: datatypes.JSON(`{"quantified_risks":0,"total_risks":3}`),
		CreatedAt:        time.Date(2026, 12, 28, 9, 30, 0, 0, time.UTC),
	}
	return id
}

func (f *boardFixture) status(t *testing.T, method, path, actor string) (int, []byte, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("X-Test-Actor", actor)
	resp, err := f.app.Test(req, -1)
	require.NoError(t, err)
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, raw, resp.Header.Get(fiber.HeaderContentDisposition)
}

// cp1252 renders s the way fpdf's default translator writes it into a content
// stream, so an assertion can look for a French string in the PDF.
func cp1252(s string) string {
	repl := map[rune]byte{'—': 0x97, '·': 0xB7, 'é': 0xE9, 'É': 0xC9, 'è': 0xE8, 'ç': 0xE7, 'û': 0xFB}
	var b strings.Builder
	for _, r := range s {
		if c, ok := repl[r]; ok {
			b.WriteByte(c)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

var (
	pdfPageMarker = regexp.MustCompile(`Page \d+/\d+`)
	// Only "\n" ends the data: a "\r" before it can be the stream's own last byte.
	pdfStream = regexp.MustCompile(`(?s)stream\n(.*?)\nendstream`)
)

// boardPDFText inflates every content stream of the document, one page each,
// and returns their concatenation.
func boardPDFText(t *testing.T, doc []byte) string {
	t.Helper()
	var out strings.Builder
	for _, m := range pdfStream.FindAllSubmatch(doc, -1) {
		zr, err := zlib.NewReader(bytes.NewReader(m[1]))
		if err != nil {
			continue
		}
		raw, err := io.ReadAll(zr)
		_ = zr.Close()
		if err == nil {
			out.Write(raw)
		}
	}
	require.NotEmpty(t, out.String(), "no readable content stream in the PDF")
	return out.String()
}

func TestApproveBoardReport_Success_HTTP(t *testing.T) {
	f := newBoardFixture(t)
	id := f.seed("fr", "décembre 2026", 1)

	code, raw, _ := f.status(t, "POST", "/api/v1/reports/board/"+id.String()+"/approve", "approver")
	require.Equal(t, fiber.StatusOK, code, string(raw))

	var got domain.BoardReport
	require.NoError(t, json.Unmarshal(raw, &got))
	assert.Equal(t, domain.BoardReportApproved, got.Status)
	assert.Equal(t, "Awa Ndiaye", got.ApprovedByName, "the page shows the approver by name")
	require.NotNil(t, got.ApprovedAt)

	// Approving twice stays idempotent.
	code, raw, _ = f.status(t, "POST", "/api/v1/reports/board/"+id.String()+"/approve", "approver")
	require.Equal(t, fiber.StatusOK, code)
	var again domain.BoardReport
	require.NoError(t, json.Unmarshal(raw, &again))
	assert.True(t, again.ApprovedAt.Equal(*got.ApprovedAt))
	assert.Equal(t, "Awa Ndiaye", again.ApprovedByName)

	// The approved PDF names the approver and the approval date.
	code, doc, _ := f.status(t, "GET", "/api/v1/reports/board/"+id.String()+"/pdf", "approver")
	require.Equal(t, fiber.StatusOK, code)
	text := boardPDFText(t, doc)
	assert.Contains(t, text, cp1252("Approuvé par"))
	assert.Contains(t, text, "Awa Ndiaye")
	assert.Contains(t, text, got.ApprovedAt.Format("02/01/2006"))
	assert.NotContains(t, text, "BROUILLON")
}

func TestApproveBoardReport_NotFound_HTTP(t *testing.T) {
	f := newBoardFixture(t)
	id := f.seed("fr", "décembre 2026", 1)

	code, _, _ := f.status(t, "POST", "/api/v1/reports/board/"+id.String()+"/approve", "outsider")
	assert.Equal(t, fiber.StatusNotFound, code, "another tenant's report does not exist for the caller")
	code, _, _ = f.status(t, "POST", "/api/v1/reports/board/"+uuid.NewString()+"/approve", "approver")
	assert.Equal(t, fiber.StatusNotFound, code)
	assert.Equal(t, domain.BoardReportDraft, f.repo.reports[id].Status)
}

func TestApproveBoardReport_Unauthorized_HTTP(t *testing.T) {
	f := newBoardFixture(t)
	id := f.seed("fr", "décembre 2026", 1)

	code, _, _ := f.status(t, "POST", "/api/v1/reports/board/"+id.String()+"/approve", "reader")
	assert.Equal(t, fiber.StatusForbidden, code, "reading board reports is not the right to approve them")
	code, _, _ = f.status(t, "POST", "/api/v1/reports/board/"+id.String()+"/approve", "")
	assert.Equal(t, fiber.StatusUnauthorized, code)
	assert.Equal(t, domain.BoardReportDraft, f.repo.reports[id].Status)
	assert.Nil(t, f.repo.reports[id].ApprovedBy)
}

// The test above drives the guard; this one ties that guard to the real route.
func TestApproveBoardReport_GuardIsMountedOnTheRoute(t *testing.T) {
	src := compositionRoot(t)
	assert.Contains(t, src, `boardApprove := middleware.RequirePermission("reports:board:approve")`)
	assert.Contains(t, src, `protected.Post("/reports/board/:reportId/approve", boardApprove, boardHandler.Approve)`)
}

func TestBoardReportPDF_DraftSaysSoOnEveryPage(t *testing.T) {
	for _, tc := range []struct {
		locale, period, want string
	}{
		{"fr", "décembre 2026", "BROUILLON — revue interne, non diffusable · décembre 2026 · Généré le 28/12/2026"},
		{"en", "December 2026", "DRAFT — for internal review, not for distribution · December 2026 · Generated on Dec 28, 2026"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			f := newBoardFixture(t)
			id := f.seed(tc.locale, tc.period, 3)

			code, doc, _ := f.status(t, "GET", "/api/v1/reports/board/"+id.String()+"/pdf", "reader")
			require.Equal(t, fiber.StatusOK, code)
			text := boardPDFText(t, doc)

			pages := len(pdfPageMarker.FindAllString(text, -1))
			require.GreaterOrEqual(t, pages, 2, "the fixture must span several pages")
			assert.Equal(t, pages, strings.Count(text, cp1252(tc.want)),
				"every page carries the draft marking, the period and the generation date")
		})
	}
}

func TestBoardReportPDF_FileNameInTheReportLanguage(t *testing.T) {
	f := newBoardFixture(t)
	id := f.seed("fr", "décembre 2026", 1)
	code, _, disposition := f.status(t, "GET", "/api/v1/reports/board/"+id.String()+"/pdf", "reader")
	require.Equal(t, fiber.StatusOK, code)
	assert.Contains(t, disposition, "rapport-conseil-decembre-2026.pdf")
}

func TestBoardReportFilename(t *testing.T) {
	for _, tc := range []struct{ locale, period, want string }{
		{"fr", "décembre 2026", "rapport-conseil-decembre-2026.pdf"},
		{"fr", "Décembre 2026", "rapport-conseil-decembre-2026.pdf"},
		{"en", "December 2026", "board-report-december-2026.pdf"},
		{"fr", "Février – Août 2027", "rapport-conseil-fevrier-aout-2027.pdf"},
		{"fr", "1er trimestre 2027 (Cœur)", "rapport-conseil-1er-trimestre-2027-coeur.pdf"},
		{"fr", "", "rapport-conseil.pdf"},
		{"en", "  ", "board-report.pdf"},
		{"", "juillet 2026", "rapport-conseil-juillet-2026.pdf"},
		{"fr", `../"x"; y`, "rapport-conseil-x-y.pdf"},
	} {
		assert.Equal(t, tc.want, boardReportFilename(tc.locale, tc.period), "%q %q", tc.locale, tc.period)
	}
}

// A total of the former method came from a fixed value per criticality: the API
// must not serve it, on the list or on the report, and the row keeps it.
func TestBoardReport_FormerTotalIsNotServed(t *testing.T) {
	f := newBoardFixture(t)
	id := f.seed("fr", "décembre 2026", 1)
	f.repo.reports[id].ExposureSnapshot = nil
	f.repo.reports[id].FinancialExposureFCFA = 103_500_000

	for _, path := range []string{"/api/v1/reports/board", "/api/v1/reports/board/" + id.String()} {
		code, raw, _ := f.status(t, "GET", path, "approver")
		require.Equal(t, 200, code, string(raw))
		assert.Contains(t, string(raw), id.String(), path)
		assert.NotContains(t, string(raw), "103500000", path)
	}
	assert.Equal(t, int64(103_500_000), f.repo.reports[id].FinancialExposureFCFA)
}
