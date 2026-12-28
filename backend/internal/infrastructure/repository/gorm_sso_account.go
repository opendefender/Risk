// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/tenantguard"
)

// CreateSSOAccount writes an account that signs in through a provider: the user,
// its membership, its provider link and, when it comes from an invitation, the
// consumption of that invitation (#1165). All of it commits, or none of it does.
//
// The tenant is the membership's organisation, which the use case read from the
// invitation or from the operator's configuration, never from the caller. The
// link carries the same tenant.
func (r *GormOAuthLinkRepository) CreateSSOAccount(ctx context.Context, a *domain.SSOAccount) error {
	if err := a.Validate(); err != nil {
		return err
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if a.Invitation != nil {
			if err := consumeInvitation(tx, a.Invitation); err != nil {
				return err
			}
		}

		// One provider identity opens one account. No unique index says so yet, so
		// two sign-ins of one identity wait for each other here.
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))",
				"sso_identity:"+a.Link.Provider+":"+a.Link.ProviderUserID).Error; err != nil {
				return fmt.Errorf("lock provider identity: %w", err)
			}
		}
		var linked int64
		if err := tenantguard.CrossTenant(tx, "SSO account creation: a provider subject is unique across organisations; no session yet").
			Model(&domain.OAuthProvider{}).
			Where("provider = ? AND provider_user_id = ?", a.Link.Provider, a.Link.ProviderUserID).
			Count(&linked).Error; err != nil {
			return fmt.Errorf("check provider link: %w", err)
		}
		if linked > 0 {
			return domain.NewConflictError("provider identity", "provider_user_id")
		}

		if err := tx.Create(a.User).Error; err != nil {
			if isUniqueViolation(err) {
				return domain.NewConflictError("user", "email")
			}
			return fmt.Errorf("create user: %w", err)
		}
		if err := tx.Create(a.Member).Error; err != nil {
			if isUniqueViolation(err) {
				return domain.NewConflictError("member", "user_id")
			}
			return fmt.Errorf("create membership: %w", err)
		}
		if err := tx.Create(a.Link).Error; err != nil {
			return fmt.Errorf("create provider link: %w", err)
		}
		return nil
	})
}
