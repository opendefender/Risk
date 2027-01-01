// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package handler

import (
	"context"
	"encoding/json"
	"github.com/opendefender/openrisk/pkg/monitoring"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/application/board"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/crq"
	"github.com/opendefender/openrisk/pkg/fileupload"
	"github.com/opendefender/openrisk/pkg/report"
)

// userResolver resolves a user's display label for a report. *repository.GormUserRepository
// satisfies it (same shape as board.UserLookup).
type userResolver interface {
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
}

// BoardReportHandler wires the monthly board-report use cases to HTTP.
type BoardReportHandler struct {
	generateUC *board.GenerateBoardReportUseCase
	getUC      *board.GetBoardReportUseCase
	listUC     *board.ListBoardReportsUseCase
	updateUC   *board.UpdateBoardReportUseCase
	approveUC  *board.ApproveBoardReportUseCase
	deleteUC   *board.DeleteBoardReportUseCase
	users      userResolver
}

func NewBoardReportHandler(
	generate *board.GenerateBoardReportUseCase,
	get *board.GetBoardReportUseCase,
	list *board.ListBoardReportsUseCase,
	update *board.UpdateBoardReportUseCase,
	approve *board.ApproveBoardReportUseCase,
	del *board.DeleteBoardReportUseCase,
	users userResolver,
) *BoardReportHandler {
	return &BoardReportHandler{
		generateUC: generate,
		getUC:      get,
		listUC:     list,
		updateUC:   update,
		approveUC:  approve,
		deleteUC:   del,
		users:      users,
	}
}

type generateBoardReportInput struct {
	PeriodLabel string `json:"period_label"`
	Locale      string `json:"locale"`
}

// Generate godoc — builds a new DRAFT board report by aggregating the tenant's
// risk/compliance posture and asking the configured Advisor (Claude, or a
// deterministic template fallback) to write the narrative.
func (h *BoardReportHandler) Generate(c *fiber.Ctx) error {
	input := new(generateBoardReportInput)
	// Body is optional; ignore parse errors and fall back to defaults.
	_ = c.BodyParser(input)

	report, err := h.generateUC.Execute(c.UserContext(), tenantID(c), userID(c), board.GenerateBoardReportInput{
		PeriodLabel: strings.TrimSpace(input.PeriodLabel),
		Locale:      input.Locale,
	})
	if err != nil {
		return writeAppError(c, err)
	}
	monitoring.RecordReportGenerated("board")
	return c.Status(201).JSON(report)
}

// List godoc — a tenant's board reports, most recent first.
func (h *BoardReportHandler) List(c *fiber.Ctx) error {
	reports, err := h.listUC.Execute(c.UserContext(), tenantID(c))
	if err != nil {
		return writeAppError(c, err)
	}
	for i := range reports {
		reports[i] = *reports[i].WithoutFormerTotal()
	}
	return c.JSON(reports)
}

// Get godoc — one board report (JSON) scoped to the tenant.
func (h *BoardReportHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("reportId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid report id"})
	}
	report, err := h.getUC.Execute(c.UserContext(), tenantID(c), id)
	if err != nil {
		return writeAppError(c, err)
	}
	return c.JSON(report.WithoutFormerTotal())
}

type updateBoardReportInput struct {
	Title                *string   `json:"title"`
	ExecutiveSummary     *string   `json:"executive_summary"`
	RiskCommentary       *string   `json:"risk_commentary"`
	ComplianceCommentary *string   `json:"compliance_commentary"`
	FinancialCommentary  *string   `json:"financial_commentary"`
	Recommendations      *[]string `json:"recommendations"`
}

// Update godoc — edits the narrative of a DRAFT report (approved reports are frozen).
func (h *BoardReportHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("reportId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid report id"})
	}
	input := new(updateBoardReportInput)
	if err := c.BodyParser(input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid input format"})
	}
	report, err := h.updateUC.Execute(c.UserContext(), tenantID(c), id, board.UpdateBoardReportInput{
		Title:                input.Title,
		ExecutiveSummary:     input.ExecutiveSummary,
		RiskCommentary:       input.RiskCommentary,
		ComplianceCommentary: input.ComplianceCommentary,
		FinancialCommentary:  input.FinancialCommentary,
		Recommendations:      input.Recommendations,
	})
	if err != nil {
		return writeAppError(c, err)
	}
	return c.JSON(report.WithoutFormerTotal())
}

