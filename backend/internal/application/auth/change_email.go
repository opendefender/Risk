// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	coreauth "github.com/opendefender/openrisk/internal/auth"
	"github.com/opendefender/openrisk/internal/domain"
)

// Account email change (#1916, D-171). The signed-in user re-proves their
// password, a link goes to the NEW address, the old address is told, and the
// address only moves when the link is confirmed. users has no tenant_id: the
// flow acts on the caller's own account, keyed by user id, never by tenant.

// Stable machine-readable reasons the client switches on.
const (
	ReasonInvalidEmail = "invalid_email"
	ReasonSameEmail    = "same_email"
	ReasonEmailTaken   = "email_taken"
	ReasonRateLimited  = "rate_limited"
	ReasonInvalidToken = "invalid_token"
)

// EmailChangeRepository persists email-change requests.
type EmailChangeRepository interface {
	// Reserve records a request against the user's hourly budget, atomically:
	// in one transaction it locks the user row, counts the requests since
	// `since`, and when fewer than max exist inserts the token. With
	// replacePending it first spends the user's earlier unused tokens. It
	// reports false, writing nothing, when the budget is spent. A refused
	// attempt is recorded as an already-spent token, so it counts too.
	Reserve(ctx context.Context, token *domain.EmailChangeToken, max int, since time.Time, replacePending bool) (bool, error)
	// SpendPendingForUser spends every unused token of a user. Called when the
	// password changes: a link requested with the old credentials must not
	// outlive them.
	SpendPendingForUser(ctx context.Context, userID uuid.UUID) error
	// FindByTokenHash returns the request in any state, or (nil, nil).
	FindByTokenHash(ctx context.Context, tokenHash string) (*domain.EmailChangeToken, error)
	// Apply claims the token (conditional update), re-checks the address is free,
	// updates users.email and writes the audit entry in ONE transaction. It
	// returns the address the account held before.
	Apply(ctx context.Context, in domain.EmailChangeApplication) (domain.EmailChangeOutcome, string, error)
}

// EmailChangeMailer delivers the three messages of the flow.
type EmailChangeMailer interface {
	// SendEmailChangeLink goes to the NEW address, with the confirmation link.
	SendEmailChangeLink(ctx context.Context, to, fullName, link, locale string) error
	// SendEmailChangeRequested goes to the CURRENT address, new one masked, with
	// the link to reset the password (which cancels the change).
	SendEmailChangeRequested(ctx context.Context, to, fullName, maskedNewEmail, resetURL, locale string) error
	// SendEmailChanged goes to the OLD address once the change is done.
	SendEmailChanged(ctx context.Context, to, fullName, maskedNewEmail, locale string) error
}

func emailInvalidError() *domain.AppError {
	e := domain.NewValidationError("invalid email address")
	e.Reason = ReasonInvalidEmail
	return e
}

func emailSameError() *domain.AppError {
	e := domain.NewValidationError("the new address is the current one")
	e.Reason = ReasonSameEmail
	return e
}

func emailTakenError() *domain.AppError {
	e := domain.NewConflictError("email", "email")
	e.Reason = ReasonEmailTaken
	return e
}

func invalidEmailChangeTokenError() *domain.AppError {
	e := domain.NewValidationError("invalid or expired email change token")
	e.Reason = ReasonInvalidToken
	return e
}

// PendingEmailChangeCanceller spends a user's pending email changes. The
// password reset and the in-session password change call it: whoever held the
// old credentials must not be able to confirm a change they requested with them.
type PendingEmailChangeCanceller interface {
	SpendPendingForUser(ctx context.Context, userID uuid.UUID) error
}

// ---------------------------------------------------------------------------
// Request
// ---------------------------------------------------------------------------

// RequestEmailChangeInput is the request. UserID comes from the session.
type RequestEmailChangeInput struct {
	UserID          uuid.UUID
	NewEmail        string
	CurrentPassword string
	Locale          string
	IP              string
	UserAgent       string
	// BaseURL is the SPA origin the link points at.
	BaseURL string
}

// RequestEmailChangeUseCase starts an email change for the signed-in user.
type RequestEmailChangeUseCase struct {
	users  ResetUserRepository
	tokens EmailChangeRepository
	hasher PasswordHasher
	mailer EmailChangeMailer
}

