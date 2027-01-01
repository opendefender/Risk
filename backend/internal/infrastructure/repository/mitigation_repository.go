// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/opendefender/openrisk/internal/domain"
	"gorm.io/gorm"
)

// MitigationRepository defines repository pattern for mitigations
type MitigationRepository interface {
	// CRUD operations
	Create(ctx string, mitigation *domain.Mitigation) error

	// CreateWithSubActions inserts a plan and its whole checklist in ONE
	// transaction: either every row lands or none does. The plan insert and the
	// sub-action inserts are a multi-table write, so splitting them across two
	// repository calls leaves a committed plan with a truncated checklist when
	// the second insert fails (see #335).
	//
	// The transaction lives here, in the repository, because the application
	// layer may not import GORM and so cannot hold a transaction handle.
	CreateWithSubActions(ctx string, mitigation *domain.Mitigation, subActions []*domain.MitigationSubAction) error
	GetByID(ctx string, id uuid.UUID) (*domain.Mitigation, error)
	GetByIDWithSubActions(ctx string, id uuid.UUID) (*domain.Mitigation, error)
	List(ctx string, filters map[string]interface{}) ([]domain.Mitigation, error)
	Update(ctx string, mitigation *domain.Mitigation) error
	Delete(ctx string, id uuid.UUID) error

	// Risk-specific queries
	ListByRiskID(ctx string, riskID uuid.UUID) ([]domain.Mitigation, error)

	// Progress calculation
	RecalculateProgress(ctx string, mitigationID uuid.UUID) (int, error)
}

// GormMitigationRepository implements MitigationRepository using GORM
type GormMitigationRepository struct {
	db *gorm.DB
}

func NewGormMitigationRepository(db *gorm.DB) MitigationRepository {
	return &GormMitigationRepository{db: db}
}

// Create inserts a new mitigation
func (r *GormMitigationRepository) Create(tenantID string, mitigation *domain.Mitigation) error {
	if mitigation.TenantID == uuid.Nil {
		return errors.New("tenant_id is required")
	}
	tenantUUID, err := uuid.Parse(tenantID)
	if err != nil {
		return fmt.Errorf("invalid tenant_id: %w", err)
	}
	if mitigation.TenantID != tenantUUID {
		return fmt.Errorf("%w: mitigation tenant_id does not match the caller", domain.ErrForbidden)
	}

	return r.db.Transaction(func(tx *gorm.DB) error {
		// Same gate as CreateWithSubActions (GHSA-2w75-9qj8-fwwp).
		if err := requireRiskInTenant(tx, tenantUUID, mitigation.RiskID); err != nil {
			return err
		}
		if err := tx.Create(mitigation).Error; err != nil {
			return fmt.Errorf("failed to create mitigation: %w", err)
		}
		return nil
	})
}

// GetByID retrieves a mitigation by ID (with tenant isolation)
func (r *GormMitigationRepository) GetByID(tenantID string, id uuid.UUID) (*domain.Mitigation, error) {
	var mitigation domain.Mitigation

	tenantUUID, err := uuid.Parse(tenantID)
	if err != nil {
		return nil, fmt.Errorf("invalid tenant_id: %w", err)
	}

	result := r.db.Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantUUID, id).
		First(&mitigation)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get mitigation: %w", result.Error)
	}

	return &mitigation, nil
}

// GetByIDWithSubActions retrieves a mitigation with all its subactions
func (r *GormMitigationRepository) GetByIDWithSubActions(tenantID string, id uuid.UUID) (*domain.Mitigation, error) {
	var mitigation domain.Mitigation

	tenantUUID, err := uuid.Parse(tenantID)
	if err != nil {
		return nil, fmt.Errorf("invalid tenant_id: %w", err)
	}

	result := r.db.Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantUUID, id).
		Preload("SubActions", func(db *gorm.DB) *gorm.DB {
			// mitigation_subactions has no tenant_id column: it is gated through
			// its parent, which the Where above already pinned to this tenant.
			return db.Where("deleted_at IS NULL").Order("\"order\", created_at")
		}).
		// The plan is pinned to the tenant above, but its risk is a separate
		// row: scope it too, so a plan that points across tenants can never
		// carry the other tenant's risk back out (GHSA-2w75-9qj8-fwwp).
		Preload("Risk", "tenant_id = ?", tenantUUID).
		First(&mitigation)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get mitigation with subactions: %w", result.Error)
	}

	return &mitigation, nil
}