// Approve godoc — endorses a draft (human-in-the-loop); records who and when.
func (h *BoardReportHandler) Approve(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("reportId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid report id"})
	}
	report, err := h.approveUC.Execute(c.UserContext(), tenantID(c), id, userID(c))
	if err != nil {
		return writeAppError(c, err)
	}
	return c.JSON(report.WithoutFormerTotal())
}

// Delete godoc — soft-deletes a board report scoped to the tenant.
func (h *BoardReportHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("reportId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid report id"})
	}
	if err := h.deleteUC.Execute(c.UserContext(), tenantID(c), id); err != nil {
		return writeAppError(c, err)
	}
	return c.SendStatus(204)
}

// DownloadPDF godoc — streams the board report as a polished PDF, reusing the
// pkg/report renderer. Tenant-scoped; the persisted snapshot makes it reproducible.
func (h *BoardReportHandler) DownloadPDF(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("reportId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid report id"})
	}
	br, err := h.getUC.Execute(c.UserContext(), tenantID(c), id)
	if err != nil {
		return writeAppError(c, err)
	}

	data := h.toReportData(c.UserContext(), br)
	pdf, err := report.RenderBoardPDF(data)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to render report"})
	}

	filename := boardReportFilename(br.Locale, br.PeriodLabel)
	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", fileupload.AttachmentHeader(filename))
	return c.Send(pdf)
}

// toReportData maps a persisted BoardReport into the render-ready shape, decoding
// the framework snapshot, wording the frozen exposure, and resolving author names.
func (h *BoardReportHandler) toReportData(ctx context.Context, br *domain.BoardReport) report.BoardReportData {
	var snapshot []board.FrameworkSnapshot
	if len(br.FrameworksSnapshot) > 0 {
		_ = json.Unmarshal(br.FrameworksSnapshot, &snapshot)
	}
	frameworks := make([]report.BoardFrameworkRow, 0, len(snapshot))
	for _, f := range snapshot {
		frameworks = append(frameworks, report.BoardFrameworkRow{
			Name:            f.Name,
			Version:         f.Version,
			PercentComplete: f.PercentComplete,
			Implemented:     f.Implemented,
			Applicable:      f.Applicable,
		})
	}

	var acceptSnap []board.AcceptanceSnapshot
	if len(br.AcceptancesSnapshot) > 0 {
		_ = json.Unmarshal(br.AcceptancesSnapshot, &acceptSnap)
	}
	acceptances := make([]report.BoardAcceptanceRow, 0, len(acceptSnap))
	for _, a := range acceptSnap {
		row := report.BoardAcceptanceRow{Title: a.Title, ExpiresAt: a.ExpiresAt}
		if id, err := uuid.Parse(a.ApprovedBy); err == nil {
			row.ApprovedBy = h.resolveUser(ctx, id)
		}
		acceptances = append(acceptances, row)
	}

	english := report.Locale(br.Locale) == report.LocaleEN
	exposure, frozen := frozenExposure(br)
	data := report.BoardReportData{
		Locale:                   report.Locale(br.Locale),
		OrganizationName:         br.OrganizationName,
		Title:                    br.Title,
		PeriodLabel:              br.PeriodLabel,
		GeneratedAt:              br.CreatedAt,
		GeneratedBy:              h.resolveUser(ctx, br.CreatedBy),
		GeneratedByModel:         br.GeneratedByModel,
		Status:                   string(br.Status),
		RisksCritical:            br.RisksCritical,
		RisksHigh:                br.RisksHigh,
		RisksMedium:              br.RisksMedium,
		RisksLow:                 br.RisksLow,
		RisksTotal:               br.RisksTotal,
		FinancialExposureLabel:   exposure.Label(english),
		FinancialExposureNote:    exposure.Coverage(english),
		FinancialMethod:          exposure.Method(english),
		OverallCompliancePercent: br.OverallCompliancePercent,
		Frameworks:               frameworks,
		Acceptances:              acceptances,
		ExecutiveSummary:         br.ExecutiveSummary,
		RiskCommentary:           br.RiskCommentary,
		ComplianceCommentary:     br.ComplianceCommentary,
		FinancialCommentary:      br.FinancialCommentary,
		Recommendations:          []string(br.Recommendations),
		ApprovedAt:               br.ApprovedAt,
	}
	if !frozen {
		data.FinancialExposureNote, data.FinancialMethod = legacyExposureNote(english)
	}
	// The name frozen at approval (#1876) is the record; a report approved
	// before that column existed resolves the id, as it always did.
	data.ApprovedBy = br.ApprovedByName
	if data.ApprovedBy == "" && br.ApprovedBy != nil {
		data.ApprovedBy = h.resolveUser(ctx, *br.ApprovedBy)
	}
	return data
}