// NewRequestEmailChangeUseCase wires the request side. mailer may be nil.
func NewRequestEmailChangeUseCase(users ResetUserRepository, tokens EmailChangeRepository, hasher PasswordHasher, mailer EmailChangeMailer) *RequestEmailChangeUseCase {
	return &RequestEmailChangeUseCase{users: users, tokens: tokens, hasher: hasher, mailer: mailer}
}

// Execute checks the caller, then records the request and sends both mails.
//
// The password is checked before anything else is revealed or written, so a
// wrong password sends no mail and burns no request of the hourly budget. Every
// attempt that gets past it counts against the cap of five per hour, refused
// ones included, and the count and the insert are one locked transaction.
func (uc *RequestEmailChangeUseCase) Execute(ctx context.Context, in RequestEmailChangeInput) error {
	if in.UserID == uuid.Nil {
		return domain.NewUnauthorizedError("authentication required")
	}
	user, err := uc.users.GetByID(ctx, in.UserID)
	if err != nil {
		return fmt.Errorf("auth.RequestEmailChange: %w", err)
	}
	if user == nil || !user.IsActive {
		return domain.NewNotFoundError("user", in.UserID)
	}
	if user.Password == "" {
		return ErrNoLocalPassword
	}
	if in.CurrentPassword == "" || !uc.hasher.Verify(user.Password, in.CurrentPassword) {
		return ErrCurrentPasswordIncorrect
	}

	newEmail := domain.NormaliseEmail(in.NewEmail)
	if !domain.ValidEmailAddress(newEmail) {
		return emailInvalidError()
	}
	if newEmail == domain.NormaliseEmail(user.Email) {
		return emailSameError()
	}

	// An address held by another account is refused (D-073, D-171: sign-up
	// already discloses registered addresses, and the caller is authenticated and
	// has just re-proved their password).
	taken := false
	if holder, err := uc.users.GetByEmail(ctx, newEmail); err != nil {
		return fmt.Errorf("auth.RequestEmailChange: lookup: %w", err)
	} else if holder != nil && holder.ID != user.ID {
		taken = true
	}

	secret, err := generateResetSecret()
	if err != nil {
		return fmt.Errorf("auth.RequestEmailChange: secret: %w", err)
	}
	now := time.Now()
	record := &domain.EmailChangeToken{
		UserID:           user.ID,
		NewEmail:         newEmail,
		TokenHash:        domain.HashResetToken(secret),
		ExpiresAt:        now.Add(domain.EmailChangeTTL),
		RequestIP:        truncate(in.IP, 64),
		RequestUserAgent: truncate(in.UserAgent, 512),
	}
	if taken {
		// Kept only so the attempt counts against the hourly cap whatever the
		// outcome: spent at birth, so no link can ever confirm it, and it must not
		// cancel a valid pending link of the user.
		record.UsedAt = &now
		record.ExpiresAt = now
	}
	ok, err := uc.tokens.Reserve(ctx, record, domain.EmailChangeMaxPerHour, now.Add(-domain.EmailChangeWindow), !taken)
	if err != nil {
		return fmt.Errorf("auth.RequestEmailChange: reserve: %w", err)
	}
	if !ok {
		e := domain.NewRateLimitError("too many email change requests", domain.EmailChangeWindow)
		e.Reason = ReasonRateLimited
		return e
	}
	if taken {
		return emailTakenError()
	}

	if uc.mailer != nil {
		locale := normaliseLocale(in.Locale)
		link := fmt.Sprintf("%s/confirm-email?token=%s", trimTrailingSlash(in.BaseURL), secret)
		// Best-effort: the request is recorded; a mail failure is not the caller's.
		_ = uc.mailer.SendEmailChangeLink(ctx, newEmail, user.FullName, link, locale)
		// A sign-up address nobody confirmed may be a stranger's, typed by mistake:
		// telling it about the account, with a link to take it over, is worse than
		// silence (#1869).
		if user.EmailUnconfirmedSince == nil {
			resetURL := trimTrailingSlash(in.BaseURL) + "/forgot-password"
			_ = uc.mailer.SendEmailChangeRequested(ctx, user.Email, user.FullName, domain.MaskEmail(newEmail), resetURL, locale)
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Confirm
// ---------------------------------------------------------------------------

// ErrEmailChangeSessionsNotRevoked is returned WITH a non-nil output when the
// address changed but the sessions could not all be ended. The change stands.
var ErrEmailChangeSessionsNotRevoked = errors.New("email changed but sessions could not be revoked")

// ConfirmEmailChangeInput is the public confirmation.
type ConfirmEmailChangeInput struct {
	Token     string
	Locale    string
	IP        string
	UserAgent string
}

// ConfirmEmailChangeOutput reports the new address.
type ConfirmEmailChangeOutput struct {
	Email           string
	SessionsRevoked bool
}

// ConfirmEmailChangeUseCase completes an email change from its link.
type ConfirmEmailChangeUseCase struct {
	users   ResetUserRepository
	tokens  EmailChangeRepository
	revoker SessionRevoker
	mailer  EmailChangeMailer
}

// NewConfirmEmailChangeUseCase wires the confirm side. revoker and mailer may be nil.
func NewConfirmEmailChangeUseCase(users ResetUserRepository, tokens EmailChangeRepository, revoker SessionRevoker, mailer EmailChangeMailer) *ConfirmEmailChangeUseCase {
	return &ConfirmEmailChangeUseCase{users: users, tokens: tokens, revoker: revoker, mailer: mailer}
}

// Execute validates the token, applies the change atomically, then ends every
// session and tells the old address.
//
// Unknown, expired, used and inactive-account all answer with the same error.
// The claim, the re-check of the address, the update of users.email and the
// audit entry are one transaction (Apply); sessions are revoked after commit,
// the one step a retry cannot undo.
func (uc *ConfirmEmailChangeUseCase) Execute(ctx context.Context, in ConfirmEmailChangeInput) (*ConfirmEmailChangeOutput, error) {
	if in.Token == "" {
		return nil, invalidEmailChangeTokenError()
	}
	record, err := uc.tokens.FindByTokenHash(ctx, domain.HashResetToken(in.Token))
	if err != nil {
		return nil, fmt.Errorf("auth.ConfirmEmailChange: lookup: %w", err)
	}
	if record == nil || !record.IsUsable() {
		return nil, invalidEmailChangeTokenError()
	}
	user, err := uc.users.GetByID(ctx, record.UserID)
	if err != nil {
		return nil, fmt.Errorf("auth.ConfirmEmailChange: user: %w", err)
	}
	if user == nil || !user.IsActive {
		return nil, invalidEmailChangeTokenError()
	}

	uid := user.ID
	outcome, oldEmail, err := uc.tokens.Apply(ctx, domain.EmailChangeApplication{
		TokenID:  record.ID,
		UserID:   user.ID,
		NewEmail: record.NewEmail,
		Audit: &domain.AuthAuditLog{
			UserID:    &uid,
			Action:    string(coreauth.AuditActionEmailChange),
			IP:        truncate(in.IP, 45),
			UserAgent: in.UserAgent,
			Success:   true,
			CreatedAt: time.Now(),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("auth.ConfirmEmailChange: apply: %w", err)
	}
	switch outcome {
	case domain.EmailChangeTokenLost:
		return nil, invalidEmailChangeTokenError()
	case domain.EmailChangeAddressTaken:
		return nil, emailTakenError()
	}

	// The old address is told only if it was ever proved to be the user's (#1869).
	notifyOld := func() {
		if uc.mailer != nil && user.EmailUnconfirmedSince == nil {
			_ = uc.mailer.SendEmailChanged(ctx, oldEmail, user.FullName, domain.MaskEmail(record.NewEmail), normaliseLocale(in.Locale))
		}
	}
	out := &ConfirmEmailChangeOutput{Email: record.NewEmail}
	if uc.revoker != nil {
		if err := uc.revoker.RevokeAllUserTokens(ctx, user.ID); err != nil {
			out.SessionsRevoked = false
			notifyOld()
			return out, ErrEmailChangeSessionsNotRevoked
		}
		out.SessionsRevoked = true
	}
	notifyOld()
	return out, nil
}
