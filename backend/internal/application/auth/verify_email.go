// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"

	coreauth "github.com/opendefender/openrisk/internal/auth"
	"github.com/opendefender/openrisk/internal/domain"
)

// Confirmation of the address given at sign-up (#1869, D-181). The account works
// at once, but until its address is confirmed it can neither invite, nor export,
// nor create an API token (middleware.RequireConfirmedEmail).

// EmailVerificationRepository persists the links and the confirmed state.
type EmailVerificationRepository interface {
	// Reserve stores a link under the account's hourly budget and spends the
	// earlier ones. It fills token.Email with the address the account holds.
	Reserve(ctx context.Context, token *domain.EmailVerificationToken, max int, since time.Time) (domain.EmailVerificationReservation, error)
	// Confirm spends a link and confirms its account, with the audit entry, in one
	// transaction. (nil, nil) means the link confirms nothing.
	Confirm(ctx context.Context, tokenHash string, audit *domain.AuthAuditLog) (*domain.User, error)
}

// EmailVerificationMailer delivers the confirmation link.
type EmailVerificationMailer interface {
	SendEmailVerification(ctx context.Context, to, fullName, link, locale string) error
}

func invalidVerificationTokenError() *domain.AppError {
	e := domain.NewValidationError("invalid or expired email verification token")
	e.Reason = ReasonInvalidToken
	return e
}

// ---------------------------------------------------------------------------
// Send
// ---------------------------------------------------------------------------

// SendEmailVerificationInput names the account and the language of the mail.
type SendEmailVerificationInput struct {
	UserID   uuid.UUID
	FullName string
	Locale   string
}

// SendEmailVerificationUseCase mails a confirmation link: at sign-up, and again
// each time the signed-in user asks.
type SendEmailVerificationUseCase struct {
	tokens  EmailVerificationRepository
	mailer  EmailVerificationMailer
	baseURL string
}

// NewSendEmailVerificationUseCase wires the sending side. baseURL is the SPA
// origin the link points at.
func NewSendEmailVerificationUseCase(tokens EmailVerificationRepository, mailer EmailVerificationMailer, baseURL string) *SendEmailVerificationUseCase {
	return &SendEmailVerificationUseCase{tokens: tokens, mailer: mailer, baseURL: trimTrailingSlash(baseURL)}
}

// Execute stores a link and mails it. It reports false when the account has
// nothing to confirm, in which case no mail is sent.
func (uc *SendEmailVerificationUseCase) Execute(ctx context.Context, in SendEmailVerificationInput) (bool, error) {
	if in.UserID == uuid.Nil {
		return false, domain.NewUnauthorizedError("authentication required")
	}
	secret, err := generateResetSecret()
	if err != nil {
		return false, fmt.Errorf("auth.SendEmailVerification: secret: %w", err)
	}
	now := time.Now()
	record := &domain.EmailVerificationToken{
		UserID:    in.UserID,
		TokenHash: domain.HashResetToken(secret),
		ExpiresAt: now.Add(domain.EmailVerificationTTL),
	}
	outcome, err := uc.tokens.Reserve(ctx, record, domain.EmailVerificationMaxPerHour, now.Add(-domain.EmailVerificationWindow))
	if err != nil {
		return false, fmt.Errorf("auth.SendEmailVerification: reserve: %w", err)
	}
	switch outcome {
	case domain.EmailVerificationNotNeeded:
		return false, nil
	case domain.EmailVerificationBudgetSpent:
		e := domain.NewRateLimitError("too many confirmation emails", domain.EmailVerificationWindow)
		e.Reason = ReasonRateLimited
		return false, e
	}
	link := fmt.Sprintf("%s/verify-email?token=%s", uc.baseURL, secret)
	if err := uc.mailer.SendEmailVerification(ctx, record.Email, in.FullName, link, normaliseLocale(in.Locale)); err != nil {
		return false, fmt.Errorf("auth.SendEmailVerification: mail: %w", err)
	}
	return true, nil
}

// ---------------------------------------------------------------------------
// Confirm
// ---------------------------------------------------------------------------

// ConfirmEmailVerificationInput is what the public link carries.
type ConfirmEmailVerificationInput struct {
	Token     string
	IP        string
	UserAgent string
}

// ConfirmEmailVerificationUseCase confirms an address from its link.
type ConfirmEmailVerificationUseCase struct {
	tokens EmailVerificationRepository
}

// NewConfirmEmailVerificationUseCase wires the confirming side.
func NewConfirmEmailVerificationUseCase(tokens EmailVerificationRepository) *ConfirmEmailVerificationUseCase {
	return &ConfirmEmailVerificationUseCase{tokens: tokens}
}