// frozenExposure reads the exposure frozen in the report. ok is false for a
// report generated before the snapshot existed (ADR 0019).
func frozenExposure(br *domain.BoardReport) (e crq.Exposure, ok bool) {
	if br.FormerMethod() {
		return e, false
	}
	if err := json.Unmarshal(br.ExposureSnapshot, &e); err != nil {
		return crq.Exposure{}, false
	}
	return e, true
}

// legacyExposureNote explains why a report of the former method shows no total,
// and what an amount left in its text is worth. The text itself is not touched:
// an approved report is a signed document.
func legacyExposureNote(english bool) (note, method string) {
	if english {
		return "Amount withdrawn (former method)", "This report predates the current method. The total it was generated with came from a fixed value per criticality level, " +
			"not from losses entered by the organisation; amounts a reviewer added to the text are not covered by this note. Generate a new report for the current exposure."
	}
	return "Montant retiré (ancienne méthode)", "Ce rapport est antérieur à la méthode actuelle. Le total avec lequel il a été généré venait d'une valeur fixe par niveau de criticité, " +
		"pas de pertes saisies par l'organisation ; les montants ajoutés au texte par un relecteur ne sont pas visés par cette note. Générez un nouveau rapport pour connaître l'exposition actuelle."
}

// resolveUser best-effort resolves a user's display label; a missing user never
// fails PDF rendering.
func (h *BoardReportHandler) resolveUser(ctx context.Context, id uuid.UUID) string {
	if h.users == nil || id == uuid.Nil {
		return ""
	}
	u, err := h.users.GetByID(ctx, id)
	if err != nil || u == nil {
		return ""
	}
	if u.FullName != "" {
		return u.FullName
	}
	return u.Email
}

// boardReportFilename builds the PDF file name in the report's language from
// its period (#1876): "décembre 2026" in French gives
// rapport-conseil-decembre-2026.pdf, "December 2026" in English gives
// board-report-december-2026.pdf. Accented letters are transliterated, not
// dropped, so a period never loses a letter in the file a director receives.
func boardReportFilename(locale, period string) string {
	base := "rapport-conseil"
	if report.Locale(locale) == report.LocaleEN {
		base = "board-report"
	}
	if s := filenameSlug(period); s != "" {
		base += "-" + s
	}
	return base + ".pdf"
}

// filenameTranslit maps the Latin letters of French (and the other European
// languages a period label is written in) to ASCII.
var filenameTranslit = map[rune]string{
	'à': "a", 'á': "a", 'â': "a", 'ä': "a", 'ã': "a", 'å': "a",
	'ç': "c",
	'è': "e", 'é': "e", 'ê': "e", 'ë': "e",
	'ì': "i", 'í': "i", 'î': "i", 'ï': "i",
	'ñ': "n",
	'ò': "o", 'ó': "o", 'ô': "o", 'ö': "o", 'õ': "o",
	'ù': "u", 'ú': "u", 'û': "u", 'ü': "u",
	'ý': "y", 'ÿ': "y",
	'œ': "oe", 'æ': "ae", 'ß': "ss",
}

// filenameSlug lowercases s, transliterates accented letters and joins the
// remaining ASCII letters and digits with single dashes. Anything else is a
// separator, so the result is always safe in a Content-Disposition header.
func filenameSlug(s string) string {
	var b strings.Builder
	pendingDash := false
	for _, r := range strings.ToLower(s) {
		chunk := ""
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			chunk = string(r)
		default:
			chunk = filenameTranslit[r]
		}
		if chunk == "" {
			pendingDash = b.Len() > 0
			continue
		}
		if pendingDash {
			b.WriteByte('-')
			pendingDash = false
		}
		b.WriteString(chunk)
	}
	return b.String()
}
