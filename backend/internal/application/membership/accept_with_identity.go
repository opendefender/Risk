// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package membership

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	appauth "github.com/opendefender/openrisk/internal/application/auth"
	"github.com/opendefender/openrisk/internal/domain"
)

// SSOAccountStore creates accounts that sign in through an identity provider.
type SSOAccountStore interface {
	// FindByProviderSubject returns (nil, nil) when the identity opens no account.
	FindByProviderSubject(ctx context.Context, provider, subject string) (*domain.OAuthProvider, error)
	// CreateSSOAccount writes the account in one transaction.
	CreateSSOAccount(ctx context.Context, account *domain.SSOAccount) error
}

// WithSSOAccounts lets invitations be accepted, and allowed-domain accounts be
// created, through an identity provider. Without it both are refused.
func (s *Service) WithSSOAccounts(store SSOAccountStore) *Service { s.sso = store; return s }

// Refusals of an acceptance through a provider. The callback turns each into its
// own sentence on the invitation screen.
var (
	// ErrInvitationIdentityMismatch: the provider vouches for another address than
	// the invited one.
	ErrInvitationIdentityMismatch = &domain.AppError{
		Err:     domain.ErrForbidden,
		Message: "this invitation was issued to another address",
		Code:    http.StatusForbidden,
	}
	// ErrInvitationAccountExists: the invited address already has an account, which
	// must sign in before it can take the seat.
	ErrInvitationAccountExists = &domain.AppError{
		Err:     domain.ErrUnauthorized,
		Message: "an account already exists for this address: sign in to accept this invitation",
		Code:    http.StatusUnauthorized,
	}
	// ErrProviderIdentityInUse: this provider identity already opens another account.
	ErrProviderIdentityInUse = &domain.AppError{
		Err:     domain.ErrConflict,
		Message: "this provider identity already signs in to another account",
		Code:    http.StatusConflict,
	}
)

// AcceptInvitationWithIdentity redeems an invitation with a provider identity
// instead of a password (#1165).
//
// The invitation is the authorisation and names the organisation and the role;
// the provider proves the person holds the invited address. Both are required: a
// forwarded link is useless to somebody else, and a verified address alone joins
// nothing.
//
// Only a new account is created here. An address that already has one is sent to
// sign in, exactly as on the password path: attaching a seat before that account
// has passed its own sign-in, second factor included, would skip it.
func (s *Service) AcceptInvitationWithIdentity(ctx context.Context, token string, identity appauth.OAuthIdentity) (*domain.User, error) {
	if s.sso == nil {
		return nil, domain.NewInternalError("SSO account creation is unavailable")
	}
	inv, err := s.resolveUsableToken(ctx, token)
	if err != nil {
		return nil, err
	}
	email, err := verifiedEmail(identity)
	if err != nil {
		return nil, err
	}
	if email != domain.NormaliseEmail(inv.Email) {
		return nil, ErrInvitationIdentityMismatch
	}

	existing, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("membership.AcceptInvitationWithIdentity: %w", err)
	}
	if existing != nil {
		return nil, ErrInvitationAccountExists
	}

	now := s.clock()
	account, err := s.newSSOAccount(ctx, identity, email, inv.OrganizationID, inv.Role, now)
	if err != nil {
		return nil, err
	}
	account.Member.BusinessRole = inv.BusinessRole
	account.Member.InvitedByID = &inv.InvitedByID
	inv.AcceptedAt = &now
	inv.AcceptedByID = &account.User.ID
	account.Invitation = inv

	if err := s.sso.CreateSSOAccount(ctx, account); err != nil {
		return nil, fmt.Errorf("membership.AcceptInvitationWithIdentity: %w", err)
	}

	s.record(ctx, inv.OrganizationID, account.User.ID, domain.AuditActionCreate, "organization_member", account.Member.ID.String(),
		fmt.Sprintf("%s accepted the invitation with %s and joined as %s", inv.Email, identity.Provider, inv.Role), nil,
		domain.JSONMap{"email": inv.Email, "role": string(inv.Role), "invitation_id": inv.ID.String(), "provider": identity.Provider})
	s.completeOnboarding(ctx, inv.OrganizationID, account.User.ID)
	return account.User, nil
}

// verifiedEmail returns the address the provider vouches for, normalised.
func verifiedEmail(identity appauth.OAuthIdentity) (string, error) {
	if identity.Provider == "" || identity.Subject == "" {
		return "", domain.NewValidationError("provider identity is incomplete")
	}
	email := domain.NormaliseEmail(identity.Email)
	if email == "" {
		return "", appauth.ErrOAuthNoEmail
	}
	if !identity.EmailVerified {
		return "", appauth.ErrOAuthEmailUnverified
	}
	return email, nil
}

// newSSOAccount builds the rows of a passwordless account in one organisation.
func (s *Service) newSSOAccount(ctx context.Context, identity appauth.OAuthIdentity, email string, orgID uuid.UUID, role domain.MemberRole, now time.Time) (*domain.SSOAccount, error) {
	link, err := s.sso.FindByProviderSubject(ctx, identity.Provider, identity.Subject)
	if err != nil {
		return nil, fmt.Errorf("look up provider link: %w", err)
	}
	if link != nil {
		return nil, ErrProviderIdentityInUse
	}
	username, err := s.uniqueUsername(ctx, email)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(identity.FullName)
	if name == "" {
		name = strings.Split(email, "@")[0]
	}
	if r := []rune(name); len(r) > 200 {
		name = string(r[:200])
	}

	user := &domain.User{
		ID: uuid.New(), Email: email, Username: username, FullName: name,
		DefaultOrgID: &orgID, IsActive: true, CreatedAt: now, UpdatedAt: now,
	}
	return &domain.SSOAccount{
		User: user,
		Member: &domain.OrganizationMember{
			ID: uuid.New(), OrganizationID: orgID, UserID: user.ID, Role: role,
			Status: domain.MembershipActive, IsActive: true,
			JoinedAt: now, CreatedAt: now, UpdatedAt: now,
		},
		Link: &domain.OAuthProvider{
			ID: uuid.New(), UserID: user.ID, TenantID: orgID,
			Provider: identity.Provider, ProviderUserID: identity.Subject, Email: email,
			LastLoginAt: &now, LinkedAt: now, UpdatedAt: now,
		},
	}, nil
}
