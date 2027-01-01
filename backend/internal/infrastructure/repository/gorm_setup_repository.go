// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
)

// DefaultAdminFullName and DefaultAdminOrganizationName are what the boot seed
// uses when INITIAL_ADMIN_NAME and INITIAL_ADMIN_ORG are unset.
const (
	DefaultAdminFullName         = "System Administrator"
	DefaultAdminOrganizationName = "OpenDefender"
)

// setupLockKey is the Postgres advisory-lock key that serialises first-
// administrator setups ("OR17" "1917").
const setupLockKey int64 = 0x4f52_1917

// CreateInitialAdmin writes the administrator, their organisation, the default
// organisation pointer and the root membership inside the caller's transaction.
// It is the single place that knows what a first administrator is, so the boot
// seed (INITIAL_ADMIN_EMAIL) and the setup page (#1917) cannot drift.
//
// No legacy role row: the `roles` table belongs to domain.RoleEnhanced and has
// no `permissions` column, so inserting a domain.Role there always failed. The
// administrator's authority comes from the root membership.
//
// users and organizations carry no tenant_id: this runs only while users is
// empty, and writes the very first tenant.
func CreateInitialAdmin(tx *gorm.DB, in domain.InitialAdmin) (*domain.User, *domain.Organization, error) {
	orgName := strings.TrimSpace(in.OrganizationName)
	if orgName == "" {
		orgName = DefaultAdminOrganizationName
	}
	fullName := strings.TrimSpace(in.FullName)
	if fullName == "" {
		fullName = DefaultAdminFullName
	}

	admin := &domain.User{
		ID:       uuid.New(),
		Email:    in.Email,
		Username: "admin",
		Password: in.PasswordHash,
		FullName: fullName,
		IsActive: true,
	}
	if err := tx.Create(admin).Error; err != nil {
		return nil, nil, fmt.Errorf("create admin user: %w", err)
	}

	// The multi-tenant LoginUseCase requires a default organization and a
	// membership to authenticate (application/auth/login.go). Mirror what
	// registration does so the administrator can sign in.
	org := &domain.Organization{
		ID:       uuid.New(),
		Name:     orgName,
		Slug:     organizationSlug(orgName),
		OwnerID:  admin.ID,
		IsActive: true,
	}
	if err := tx.Create(org).Error; err != nil {
		return nil, nil, fmt.Errorf("create default organization: %w", err)
	}
	if err := tx.Model(admin).Update("default_org_id", org.ID).Error; err != nil {
		return nil, nil, fmt.Errorf("set default organization: %w", err)
	}
	if err := tx.Create(&domain.OrganizationMember{
		ID:             uuid.New(),
		OrganizationID: org.ID,
		UserID:         admin.ID,
		Role:           domain.RoleRoot,
		IsActive:       true,
		JoinedAt:       time.Now(),
	}).Error; err != nil {
		return nil, nil, fmt.Errorf("create membership: %w", err)
	}
	if err := CreateDefaultWorkflows(tx, org.ID); err != nil {
		return nil, nil, err
	}
	return admin, org, nil
}

// organizationSlug derives the slug the way registration does: lower case,
// trimmed, spaces to dashes.
func organizationSlug(name string) string {
	slug := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(name)), " ", "-")
	if slug == "" {
		return "organisation"
	}
	return slug
}

// GormSetupRepository backs the setup page.
type GormSetupRepository struct {
	db           *gorm.DB
	registration *GormRegistrationRepository
}

func NewGormSetupRepository(db *gorm.DB) *GormSetupRepository {
	return &GormSetupRepository{db: db, registration: NewGormRegistrationRepository(db)}
}

// HasUsers reports whether any user exists. users has no tenant_id: an account
// is global, and this is the question "is the install still empty".
func (r *GormSetupRepository) HasUsers(ctx context.Context) (bool, error) {
	var ids []uuid.UUID
	if err := r.db.WithContext(ctx).Model(&domain.User{}).Limit(1).Pluck("id", &ids).Error; err != nil {
		return false, fmt.Errorf("check for users: %w", err)
	}
	return len(ids) > 0, nil
}

// CompleteSetup creates the first administrator, only if users is still empty
// when the transaction holds the lock. On Postgres a transaction-scoped advisory
// lock serialises concurrent setups: the second one waits, then sees the first
// one's user and gets domain.ErrConflict. Elsewhere (sqlite in tests) the
// database serialises writers itself.
//
// Besides the three rows of the boot seed it writes the RBAC mirror (tenants and
// user_tenants), as registration does: unlike the boot seed this runs after
// SeedRBAC, so nothing would repair them until the next boot (#1518).
func (r *GormSetupRepository) CompleteSetup(ctx context.Context, in domain.InitialAdmin) (*domain.User, *domain.Organization, error) {
	var (
		admin *domain.User
		org   *domain.Organization
	)
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", setupLockKey).Error; err != nil {
				return fmt.Errorf("lock setup: %w", err)
			}
		}
		var existing []uuid.UUID
		if err := tx.Model(&domain.User{}).Limit(1).Pluck("id", &existing).Error; err != nil {
			return fmt.Errorf("recheck users: %w", err)
		}
		if len(existing) > 0 {
			return domain.ErrConflict
		}

		var err error
		if admin, org, err = CreateInitialAdmin(tx, in); err != nil {
			return err
		}
		return r.registration.writeRBACMirror(tx, org, admin)
	})
	if err != nil {
		return nil, nil, err
	}
	return admin, org, nil
}
