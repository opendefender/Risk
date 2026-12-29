// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package main

import (
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
)

// findDemoAdmin returns the account DEMO_MODE seeds its fixtures for. No address
// is fixed any more (#1917): it is the user configured through
// INITIAL_ADMIN_EMAIL, or else the owner of the oldest organisation, which is
// the administrator the first boot or the setup page created. gorm.ErrRecordNotFound
// means no administrator exists yet.
//
// users and organizations carry no tenant_id; this runs once at boot, before any
// request, to pick whose tenant gets the fixtures.
func findDemoAdmin(db *gorm.DB, initialAdminEmail string) (*domain.User, error) {
	var admin domain.User
	if email := domain.NormaliseEmail(initialAdminEmail); email != "" {
		if err := db.Where("email = ?", email).First(&admin).Error; err != nil {
			return nil, err
		}
		return &admin, nil
	}
	// Fallback, and a heuristic: with no INITIAL_ADMIN_EMAIL the administrator is
	// the owner of the oldest organisation. That is the setup page's account on
	// an install that started empty, since sign-up is closed while the setup is
	// pending (auth.ReasonSetupPending), so no one can register before it. On an
	// install that already held other organisations it may name another owner:
	// set INITIAL_ADMIN_EMAIL to choose the tenant that receives the fixtures.
	err := db.Joins("JOIN organizations ON organizations.owner_id = users.id").
		Order("organizations.created_at ASC, organizations.id ASC").
		First(&admin).Error
	if err != nil {
		return nil, err
	}
	return &admin, nil
}
