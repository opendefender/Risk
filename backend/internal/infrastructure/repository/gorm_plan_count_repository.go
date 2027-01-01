// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/domain/scoring"
)

// GormPlanCountRepository counts mitigation plans for the exposure score.
type GormPlanCountRepository struct {
	db *gorm.DB
}

// NewGormPlanCountRepository builds the repository.
func NewGormPlanCountRepository(db *gorm.DB) *GormPlanCountRepository {
	return &GormPlanCountRepository{db: db}
}

// CountPlansByRisk returns, per risk, how many plans are finished out of those
// not cancelled. Without riskIDs it covers the whole tenant.
//
// "Finished" is the rule the risk closure applies
// (domain.ComputeMitigationProgress at 100): every step done or, without any
// step, status DONE. It is read from the steps and not from the stored
// progress, as the closure does. mitigation_subactions has no tenant_id and is
// gated through its parent plan, which is filtered by tenant here.
//
// Both columns are nullable: a step with no value is open, and a plan with no
// status still counts in the total. Neither may lower the score.
func (r *GormPlanCountRepository) CountPlansByRisk(ctx context.Context, tenantID uuid.UUID, riskIDs ...uuid.UUID) (map[uuid.UUID]scoring.PlanCounts, error) {
	if tenantID == uuid.Nil {
		return nil, domain.NewUnauthorizedError("tenant required")
	}

	const step = "SELECT 1 FROM mitigation_subactions s WHERE s.mitigation_id = mitigations.id AND s.deleted_at IS NULL"
	q := r.db.WithContext(ctx).
		Model(&domain.Mitigation{}).
		Select(`risk_id, COUNT(*) AS total, SUM(CASE
			WHEN EXISTS (`+step+` AND s.completed IS NOT TRUE) THEN 0
			WHEN EXISTS (`+step+`) THEN 1
			WHEN status = ? THEN 1
			ELSE 0 END) AS finished`, domain.MitigationDone).
		Where("tenant_id = ? AND status IS DISTINCT FROM ?", tenantID, domain.MitigationCancelled)
	if len(riskIDs) > 0 {
		q = q.Where("risk_id IN ?", riskIDs)
	}

	var rows []struct {
		RiskID   uuid.UUID
		Total    int
		Finished int
	}
	if err := q.Group("risk_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]scoring.PlanCounts, len(rows))
	for _, row := range rows {
		out[row.RiskID] = scoring.PlanCounts{Finished: row.Finished, Total: row.Total}
	}
	return out, nil
}