// Execute spends the link. Unknown, expired, used and stale links all answer
// with the same error: the caller holds no session, so nothing tells them which.
func (uc *ConfirmEmailVerificationUseCase) Execute(ctx context.Context, in ConfirmEmailVerificationInput) error {
	if in.Token == "" {
		return invalidVerificationTokenError()
	}
	user, err := uc.tokens.Confirm(ctx, domain.HashResetToken(in.Token), &domain.AuthAuditLog{
		Action:    string(coreauth.AuditActionEmailVerify),
		IP:        truncate(in.IP, 45),
		UserAgent: in.UserAgent,
		Success:   true,
		CreatedAt: time.Now(),
	})
	if err != nil {
		return fmt.Errorf("auth.ConfirmEmailVerification: %w", err)
	}
	if user == nil {
		return invalidVerificationTokenError()
	}
	return nil
}

// ---------------------------------------------------------------------------
// Accounts that never confirm
// ---------------------------------------------------------------------------

// UnconfirmedAccountStore is what the sweep reads and writes.
type UnconfirmedAccountStore interface {
	ListAbandoned(ctx context.Context, before time.Time, limit int) ([]domain.UnconfirmedAccount, error)
	// SchedulePurge calls notify before it commits, and records nothing when notify
	// fails.
	SchedulePurge(ctx context.Context, a domain.UnconfirmedAccount, before, at time.Time, notify func() error) (bool, error)
	WithdrawPurges(ctx context.Context, all bool, now time.Time) (int64, error)
}

// UnconfirmedAccountMailer warns before the deletion.
type UnconfirmedAccountMailer interface {
	SendUnconfirmedAccountNotice(ctx context.Context, to, fullName, signInURL string, deletionDate time.Time, locale string) error
}

// unconfirmedSweepLimit bounds one sweep; the next one takes the rest.
const unconfirmedSweepLimit = 200

// unconfirmedNoticeFailures is how many notices in a row may fail before a sweep
// gives up: the mail server is down, and the purge runs after the sweep.
const unconfirmedNoticeFailures = 5

// SweepUnconfirmedAccountsUseCase schedules the deletion of accounts whose
// address was never confirmed and that nobody uses.
//
// It erases nothing itself. It writes an ordinary organisation deletion request,
// dated a week ahead, and warns the address; the existing purge does the rest.
// Signing in or confirming before that date withdraws the request.
type SweepUnconfirmedAccountsUseCase struct {
	store   UnconfirmedAccountStore
	mailer  UnconfirmedAccountMailer
	baseURL string
	// maxAge is the age at which an account is erased. Zero turns the sweep off.
	maxAge time.Duration
	now    func() time.Time
}

// NewSweepUnconfirmedAccountsUseCase wires the sweep. maxAge zero schedules
// nothing and withdraws what an earlier configuration scheduled.
func NewSweepUnconfirmedAccountsUseCase(store UnconfirmedAccountStore, mailer UnconfirmedAccountMailer, baseURL string, maxAge time.Duration) *SweepUnconfirmedAccountsUseCase {
	return &SweepUnconfirmedAccountsUseCase{store: store, mailer: mailer, baseURL: trimTrailingSlash(baseURL), maxAge: maxAge, now: time.Now}
}

// Execute runs one sweep and returns how many deletions it scheduled. It must
// run BEFORE the organisation purge of the same tick, and the purge must not run
// if it fails: withdrawing comes first, so an account used since the warning is
// out of the queue by the time the purge reads it.
func (uc *SweepUnconfirmedAccountsUseCase) Execute(ctx context.Context) (int, error) {
	now := uc.now()
	if _, err := uc.store.WithdrawPurges(ctx, uc.maxAge <= 0, now); err != nil {
		return 0, fmt.Errorf("auth.SweepUnconfirmedAccounts: withdraw: %w", err)
	}
	if uc.maxAge <= 0 {
		return 0, nil
	}
	before := now.Add(domain.UnconfirmedAccountNotice - uc.maxAge)
	accounts, err := uc.store.ListAbandoned(ctx, before, unconfirmedSweepLimit)
	if err != nil {
		return 0, fmt.Errorf("auth.SweepUnconfirmedAccounts: list: %w", err)
	}
	at := now.Add(domain.UnconfirmedAccountNotice)
	scheduled, failures := 0, 0
	for _, a := range accounts {
		// The notice goes out before the deletion is recorded, so a stop in between
		// costs a second notice, never an erasure without one.
		var noticeErr error
		ok, err := uc.store.SchedulePurge(ctx, a, before, at, func() error {
			noticeErr = uc.mailer.SendUnconfirmedAccountNotice(ctx, a.Email, a.FullName, uc.baseURL+"/login", at, normaliseLocale(a.Locale))
			return noticeErr
		})
		if noticeErr != nil {
			// Tried again at a later sweep. The id is logged, never the address,
			// which the mail server's reply may hold.
			log.Printf("unconfirmed accounts: notice not sent for user %s, nothing scheduled", a.UserID)
			if failures++; failures >= unconfirmedNoticeFailures {
				log.Printf("unconfirmed accounts: %d notices in a row failed, sweep stopped", failures)
				break
			}
			continue
		}
		if err != nil {
			return scheduled, fmt.Errorf("auth.SweepUnconfirmedAccounts: schedule: %w", err)
		}
		if ok { // else confirmed or used since, or another replica got there first
			scheduled++
			failures = 0
		}
	}
	return scheduled, nil
}
