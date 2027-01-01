// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
)

// CreateDefaultWorkflows gives a new organization the workflow it needs to accept
// a risk (#1985). Call it in the transaction that creates the organization.
func CreateDefaultWorkflows(tx *gorm.DB, tenantID uuid.UUID) error {
	w := domain.DefaultAcceptanceWorkflow(tenantID)
	w.ID = uuid.New()
	if err := tx.Create(w).Error; err != nil {
		return fmt.Errorf("create default workflow: %w", err)
	}
	return nil
}