// List retrieves mitigations by filters (status, priority, etc.)
func (r *GormMitigationRepository) List(tenantID string, filters map[string]interface{}) ([]domain.Mitigation, error) {
	var mitigations []domain.Mitigation

	tenantUUID, err := uuid.Parse(tenantID)
	if err != nil {
		return nil, fmt.Errorf("invalid tenant_id: %w", err)
	}

	query := r.db.Where("tenant_id = ? AND deleted_at IS NULL", tenantUUID)

	// Apply filters
	if status, ok := filters["status"]; ok {
		// Chained onto query, which filters by tenant_id above.
		query = query.Where("status = ?", status)
	}
	if priority, ok := filters["priority"]; ok {
		// Chained onto query, which filters by tenant_id above.
		query = query.Where("priority = ?", priority)
	}
	if riskID, ok := filters["risk_id"]; ok {
		// Chained onto query, which filters by tenant_id above.
		query = query.Where("risk_id = ?", riskID)
	}
	// "Mes mitigations": any of the three accountability slots. The legacy jsonb
	// array is OR'd in so rows assigned before migration 0044 still answer.
	if user, ok := filters["involved_user"]; ok {
		// Chained onto query, which filters by tenant_id above.
		query = query.Where(
			"(owner_id = ? OR assignee_id = ? OR reviewer_id = ? OR assigned_to @> ?)",
			user, user, user, fmt.Sprintf(`["%v"]`, user),
		)
	}

	result := query.Order("created_at DESC").Find(&mitigations)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to list mitigations: %w", result.Error)
	}

	return mitigations, nil
}

// Update saves changes to a mitigation
func (r *GormMitigationRepository) Update(tenantID string, mitigation *domain.Mitigation) error {
	tenantUUID, err := uuid.Parse(tenantID)
	if err != nil {
		return fmt.Errorf("invalid tenant_id: %w", err)
	}

	return r.db.Transaction(func(tx *gorm.DB) error {
		// Before the write, so that the audit entry holds the status and the
		// progress the plan ends up with (#1982).
		if err := deriveProgress(tx, mitigation); err != nil {
			return err
		}

		// Verify ownership before updating
		result := tx.Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantUUID, mitigation.ID).
			Updates(mitigation)

		if result.Error != nil {
			return fmt.Errorf("failed to update mitigation: %w", result.Error)
		}

		if result.RowsAffected == 0 {
			return domain.ErrNotFound
		}

		// Updates(struct) skips zero fields, so a slot, a due date or a text the
		// caller cleared was kept (#1104). These columns are written as they stand,
		// nil included; the caller loaded the row, so an untouched one is
		// written back unchanged. The reminder stamps go with the due date:
		// clearing or moving it resets them.
		//
		// By table and not by model: the statement above already gave the audit
		// trail the whole edit, and an empty model would add a second
		// observation with an all-zero id (#1982).
		if err := tx.Table("mitigations").
			Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantUUID, mitigation.ID).
			Updates(map[string]interface{}{
				"description":              mitigation.Description,
				"cancel_reason":            mitigation.CancelReason,
				"progress":                 mitigation.Progress,
				"owner_id":                 mitigation.OwnerID,
				"assignee_id":              mitigation.AssigneeID,
				"reviewer_id":              mitigation.ReviewerID,
				"due_date":                 mitigation.DueDate,
				"reminder_d7_sent_at":      mitigation.ReminderD7SentAt,
				"reminder_d1_sent_at":      mitigation.ReminderD1SentAt,
				"reminder_overdue_sent_at": mitigation.ReminderOverdueSentAt,
			}).Error; err != nil {
			return fmt.Errorf("failed to update mitigation ownership: %w", err)
		}
		return nil
	})
}

