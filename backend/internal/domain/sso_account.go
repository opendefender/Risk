// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

import "github.com/google/uuid"

// SSOAccount is a new account that signs in through an identity provider, with
// everything that has to be written together (#1165).
type SSOAccount struct {
	User   *User
	Member *OrganizationMember
	Link   *OAuthProvider
	// Invitation is consumed in the same transaction. Nil when the account comes
	// from an operator-allowed domain.
	Invitation *Invitation
}

// Validate refuses an account whose rows disagree about who it is, which
// organisation it joins, or how it signs in. An account signs in with a password
// or with a provider, never both (#1150).
func (a *SSOAccount) Validate() error {
	switch {
	case a == nil || a.User == nil || a.Member == nil || a.Link == nil:
		return NewValidationError("an SSO account needs a user, a membership and a provider link")
	case a.User.Password != "":
		return NewValidationError("an SSO account has no password")
	case a.Link.Provider == "" || a.Link.ProviderUserID == "":
		return NewValidationError("provider identity is incomplete")
	case a.User.ID == uuid.Nil || a.Member.UserID != a.User.ID || a.Link.UserID != a.User.ID:
		return NewValidationError("the membership and the provider link must belong to the new user")
	case a.Member.OrganizationID == uuid.Nil || a.Link.TenantID != a.Member.OrganizationID:
		return NewValidationError("the membership and the provider link must share one organisation")
	case a.Invitation != nil && a.Invitation.OrganizationID != a.Member.OrganizationID:
		return NewValidationError("the invitation belongs to another organisation")
	}
	return nil
}
