// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/tenantguard"
)

// newSSOAccountDB gives the four tables an SSO account touches, empty, in the
// throwaway schema of rtSchema. It skips when DATABASE_URL is unset.
func newSSOAccountDB(t *testing.T) *gorm.DB {
	t.Helper()
	db := rtSchema(t)
	for _, table := range []string{"users", "organization_members", "user_oauth_providers", "invitations"} {
		// Copied from the real tables, so their constraints and indexes apply.
		require.NoError(t, db.Exec("CREATE TABLE "+table+" (LIKE public."+table+" INCLUDING ALL)").Error)
	}
	return db
}

func ssoAccount(orgID uuid.UUID, email, subject string, inv *domain.Invitation) *domain.SSOAccount {
	now := time.Now()
	user := &domain.User{ID: uuid.New(), Email: email, Username: email, FullName: "Ada", DefaultOrgID: &orgID, IsActive: true}
	if inv != nil {
		inv.AcceptedAt, inv.AcceptedByID = &now, &user.ID
	}
	return &domain.SSOAccount{
		User: user,
		Member: &domain.OrganizationMember{ID: uuid.New(), OrganizationID: orgID, UserID: user.ID,
			Role: domain.RoleUser, Status: domain.MembershipActive, IsActive: true, JoinedAt: now},
		Link:       &domain.OAuthProvider{ID: uuid.New(), UserID: user.ID, TenantID: orgID, Provider: "google", ProviderUserID: subject, Email: email},
		Invitation: inv,
	}
}

// ssoCounts reads how many users, memberships and links exist in all.
func ssoCounts(t *testing.T, db *gorm.DB) [3]int64 {
	t.Helper()
	var n [3]int64
	for i, model := range []any{&domain.User{}, &domain.OrganizationMember{}, &domain.OAuthProvider{}} {
		require.NoError(t, tenantguard.CrossTenant(db, "test: count every row").Model(model).Count(&n[i]).Error)
	}
	return n
}

func seedInvitation(t *testing.T, db *gorm.DB, orgID uuid.UUID, email string) *domain.Invitation {
	t.Helper()
	inv, _, err := domain.NewInvitation(orgID, uuid.New(), email, domain.RoleUser, "", time.Now())
	require.NoError(t, err)
	require.NoError(t, db.Create(inv).Error)
	return inv
}

func TestCreateSSOAccount_Success_Postgres(t *testing.T) {
	db := newSSOAccountDB(t)
	repo, orgID := NewGormOAuthLinkRepository(db), uuid.New()
	inv := seedInvitation(t, db, orgID, "ada@acme.com")

	a := ssoAccount(orgID, "ada@acme.com", "sub-1", inv)
	require.NoError(t, repo.CreateSSOAccount(context.Background(), a))

	link, err := repo.FindByProviderSubject(context.Background(), "google", "sub-1")
	require.NoError(t, err)
	require.Equal(t, a.User.ID, link.UserID)
	require.Equal(t, orgID, link.TenantID)
	stored, err := NewGormMembershipRepository(db).GetInvitation(context.Background(), orgID, inv.ID)
	require.NoError(t, err)
	require.Equal(t, domain.InvitationAccepted, stored.Status)
	require.Equal(t, a.User.ID, *stored.AcceptedByID)
}

// Whatever fails, nothing is left behind, and the invitation stays usable.
func TestCreateSSOAccount_RollsBackWhole_Postgres(t *testing.T) {
	db := newSSOAccountDB(t)
	repo, orgID := NewGormOAuthLinkRepository(db), uuid.New()
	ctx := context.Background()
	first := ssoAccount(orgID, "first@acme.com", "sub-1", nil)
	require.NoError(t, repo.CreateSSOAccount(ctx, first))

	inv := seedInvitation(t, db, orgID, "ada@acme.com")
	badMember := ssoAccount(orgID, "ada@acme.com", "sub-2", inv)
	badMember.Member.ID = first.Member.ID // the third write fails, after two succeeded

	for name, a := range map[string]*domain.SSOAccount{
		"membership insert fails": badMember,
		"subject already linked":  ssoAccount(orgID, "ada@acme.com", "sub-1", inv),
		"address already taken":   ssoAccount(orgID, "first@acme.com", "sub-3", inv),
	} {
		t.Run(name, func(t *testing.T) {
			require.ErrorIs(t, repo.CreateSSOAccount(ctx, a), domain.ErrConflict)
			require.Equal(t, [3]int64{1, 1, 1}, ssoCounts(t, db))
			stored, err := NewGormMembershipRepository(db).GetInvitation(ctx, orgID, inv.ID)
			require.NoError(t, err)
			require.Equal(t, domain.InvitationPending, stored.Status)
		})
	}
}

// Two callbacks racing on one invitation create one account.
func TestCreateSSOAccount_InvitationIsConsumedOnce_Postgres(t *testing.T) {
	db := newSSOAccountDB(t)
	repo, orgID := NewGormOAuthLinkRepository(db), uuid.New()
	inv := seedInvitation(t, db, orgID, "ada@acme.com")

	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := range errs {
		cp := *inv
		a := ssoAccount(orgID, []string{"ada@acme.com", "ada2@acme.com"}[i], []string{"sub-1", "sub-2"}[i], &cp)
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = repo.CreateSSOAccount(context.Background(), a)
		}()
	}
	wg.Wait()

	if errs[0] == nil {
		errs[0], errs[1] = errs[1], errs[0]
	}
	require.ErrorIs(t, errs[0], domain.ErrConflict)
	require.NoError(t, errs[1])
	require.Equal(t, [3]int64{1, 1, 1}, ssoCounts(t, db))
}

// An invitation of another organisation cannot be spent on this one.
func TestCreateSSOAccount_CrossTenantInvitation_Postgres(t *testing.T) {
	db := newSSOAccountDB(t)
	inv := seedInvitation(t, db, uuid.New(), "ada@acme.com")
	err := NewGormOAuthLinkRepository(db).CreateSSOAccount(context.Background(), ssoAccount(uuid.New(), "ada@acme.com", "sub-1", inv))
	require.ErrorIs(t, err, domain.ErrValidation)
	require.Equal(t, [3]int64{}, ssoCounts(t, db))
}

// One provider identity presented at once with several addresses opens one account.
func TestCreateSSOAccount_OneIdentityOneAccountUnderRace_Postgres(t *testing.T) {
	db := newSSOAccountDB(t)
	repo, orgID := NewGormOAuthLinkRepository(db), uuid.New()

	errs := make([]error, 8)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = repo.CreateSSOAccount(context.Background(), ssoAccount(orgID, fmt.Sprintf("a%d@acme.com", i), "same-subject", nil))
		}()
	}
	wg.Wait()

	created := 0
	for _, err := range errs {
		if err == nil {
			created++
			continue
		}
		require.ErrorIs(t, err, domain.ErrConflict)
	}
	require.Equal(t, 1, created)
	require.Equal(t, [3]int64{1, 1, 1}, ssoCounts(t, db))
}