// Delete soft-deletes a mitigation
func (r *GormMitigationRepository) Delete(tenantID string, id uuid.UUID) error {
	tenantUUID, err := uuid.Parse(tenantID)
	if err != nil {
		return fmt.Errorf("invalid tenant_id: %w", err)
	}

	result := r.db.Where("tenant_id = ? AND id = ?", tenantUUID, id).
		Delete(&domain.Mitigation{})

	if result.Error != nil {
		return fmt.Errorf("failed to delete mitigation: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}

	return nil
}

// ListByRiskID retrieves all mitigations for a specific risk
func (r *GormMitigationRepository) ListByRiskID(tenantID string, riskID uuid.UUID) ([]domain.Mitigation, error) {
	return r.List(tenantID, map[string]interface{}{"risk_id": riskID})
}

// deriveProgress sets the progress of a plan, and the status that follows from
// it, from its checklist. m was read under its tenant: mitigation_subactions has
// no tenant_id and is gated through that parent.
func deriveProgress(db *gorm.DB, m *domain.Mitigation) error {
	var total, completed int64
	if err := db.Model(&domain.MitigationSubAction{}).
		Where("mitigation_id = ? AND deleted_at IS NULL", m.ID).
		Count(&total).Error; err != nil {
		return fmt.Errorf("failed to count the steps: %w", err)
	}
	if total > 0 {
		if err := db.Model(&domain.MitigationSubAction{}).
			Where("mitigation_id = ? AND deleted_at IS NULL AND completed = ?", m.ID, true).
			Count(&completed).Error; err != nil {
			return fmt.Errorf("failed to count the finished steps: %w", err)
		}
	}
	m.Progress = domain.ComputeMitigationProgress(m.Status, int(total), int(completed))

	// Advance the status when the checklist says the work is done, so the board
	// column and the bar agree. The plan lands in REVIEW rather than DONE: a
	// human still signs it off, and the risk lifecycle's MITIGATED guard reads
	// the sub-actions directly either way.
	if total > 0 && m.Progress == 100 &&
		m.Status != domain.MitigationDone && m.Status != domain.MitigationCancelled {
		m.Status = domain.MitigationReview
	} else if total > 0 && m.Progress > 0 && m.Status == domain.MitigationPlanned {
		m.Status = domain.MitigationInProgress
	}
	return nil
}

// RecalculateProgress recomputes a plan's progress from its sub-actions and
// persists it. Only this and Update write `progress`, both through
// deriveProgress: no endpoint accepts the field, so the bar and the checklist
// cannot disagree.
//
// Previously this returned 0 for a plan with no sub-actions regardless of its
// status — which is exactly the reported "progression bloquée à 0 %": a plan
// somebody marked DONE still read 0 %. The rule now lives in
// domain.ComputeMitigationProgress, is pure, and is tested there.
//
// Tenant-scoped: the UPDATE carries tenant_id, so a mitigation id from another
// organisation touches no rows.
func (r *GormMitigationRepository) RecalculateProgress(tenantID string, mitigationID uuid.UUID) (int, error) {
	tenantUUID, err := uuid.Parse(tenantID)
	if err != nil {
		return 0, fmt.Errorf("invalid tenant_id: %w", err)
	}

	var m domain.Mitigation
	if err := r.db.
		Where("id = ? AND tenant_id = ? AND deleted_at IS NULL", mitigationID, tenantUUID).
		First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, domain.NewNotFoundError("mitigation", mitigationID)
		}
		return 0, err
	}

	from := m.Status
	if err := deriveProgress(r.db, &m); err != nil {
		return 0, err
	}
	updates := map[string]interface{}{"progress": m.Progress, "updated_at": time.Now()}
	// Only when it moves, and only from the status that was read: one decided in
	// the meantime is kept.
	if m.Status != from {
		updates["status"] = gorm.Expr("CASE WHEN status = ? THEN ? ELSE status END", from, m.Status)
	}

	// By table and not by model: progress is derived from the edit being
	// journaled, and an empty model reaches the trail with an all-zero id (#1982).
	if err := r.db.Table("mitigations").
		Where("id = ? AND tenant_id = ? AND deleted_at IS NULL", mitigationID, tenantUUID).
		Updates(updates).Error; err != nil {
		return 0, err
	}

	return m.Progress, nil
}
