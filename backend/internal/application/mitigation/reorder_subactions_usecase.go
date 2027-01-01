// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package mitigation

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
)

// ReorderSubActionsUseCase updates the order of subactions within a plan
type ReorderSubActionsUseCase struct {
	subactionRepo repository.MitigationSubActionRepository
}

func NewReorderSubActionsUseCase(subactionRepo repository.MitigationSubActionRepository) *ReorderSubActionsUseCase {
	return &ReorderSubActionsUseCase{subactionRepo: subactionRepo}
}

type ReorderSubActionItem struct {
	ID    uuid.UUID
	Order int
}

type ReorderSubActionsInput struct {
	TenantID   uuid.UUID
	PlanID     uuid.UUID
	SubActions []ReorderSubActionItem
}

// Execute reorders subactions
func (uc *ReorderSubActionsUseCase) Execute(input ReorderSubActionsInput) error {
	if input.TenantID == uuid.Nil {
		return fmt.Errorf("tenant_id is required")
	}
	if len(input.SubActions) == 0 {
		return fmt.Errorf("subactions list cannot be empty")
	}

	now := time.Now()

	// Every item is checked before any is written: a list holding a step of
	// another tenant or of another plan is refused whole, with no order changed.
	// The plan is the one the audit entry names (#1982).
	subactions := make([]*domain.MitigationSubAction, 0, len(input.SubActions))
	for _, item := range input.SubActions {
		subaction, _, err := uc.subactionRepo.GetByIDWithMitigation(input.TenantID.String(), item.ID)
		if err != nil {
			return fmt.Errorf("failed to get subaction %s: %w", item.ID, err)
		}

		if subaction.MitigationID != input.PlanID {
			return fmt.Errorf("subaction %s is not in the plan: %w", item.ID, domain.ErrNotFound)
		}

		subaction.Order = item.Order
		subaction.UpdatedAt = now
		subactions = append(subactions, subaction)
	}

	for _, subaction := range subactions {
		if err := uc.subactionRepo.Update(input.TenantID.String(), subaction); err != nil {
			return fmt.Errorf("failed to update subaction order: %w", err)
		}
	}

	return nil
}
