// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// BoardReportStatus is the human-in-the-loop lifecycle of a board report.
type BoardReportStatus string

const (
	// BoardReportDraft is a freshly generated report: fully editable, not yet
	// endorsed. Generation always produces a draft.
	BoardReportDraft BoardReportStatus = "draft"
	// BoardReportApproved is a report a human has validated. Approved reports are
	// frozen (no further narrative edits) so the diffused version is authoritative.
	BoardReportApproved BoardReportStatus = "approved"
)

// BoardReport is a tenant-scoped, monthly board-of-directors report. It snapshots
// the risk/compliance posture at generation time (so the PDF is reproducible even
// as the underlying data moves) plus an editable, non-technical narrative written
// by an Advisor (Claude when configured, otherwise a deterministic template).
//
// The flow is generate (draft) → edit → approve, all tenant-scoped.
type BoardReport struct {
	ID       uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	TenantID uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`

	Title            string            `gorm:"size:255;not null;default:''" json:"title"`
	OrganizationName string            `gorm:"size:255;not null;default:''" json:"organization_name"` // snapshot at generation time
	PeriodLabel      string            `gorm:"size:100;not null;default:''" json:"period_label"`      // e.g. "Juillet 2026"
	Locale           string            `gorm:"size:5;not null;default:'fr'" json:"locale"`            // fr | en
	Status           BoardReportStatus `gorm:"type:varchar(20);not null;default:'draft';index" json:"status"`

	// --- Posture snapshot (frozen at generation time) ---
	RisksCritical int `gorm:"not null;default:0" json:"risks_critical"`
	RisksHigh     int `gorm:"not null;default:0" json:"risks_high"`
	RisksMedium   int `gorm:"not null;default:0" json:"risks_medium"`
	RisksLow      int `gorm:"not null;default:0" json:"risks_low"`
	RisksTotal    int `gorm:"not null;default:0" json:"risks_total"`
	// FinancialExposureFCFA is the total in the storage currency, 0 when nothing
	// is quantified. Readers use ExposureSnapshot, which also says so.
	FinancialExposureFCFA    int64   `gorm:"not null;default:0" json:"financial_exposure_fcfa"`
	OverallCompliancePercent float64 `gorm:"type:numeric(5,2);not null;default:0" json:"overall_compliance_percent"`
	// ExposureSnapshot is the frozen crq.Exposure: amount in the organisation's
	// currency, risks quantified out of the total, rate, its date and source.
	// Null on a report generated before ADR 0019, whose FCFA total came from a
	// fixed value per criticality and is no longer shown.
	ExposureSnapshot datatypes.JSON `gorm:"type:jsonb" json:"exposure_snapshot"`
	// FrameworksSnapshot is a JSON array of the per-framework advancement at
	// generation time (name, version, percent, counts) — rendered in the PDF table.
	FrameworksSnapshot datatypes.JSON `gorm:"type:jsonb" json:"frameworks_snapshot"`
	// AcceptancesSnapshot lists the residual-risk acceptances ending within
	// the board horizon at generation time (#811): the board sees which
	// accepted risks come back to it, and when.
	AcceptancesSnapshot datatypes.JSON `gorm:"type:jsonb" json:"acceptances_snapshot"`

	// --- Narrative (editable while draft) ---
	ExecutiveSummary     string         `gorm:"type:text" json:"executive_summary"`
	RiskCommentary       string         `gorm:"type:text" json:"risk_commentary"`
	ComplianceCommentary string         `gorm:"type:text" json:"compliance_commentary"`
	FinancialCommentary  string         `gorm:"type:text" json:"financial_commentary"`
	Recommendations      pq.StringArray `gorm:"type:text[];default:'{}'" json:"recommendations"`

	// GeneratedByModel records provenance: "claude-opus-4-8" when the LLM wrote it,
	// or "template" when the deterministic fallback did.
	GeneratedByModel string `gorm:"size:50;not null;default:''" json:"generated_by_model"`

	// --- Audit ---
	CreatedBy  uuid.UUID  `gorm:"type:uuid;index" json:"created_by"`
	ApprovedBy *uuid.UUID `gorm:"type:uuid" json:"approved_by"`
	// ApprovedByName is the approver's display name, frozen at approval time
	// (#1876) like OrganizationName is at generation: the PDF handed to the
	// board keeps naming who endorsed it even if that account later leaves
	// the organization. Empty on reports approved before the column existed;
	// the renderer then falls back to resolving ApprovedBy.
	ApprovedByName string     `gorm:"size:255;not null;default:''" json:"approved_by_name"`
	ApprovedAt     *time.Time `json:"approved_at"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName overrides the default GORM table name.
func (BoardReport) TableName() string { return "board_reports" }

// BoardReportRepository is the port for board-report persistence. Every method is
// tenant-scoped: a tenant only ever sees or mutates its own reports.
//
// ABSOLUTE RULE: filter by tenant_id in the repository, never in the handler.
type BoardReportRepository interface {
	// Create persists a new (draft) report. report.TenantID MUST be set.
	Create(ctx context.Context, report *BoardReport) error
	// GetByID returns a report scoped to a tenant, or (nil, nil) if not found or
	// owned by another tenant.
	GetByID(ctx context.Context, id, tenantID uuid.UUID) (*BoardReport, error)
	// List returns a tenant's reports, most recent first.
	List(ctx context.Context, tenantID uuid.UUID) ([]BoardReport, error)
	// Update saves narrative/status changes of a DRAFT. MUST filter by
	// tenant_id AND id, and write only while the stored status is draft: a
	// report already approved answers ErrConflict and is left unchanged.
	Update(ctx context.Context, report *BoardReport) error
	// Delete soft-deletes a report scoped to a tenant.
	Delete(ctx context.Context, id, tenantID uuid.UUID) error
}

// FormerMethod reports whether the report predates ADR 0019: its total, and the
// amounts its text was generated with, came from a fixed value per criticality.
func (r *BoardReport) FormerMethod() bool {
	return len(r.ExposureSnapshot) == 0 || string(r.ExposureSnapshot) == "null"
}

// WithoutFormerTotal is the report as it may be read: a total of the former
// method is an amount nobody entered, so it is left out. The stored row keeps it.
func (r *BoardReport) WithoutFormerTotal() *BoardReport {
	if r == nil || !r.FormerMethod() {
		return r
	}
	shown := *r
	shown.FinancialExposureFCFA = 0
	return &shown
}
