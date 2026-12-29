// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package membership

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	appauth "github.com/opendefender/openrisk/internal/application/auth"
	"github.com/opendefender/openrisk/internal/domain"
	ent "github.com/opendefender/openrisk/pkg/entitlements"
)

// fakeSSOStore records the accounts it is asked to write.
type fakeSSOStore struct {
	linked   *domain.OAuthProvider
	accounts []*domain.SSOAccount
}

func (f *fakeSSOStore) FindByProviderSubject(context.Context, string, string) (*domain.OAuthProvider, error) {
	return f.linked, nil
}

func (f *fakeSSOStore) CreateSSOAccount(_ context.Context, a *domain.SSOAccount) error {
	if err := a.Validate(); err != nil {
		return err
	}
	f.accounts = append(f.accounts, a)
	return nil
}

type ssoAudit struct{ events []domain.AuditEvent }

func (a *ssoAudit) Record(_ context.Context, ev domain.AuditEvent) { a.events = append(a.events, ev) }

type ssoOrgs struct{ org *domain.Organization }

func (o ssoOrgs) GetByID(_ context.Context, id uuid.UUID) (*domain.Organization, error) {
	if o.org != nil && o.org.ID == id {
		return o.org, nil
	}
	return nil, nil
}

func (o ssoOrgs) GetBySlug(_ context.Context, slug string) (*domain.Organization, error) {
	if o.org != nil && o.org.Slug == slug {
		return o.org, nil
	}
	return nil, nil
}

type fullSeats struct{}

func (fullSeats) Capacity(context.Context, uuid.UUID, ent.LimitKey) (bool, int, int, ent.Plan, error) {
	return false, 2, 2, ent.PlanFree, nil
}

type ssoHarness struct {
	svc   *Service
	repo  *fakeRepo
	users *fakeUsers
	store *fakeSSOStore
	audit *ssoAudit
	org   *domain.Organization
}

func newSSOHarness() *ssoHarness {
	h := &ssoHarness{
		repo: &fakeRepo{}, users: newFakeUsers(), store: &fakeSSOStore{}, audit: &ssoAudit{},
		org: &domain.Organization{ID: uuid.New(), Slug: "acme", Name: "Acme", IsActive: true},
	}
	h.svc = NewService(h.repo, h.users).WithSSOAccounts(h.store).WithAudit(h.audit).WithOrganizations(ssoOrgs{h.org})
	return h
}

func (h *ssoHarness) invite(t *testing.T, email string) (*domain.Invitation, string) {
	t.Helper()
	inv, token, err := domain.NewInvitation(h.org.ID, uuid.New(), email, domain.RoleAdmin, "", time.Now())
	require.NoError(t, err)
	h.repo.invitations = append(h.repo.invitations, inv)
	return inv, token
}

func ssoIdentity(email string) appauth.OAuthIdentity {
	return appauth.OAuthIdentity{Provider: "google", Subject: "sub-1", Email: email, EmailVerified: true, FullName: "Ada"}
}

func TestAcceptInvitationWithIdentity_Success(t *testing.T) {
	h := newSSOHarness()
	inv, token := h.invite(t, "ada@acme.com")

	user, err := h.svc.AcceptInvitationWithIdentity(context.Background(), token, ssoIdentity(" Ada@ACME.com "))

	require.NoError(t, err)
	require.Len(t, h.store.accounts, 1)
	a := h.store.accounts[0]
	require.Equal(t, user.ID, a.User.ID)
	require.Equal(t, "ada@acme.com", a.User.Email)
	require.Empty(t, a.User.Password)
	require.Equal(t, h.org.ID, a.Member.OrganizationID)
	require.Equal(t, domain.RoleAdmin, a.Member.Role, "the role comes from the invitation")
	require.Equal(t, "sub-1", a.Link.ProviderUserID)
	require.Equal(t, inv.ID, a.Invitation.ID)
	require.Equal(t, user.ID, *a.Invitation.AcceptedByID)
	require.Len(t, h.audit.events, 1)
	require.Equal(t, h.org.ID, h.audit.events[0].TenantID)
}

func TestAcceptInvitationWithIdentity_NotFound(t *testing.T) {
	h := newSSOHarness()
	expired, expiredToken := h.invite(t, "ada@acme.com")
	expired.ExpiresAt = time.Now().Add(-time.Minute)
	revoked, revokedToken := h.invite(t, "ada@acme.com")
	revoked.Status = domain.InvitationRevoked
	used, usedToken := h.invite(t, "ada@acme.com")
	used.Status = domain.InvitationAccepted

	for name, tc := range map[string]struct {
		token  string
		status int
	}{
		"unknown": {"no-such-token", 404}, "empty": {"", 404},
		"expired": {expiredToken, 410}, "revoked": {revokedToken, 410}, "used": {usedToken, 410},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := h.svc.AcceptInvitationWithIdentity(context.Background(), tc.token, ssoIdentity("ada@acme.com"))
			require.Equal(t, tc.status, domain.HTTPStatusFromError(err))
			// The same refusal as on the password path.
			_, pwErr := h.svc.AcceptInvitation(context.Background(), AcceptInput{Token: tc.token})
			require.Equal(t, pwErr.Error(), err.Error())
		})
	}
	require.Empty(t, h.store.accounts)
}

