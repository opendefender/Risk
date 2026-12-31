// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/domain"
)

// Contact is what is needed to write to a person.
type Contact struct {
	Email string
	// Locale is the effective one, as the interface resolves it
	// (application/profile): the user's own, else the organisation's
	// default_locale, else empty.
	Locale string
}

// ContactsByIDs resolves the recipients of a notice of tenantID in one query on
// users, plus one on the organisation when somebody has no locale of their own.
// The caller passes ids it already resolved as recipients of this tenant.
func (r *GormUserRepository) ContactsByIDs(ctx context.Context, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]Contact, error) {
	out := make(map[uuid.UUID]Contact, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	var rows []struct {
		ID     uuid.UUID
		Email  string
		Locale string
	}
	// tenant: users are global rows with no tenant column; the ids are the
	// notice's own recipients, and only the address and the locale are read.
	if err := r.db.WithContext(ctx).Model(&domain.User{}).
		Select("id", "email", "locale").Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	inherit := false
	for _, row := range rows {
		out[row.ID] = Contact{Email: row.Email, Locale: row.Locale}
		inherit = inherit || row.Locale == ""
	}
	if !inherit || tenantID == uuid.Nil {
		return out, nil
	}
	var orgs []domain.Organization
	// A failed read only costs the default: the addresses are still good.
	if err := r.db.WithContext(ctx).Select("id", "settings").Where("id = ?", tenantID).Limit(1).Find(&orgs).Error; err != nil || len(orgs) == 0 {
		return out, nil
	}
	fallback, _ := orgs[0].GetSettings()[domain.OrgSettingDefaultLocale].(string)
	for id, c := range out {
		if c.Locale == "" {
			c.Locale = fallback
			out[id] = c
		}
	}
	return out, nil
}

// EffectiveLocale is the locale one recipient of tenantID reads, or empty when
// neither they nor their organisation chose one.
func (r *GormUserRepository) EffectiveLocale(ctx context.Context, tenantID, userID uuid.UUID) (string, error) {
	contacts, err := r.ContactsByIDs(ctx, tenantID, []uuid.UUID{userID})
	if err != nil {
		return "", err
	}
	return contacts[userID].Locale, nil
}
