// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package board

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/domain"
)

// =============================================================================
// Get / List
// =============================================================================

type GetBoardReportUseCase struct{ repo domain.BoardReportRepository }

func NewGetBoardReportUseCase(repo domain.BoardReportRepository) *GetBoardReportUseCase {
	return &GetBoardReportUseCase{repo: repo}
}

func (uc *GetBoardReportUseCase) Execute(ctx context.Context, tenantID, id uuid.UUID) (*domain.BoardReport, error) {
	report, err := uc.repo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if report == nil {
		return nil, domain.NewNotFoundError("board_report", id)
	}
	return report, nil
}

type ListBoardReportsUseCase struct{ repo domain.BoardReportRepository }

func NewListBoardReportsUseCase(repo domain.BoardReportRepository) *ListBoardReportsUseCase {
	return &ListBoardReportsUseCase{repo: repo}
}

func (uc *ListBoardReportsUseCase) Execute(ctx context.Context, tenantID uuid.UUID) ([]domain.BoardReport, error) {
	return uc.repo.List(ctx, tenantID)
}

// =============================================================================
// Update (narrative edits — draft only)
// =============================================================================

type UpdateBoardReportInput struct {
	Title                *string
	ExecutiveSummary     *string
	RiskCommentary       *string
	ComplianceCommentary *string
	FinancialCommentary  *string
	Recommendations      *[]string
}

type UpdateBoardReportUseCase struct{ repo domain.BoardReportRepository }

func NewUpdateBoardReportUseCase(repo domain.BoardReportRepository) *UpdateBoardReportUseCase {
	return &UpdateBoardReportUseCase{repo: repo}
}

// Execute applies partial narrative edits. Only DRAFT reports are editable — an
// approved report is frozen so the diffused version stays authoritative.
func (uc *UpdateBoardReportUseCase) Execute(ctx context.Context, tenantID, id uuid.UUID, in UpdateBoardReportInput) (*domain.BoardReport, error) {
	report, err := uc.repo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if report == nil {
		return nil, domain.NewNotFoundError("board_report", id)
	}
	if report.Status == domain.BoardReportApproved {
		return nil, domain.NewValidationError("an approved report cannot be edited")
	}

	if in.Title != nil {
		report.Title = *in.Title
	}
	if in.ExecutiveSummary != nil {
		report.ExecutiveSummary = *in.ExecutiveSummary
	}
	if in.RiskCommentary != nil {
		report.RiskCommentary = *in.RiskCommentary
	}
	if in.ComplianceCommentary != nil {
		report.ComplianceCommentary = *in.ComplianceCommentary
	}
	if in.FinancialCommentary != nil {
		report.FinancialCommentary = *in.FinancialCommentary
	}
	if in.Recommendations != nil {
		report.Recommendations = *in.Recommendations
	}

	if err := uc.repo.Update(ctx, report); err != nil {
		return nil, err
	}
	return report, nil
}

// =============================================================================
// Approve (human-in-the-loop endorsement)
// =============================================================================

type ApproveBoardReportUseCase struct {
	repo  domain.BoardReportRepository
	users UserLookup
	now   func() time.Time
}

// NewApproveBoardReportUseCase wires the approval. users resolves the
// approver's display name, frozen on the report (#1876); nil leaves the name
// empty and the renderer falls back to resolving ApprovedBy.
func NewApproveBoardReportUseCase(repo domain.BoardReportRepository, users UserLookup) *ApproveBoardReportUseCase {
	return &ApproveBoardReportUseCase{repo: repo, users: users, now: time.Now}
}

// Execute marks a draft report approved, recording who approved it, under
// which name, and when. Approving an already-approved report is idempotent: it
// returns the report unchanged, first approver and date kept.
//
// The route's reports:board:approve guard answers 403 to a member without the
// right; this use case refuses a caller with no tenant or no user before it
// reads anything, so no path reaches the repository anonymously.
func (uc *ApproveBoardReportUseCase) Execute(ctx context.Context, tenantID, id, approvedBy uuid.UUID) (*domain.BoardReport, error) {
	if tenantID == uuid.Nil || approvedBy == uuid.Nil {
		return nil, domain.NewUnauthorizedError("board report approval requires an authenticated member of the tenant")
	}
	report, err := uc.repo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	if report == nil {
		return nil, domain.NewNotFoundError("board_report", id)
	}
	if report.Status == domain.BoardReportApproved {
		return report, nil
	}
	if report.FormerMethod() {
		return nil, domain.NewValidationError("this draft was generated with fixed values per criticality: generate a new report, then approve it")
	}

	now := uc.now()
	report.Status = domain.BoardReportApproved
	report.ApprovedBy = &approvedBy
	report.ApprovedAt = &now
	report.ApprovedByName = uc.approverName(ctx, approvedBy)

	if err := uc.repo.Update(ctx, report); err != nil {
		// Another approval landed between the read and the write: the stored
		// approver is the record, so answer with it, as a second approval does.
		if errors.Is(err, domain.ErrConflict) {
			if current, rerr := uc.repo.GetByID(ctx, id, tenantID); rerr == nil && current != nil &&
				current.Status == domain.BoardReportApproved {
				return current, nil
			}
		}
		return nil, err
	}
	return report, nil
}

// approverName is the approver's full name, else their email. The id is the
// caller's own, taken from a request the tenant guard already admitted, so the
// lookup reads the caller's row only. A failed lookup never blocks approval:
// the id and date are the record, the name is how a director reads it.
func (uc *ApproveBoardReportUseCase) approverName(ctx context.Context, id uuid.UUID) string {
	if uc.users == nil {
		return ""
	}
	u, err := uc.users.GetByID(ctx, id)
	if err != nil {
		// No name, no PII in the log: the id and date still record the approval.
		log.Printf("board report approval: approver name lookup failed: %v", err)
		return ""
	}
	if u == nil {
		return ""
	}
	if u.FullName != "" {
		return u.FullName
	}
	return u.Email
}

// =============================================================================
// Delete
// =============================================================================

type DeleteBoardReportUseCase struct{ repo domain.BoardReportRepository }

func NewDeleteBoardReportUseCase(repo domain.BoardReportRepository) *DeleteBoardReportUseCase {
	return &DeleteBoardReportUseCase{repo: repo}
}

func (uc *DeleteBoardReportUseCase) Execute(ctx context.Context, tenantID, id uuid.UUID) error {
	return uc.repo.Delete(ctx, id, tenantID)
}
