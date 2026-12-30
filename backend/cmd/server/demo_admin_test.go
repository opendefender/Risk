// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package main

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/registrationdb"
)

func addOwner(t *testing.T, db *gorm.DB, email string, createdAt time.Time) *domain.User {
	t.Helper()
	u := &domain.User{ID: uuid.New(), Email: email, Username: email, IsActive: true}
	require.NoError(t, db.Create(u).Error)
	require.NoError(t, db.Create(&domain.Organization{ID: uuid.New(), Name: email, Slug: email, OwnerID: u.ID, CreatedAt: createdAt}).Error)
	return u
}

func TestFindDemoAdmin_Success(t *testing.T) {
	db, _ := registrationdb.Open(t, false)
	first := addOwner(t, db, "first@acme.test", time.Now().Add(-time.Hour))
	configured := addOwner(t, db, "configured@acme.test", time.Now())

	got, err := findDemoAdmin(db, "")
	require.NoError(t, err)
	assert.Equal(t, first.ID, got.ID, "without INITIAL_ADMIN_EMAIL the owner of the oldest organisation")

	got, err = findDemoAdmin(db, " Configured@Acme.TEST ")
	require.NoError(t, err)
	assert.Equal(t, configured.ID, got.ID, "the configured address wins, normalised")
}

func TestFindDemoAdmin_NotFound(t *testing.T) {
	db, _ := registrationdb.Open(t, false)

	_, err := findDemoAdmin(db, "")
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound, "no administrator yet")
	_, err = findDemoAdmin(db, "nobody@acme.test")
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}
