// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

func TestContactsByIDs_LocaleFallsBackToTheOrganisation(t *testing.T) {
	db, err := testdb.Open(t, sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec(`CREATE TABLE users (id text PRIMARY KEY, email text, locale text, deleted_at datetime)`).Error)
	require.NoError(t, db.Exec(`CREATE TABLE organizations (id text PRIMARY KEY, settings text, deleted_at datetime)`).Error)
	tenant, other, own, inherits := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO users (id, email, locale) VALUES (?, 'a@x.example', 'fr'), (?, 'b@x.example', '')`, own, inherits).Error)
	require.NoError(t, db.Exec(`INSERT INTO organizations (id, settings) VALUES (?, ?), (?, ?)`,
		tenant, []byte(`{"default_locale":"en"}`), other, []byte(`{"default_locale":"fr"}`)).Error)
	repo := repository.NewGormUserRepository(db)
	ctx := context.Background()

	got, err := repo.ContactsByIDs(ctx, tenant, []uuid.UUID{own, inherits, uuid.New()})
	require.NoError(t, err)
	assert.Equal(t, map[uuid.UUID]repository.Contact{
		own:      {Email: "a@x.example", Locale: "fr"},
		inherits: {Email: "b@x.example", Locale: "en"},
	}, got, "an unknown id is absent")

	locale, err := repo.EffectiveLocale(ctx, uuid.Nil, inherits)
	require.NoError(t, err)
	assert.Empty(t, locale, "no tenant, no organisation default")
}
