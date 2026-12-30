// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/registrationdb"
)

func TestGormSetupRepository_CompleteSetup_ConflictWhenAUserExists(t *testing.T) {
	db, _ := registrationdb.Open(t, true)
	repo := NewGormSetupRepository(db)
	ctx := context.Background()

	has, err := repo.HasUsers(ctx)
	require.NoError(t, err)
	assert.False(t, has)

	_, _, err = repo.CompleteSetup(ctx, domain.InitialAdmin{Email: "a@acme.test", PasswordHash: "h", OrganizationName: "Acme"})
	require.NoError(t, err)
	has, err = repo.HasUsers(ctx)
	require.NoError(t, err)
	assert.True(t, has)

	_, _, err = repo.CompleteSetup(ctx, domain.InitialAdmin{Email: "b@acme.test", PasswordHash: "h", OrganizationName: "Beta"})
	assert.ErrorIs(t, err, domain.ErrConflict)

	var orgs int64
	require.NoError(t, db.Model(&domain.Organization{}).Count(&orgs).Error)
	assert.EqualValues(t, 1, orgs, "the loser wrote nothing")
}

func TestGormSetupRepository_CompleteSetup_RollsBackWithoutTheAdminRole(t *testing.T) {
	db, _ := registrationdb.Open(t, false)
	_, _, err := NewGormSetupRepository(db).CompleteSetup(context.Background(),
		domain.InitialAdmin{Email: "a@acme.test", PasswordHash: "h", OrganizationName: "Acme"})
	require.ErrorIs(t, err, domain.ErrNotFound)

	for _, m := range []any{&domain.User{}, &domain.Organization{}, &domain.OrganizationMember{}, &domain.Tenant{}} {
		var n int64
		require.NoError(t, db.Unscoped().Model(m).Count(&n).Error)
		assert.Zero(t, n, "%T", m)
	}
}

func TestCreateInitialAdmin_DefaultsAndSlug(t *testing.T) {
	db, _ := registrationdb.Open(t, true)
	user, org, err := CreateInitialAdmin(db, domain.InitialAdmin{Email: "a@acme.test", PasswordHash: "h"})
	require.NoError(t, err)
	assert.Equal(t, DefaultAdminFullName, user.FullName)
	assert.Equal(t, DefaultAdminOrganizationName, org.Name)
	assert.Equal(t, "opendefender", org.Slug)
}
