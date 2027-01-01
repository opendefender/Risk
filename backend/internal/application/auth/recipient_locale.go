// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth

import (
	"context"

	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/domain"
)

// localeReader is implemented by the user repository: the user's locale, else
// the organisation's default.
type localeReader interface {
	EffectiveLocale(ctx context.Context, tenantID, userID uuid.UUID) (string, error)
}

// ownerLocale is the language an account e-mail addressed to user is written
// in: theirs, else their organisation's default, else fallback.
func ownerLocale(ctx context.Context, users any, user *domain.User, fallback string) string {
	locale := user.Locale
	if locale == "" && user.DefaultOrgID != nil {
		if r, ok := users.(localeReader); ok {
			// A failed read only costs the preference, never the alert.
			if l, err := r.EffectiveLocale(ctx, *user.DefaultOrgID, user.ID); err == nil {
				locale = l
			}
		}
	}
	if locale == "" {
		locale = fallback
	}
	return normaliseLocale(locale)
}