func TestAcceptInvitationWithIdentity_Unauthorized(t *testing.T) {
	unverified := ssoIdentity("ada@acme.com")
	unverified.EmailVerified = false

	for name, tc := range map[string]struct {
		identity appauth.OAuthIdentity
		setup    func(*ssoHarness)
		want     error
	}{
		"another address":       {ssoIdentity("eve@acme.com"), nil, ErrInvitationIdentityMismatch},
		"unverified address":    {unverified, nil, appauth.ErrOAuthEmailUnverified},
		"no address":            {ssoIdentity(""), nil, appauth.ErrOAuthNoEmail},
		"account exists":        {ssoIdentity("ada@acme.com"), func(h *ssoHarness) { h.users.add(&domain.User{ID: uuid.New(), Email: "ada@acme.com", Password: "x"}) }, ErrInvitationAccountExists},
		"identity already used": {ssoIdentity("ada@acme.com"), func(h *ssoHarness) { h.store.linked = &domain.OAuthProvider{ID: uuid.New()} }, ErrProviderIdentityInUse},
	} {
		t.Run(name, func(t *testing.T) {
			h := newSSOHarness()
			inv, token := h.invite(t, "ada@acme.com")
			if tc.setup != nil {
				tc.setup(h)
			}
			_, err := h.svc.AcceptInvitationWithIdentity(context.Background(), token, tc.identity)
			require.ErrorIs(t, err, tc.want)
			require.Empty(t, h.store.accounts)
			require.Empty(t, h.audit.events)
			require.Equal(t, domain.InvitationPending, inv.Status, "a refused acceptance leaves the invitation usable")
		})
	}
}

func TestNewDomainProvisioner_Configuration(t *testing.T) {
	h := newSSOHarness()
	orgs := ssoOrgs{h.org}
	ctx := context.Background()

	for _, unset := range []string{"", " , "} {
		p, err := NewDomainProvisioner(ctx, h.svc, orgs, unset, "acme")
		require.NoError(t, err)
		require.Nil(t, p, "no allowed domain means no provisioner")
	}
	for name, tc := range map[string][2]string{
		"missing organisation": {"acme.com", ""},
		"unknown organisation": {"acme.com", "nope"},
		"wildcard":             {"*.acme.com", "acme"},
		"address":              {"ada@acme.com", "acme"},
		"bare label":           {"com", "acme"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := NewDomainProvisioner(ctx, h.svc, orgs, tc[0], tc[1])
			require.Error(t, err)
		})
	}
	h.org.IsActive = false
	_, err := NewDomainProvisioner(ctx, h.svc, orgs, "acme.com", "acme")
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func newProvisioner(t *testing.T, h *ssoHarness) *DomainProvisioner {
	t.Helper()
	p, err := NewDomainProvisioner(context.Background(), h.svc, ssoOrgs{h.org}, "Acme.com, acme.fr", "acme")
	require.NoError(t, err)
	return p
}

func TestProvisionFromOAuth_Success(t *testing.T) {
	h := newSSOHarness()
	user, err := newProvisioner(t, h).ProvisionFromOAuth(context.Background(), ssoIdentity("Ada@acme.fr"))

	require.NoError(t, err)
	require.Len(t, h.store.accounts, 1)
	a := h.store.accounts[0]
	require.Empty(t, user.Password)
	require.Equal(t, h.org.ID, a.Member.OrganizationID)
	require.Equal(t, domain.RoleUser, a.Member.Role)
	require.Empty(t, a.Member.EffectivePermissions(), "least privilege: nothing until an administrator grants it")
	require.Nil(t, a.Invitation)
	require.Len(t, h.audit.events, 1)
}

func TestProvisionFromOAuth_NotFound(t *testing.T) {
	h := newSSOHarness()
	p := newProvisioner(t, h)
	h.org.IsActive = false // closed after the boot
	_, err := p.ProvisionFromOAuth(context.Background(), ssoIdentity("ada@acme.com"))
	require.ErrorIs(t, err, appauth.ErrOAuthNoAccount)
	require.Empty(t, h.store.accounts)
}

func TestProvisionFromOAuth_Unauthorized(t *testing.T) {
	h := newSSOHarness()
	p := newProvisioner(t, h)
	for _, email := range []string{"eve@evil.com", "eve@sub.acme.com", "eve@notacme.com", "acme.com", "eve@acme.com@evil.com"} {
		_, err := p.ProvisionFromOAuth(context.Background(), ssoIdentity(email))
		require.ErrorIs(t, err, appauth.ErrOAuthNoAccount, email)
	}
	unverified := ssoIdentity("ada@acme.com")
	unverified.EmailVerified = false
	_, err := p.ProvisionFromOAuth(context.Background(), unverified)
	require.ErrorIs(t, err, appauth.ErrOAuthEmailUnverified)

	h.svc.WithSeatQuota(fullSeats{})
	_, err = p.ProvisionFromOAuth(context.Background(), ssoIdentity("ada@acme.com"))
	var limit *domain.LimitReachedError
	require.ErrorAs(t, err, &limit)
	require.Empty(t, h.store.accounts)
}
