// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package membership

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"

	appauth "github.com/opendefender/openrisk/internal/application/auth"
	"github.com/opendefender/openrisk/internal/domain"
)

// OrganizationBySlug finds the organisation the operator named.
type OrganizationBySlug interface {
	GetBySlug(ctx context.Context, slug string) (*domain.Organization, error)
}

// DomainProvisioner gives an account to a first-time SSO identity whose verified
// address is on a domain the operator allowed (#1165). It implements
// appauth.UserProvisioner.
type DomainProvisioner struct {
	svc     *Service
	orgID   uuid.UUID
	domains map[string]struct{}
}

// emailDomainPattern is a DNS name with at least one dot: no wildcard, no "@".
var emailDomainPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

// NewDomainProvisioner reads OAUTH2_ALLOWED_DOMAINS and
// OAUTH2_DEFAULT_ORGANIZATION. It returns (nil, nil) when no domain is allowed,
// the default: unknown identities stay refused.
//
// Every error is a configuration mistake and must stop the boot. Starting anyway
// would leave the operator believing a door is open, or open onto an
// organisation they did not choose.
func NewDomainProvisioner(ctx context.Context, svc *Service, orgs OrganizationBySlug, allowedDomains, orgSlug string) (*DomainProvisioner, error) {
	domains := map[string]struct{}{}
	for _, raw := range strings.Split(allowedDomains, ",") {
		d := strings.ToLower(strings.TrimSpace(raw))
		if d == "" {
			continue
		}
		if !emailDomainPattern.MatchString(d) {
			return nil, domain.NewValidationError(fmt.Sprintf("OAUTH2_ALLOWED_DOMAINS: %q is not a domain name (expected acme.com)", d))
		}
		domains[d] = struct{}{}
	}
	if len(domains) == 0 {
		return nil, nil
	}

	slug := strings.TrimSpace(orgSlug)
	if slug == "" {
		return nil, domain.NewValidationError("OAUTH2_ALLOWED_DOMAINS is set: OAUTH2_DEFAULT_ORGANIZATION must name the organisation these accounts join, by its slug")
	}
	org, err := orgs.GetBySlug(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("OAUTH2_DEFAULT_ORGANIZATION: %w", err)
	}
	if org == nil || !org.IsActive {
		return nil, &domain.AppError{
			Err:     domain.ErrNotFound,
			Message: fmt.Sprintf("OAUTH2_DEFAULT_ORGANIZATION: no active organisation has the slug %q", slug),
		}
	}
	return &DomainProvisioner{svc: svc, orgID: org.ID, domains: domains}, nil
}

// ProvisionFromOAuth creates the account, its membership and its link in one
// transaction.
//
// The role is the least one: a plain member with no business role, so no
// permission until an administrator grants one. The domain match is exact: a
// subdomain is another domain.
func (p *DomainProvisioner) ProvisionFromOAuth(ctx context.Context, identity appauth.OAuthIdentity) (*domain.User, error) {
	s := p.svc
	if s.sso == nil {
		return nil, domain.NewInternalError("SSO account creation is unavailable")
	}
	email, err := verifiedEmail(identity)
	if err != nil {
		return nil, err
	}
	if _, ok := p.domains[email[strings.LastIndex(email, "@")+1:]]; !ok || !strings.Contains(email, "@") {
		return nil, appauth.ErrOAuthNoAccount
	}

	// The organisation was checked at boot; it may have been closed since.
	if s.orgs != nil {
		org, err := s.orgs.GetByID(ctx, p.orgID)
		if err != nil {
			return nil, fmt.Errorf("membership.ProvisionFromOAuth: %w", err)
		}
		if org == nil || !org.IsActive {
			return nil, appauth.ErrOAuthNoAccount
		}
	}
	// No route gate caps this path, so the seat is counted here (D-078).
	if err := s.ensureSeat(ctx, p.orgID); err != nil {
		return nil, err
	}

	account, err := s.newSSOAccount(ctx, identity, email, p.orgID, domain.RoleUser, s.clock())
	if err != nil {
		return nil, err
	}
	if err := s.sso.CreateSSOAccount(ctx, account); err != nil {
		return nil, fmt.Errorf("membership.ProvisionFromOAuth: %w", err)
	}

	s.record(ctx, p.orgID, account.User.ID, domain.AuditActionCreate, "organization_member", account.Member.ID.String(),
		fmt.Sprintf("%s joined as %s at first sign-in with %s (allowed domain)", email, domain.RoleUser, identity.Provider), nil,
		domain.JSONMap{"email": email, "role": string(domain.RoleUser), "provider": identity.Provider})
	s.completeOnboarding(ctx, p.orgID, account.User.ID)
	return account.User, nil
}
