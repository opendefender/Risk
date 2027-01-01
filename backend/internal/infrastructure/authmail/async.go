// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package authmail

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/rs/zerolog"
	zlog "github.com/rs/zerolog/log"
)

// Async dispatches account-security email off the request goroutine.
//
// This is a security control, not a performance tweak. The password-reset
// endpoint answers identically whether or not the address has an account — but
// only the "account exists" branch sends mail, and an SMTP round trip is tens to
// hundreds of milliseconds. Left inline, that timing difference reinstates
// exactly the account enumeration the uniform response was written to prevent.
// Handing the send to a goroutine makes both branches cost the same.
//
// Delivery is best-effort by design: nothing downstream waits on it, and a mail
// failure must never surface to the caller, since the error itself would leak
// which branch ran.
type Async struct {
	inner   ResetMailerLike
	timeout time.Duration
	log     zerolog.Logger
}

// ResetMailerLike is what Async decorates (satisfied by *Mailer).
type ResetMailerLike interface {
	SendResetLink(ctx context.Context, to, fullName, link, locale string) error
	SendResetConfirmation(ctx context.Context, to, fullName, locale string) error
	SendNewSignInAlert(ctx context.Context, to, fullName, ip, userAgent string, when time.Time, locale string) error
	SendPasswordChanged(ctx context.Context, to, fullName, locale string) error
	SendMFADisabled(ctx context.Context, to, fullName, locale string) error
	SendMFALocked(ctx context.Context, to, fullName, locale string) error
	SendMFAInSessionLocked(ctx context.Context, to, fullName, locale string) error
	SendMFABackupCodesPurged(ctx context.Context, to, fullName, locale string) error
	SendMFABackupCodesRegenerated(ctx context.Context, to, fullName, locale string) error
	SendDuplicateSignup(ctx context.Context, to, fullName, signInURL, resetURL, locale string) error
	SendEmailChangeLink(ctx context.Context, to, fullName, link, locale string) error
	SendEmailChangeRequested(ctx context.Context, to, fullName, maskedNewEmail, resetURL, locale string) error
	SendEmailChanged(ctx context.Context, to, fullName, maskedNewEmail, locale string) error
	SendEmailVerification(ctx context.Context, to, fullName, link, locale string) error
	SendWelcome(ctx context.Context, to, fullName, locale string) error
	SendUnconfirmedAccountNotice(ctx context.Context, to, fullName, signInURL string, deletionDate time.Time, locale string) error
}

// NewAsync wraps a mailer so every send returns immediately.
func NewAsync(inner ResetMailerLike) *Async {
	return &Async{inner: inner, timeout: 30 * time.Second, log: zlog.Logger}
}

// SendResetLink queues the reset link.
func (a *Async) SendResetLink(_ context.Context, to, fullName, link, locale string) error {
	a.dispatch("SendResetLink", to, func(ctx context.Context) error { return a.inner.SendResetLink(ctx, to, fullName, link, locale) })
	return nil
}

// SendResetConfirmation queues the confirmation notice.
func (a *Async) SendResetConfirmation(_ context.Context, to, fullName, locale string) error {
	a.dispatch("SendResetConfirmation", to, func(ctx context.Context) error { return a.inner.SendResetConfirmation(ctx, to, fullName, locale) })
	return nil
}

// SendEmailChangeLink queues the confirmation link for the new address (#1916).
func (a *Async) SendEmailChangeLink(_ context.Context, to, fullName, link, locale string) error {
	a.dispatch("SendEmailChangeLink", to, func(ctx context.Context) error {
		return a.inner.SendEmailChangeLink(ctx, to, fullName, link, locale)
	})
	return nil
}

// SendEmailChangeRequested queues the notice to the current address (#1916).
func (a *Async) SendEmailChangeRequested(_ context.Context, to, fullName, maskedNewEmail, resetURL, locale string) error {
	a.dispatch("SendEmailChangeRequested", to, func(ctx context.Context) error {
		return a.inner.SendEmailChangeRequested(ctx, to, fullName, maskedNewEmail, resetURL, locale)
	})
	return nil
}

// SendEmailChanged queues the notice to the old address after the change (#1916).
func (a *Async) SendEmailChanged(_ context.Context, to, fullName, maskedNewEmail, locale string) error {
	a.dispatch("SendEmailChanged", to, func(ctx context.Context) error {
		return a.inner.SendEmailChanged(ctx, to, fullName, maskedNewEmail, locale)
	})
	return nil
}

// SendEmailVerification queues the sign-up confirmation link (#1869).
func (a *Async) SendEmailVerification(_ context.Context, to, fullName, link, locale string) error {
	a.dispatch("SendEmailVerification", to, func(ctx context.Context) error {
		return a.inner.SendEmailVerification(ctx, to, fullName, link, locale)
	})
	return nil
}

// SendWelcome queues the welcome of an account with nothing to confirm (#1869).
func (a *Async) SendWelcome(_ context.Context, to, fullName, locale string) error {
	a.dispatch("SendWelcome", to, func(ctx context.Context) error {
		return a.inner.SendWelcome(ctx, to, fullName, locale)
	})
	return nil
}

// SendUnconfirmedAccountNotice queues the warning before a never-confirmed
// account is deleted (#1869).
func (a *Async) SendUnconfirmedAccountNotice(_ context.Context, to, fullName, signInURL string, deletionDate time.Time, locale string) error {
	a.dispatch("SendUnconfirmedAccountNotice", to, func(ctx context.Context) error {
		return a.inner.SendUnconfirmedAccountNotice(ctx, to, fullName, signInURL, deletionDate, locale)
	})
	return nil
}

// SendPasswordChanged queues the in-session password change notice.
func (a *Async) SendPasswordChanged(_ context.Context, to, fullName, locale string) error {
	a.dispatch("SendPasswordChanged", to, func(ctx context.Context) error { return a.inner.SendPasswordChanged(ctx, to, fullName, locale) })
	return nil
}

// SendMFADisabled queues the two-factor deactivation notice.
func (a *Async) SendMFADisabled(_ context.Context, to, fullName, locale string) error {
	a.dispatch("SendMFADisabled", to, func(ctx context.Context) error { return a.inner.SendMFADisabled(ctx, to, fullName, locale) })
	return nil
}

// SendMFABackupCodesPurged queues the backup-code purge notice (#1001).
func (a *Async) SendMFABackupCodesPurged(_ context.Context, to, fullName, locale string) error {
	a.dispatch("SendMFABackupCodesPurged", to, func(ctx context.Context) error { return a.inner.SendMFABackupCodesPurged(ctx, to, fullName, locale) })
	return nil
}

// SendMFABackupCodesRegenerated queues the backup-code regeneration notice
// (#1032).
func (a *Async) SendMFABackupCodesRegenerated(_ context.Context, to, fullName, locale string) error {
	a.dispatch("SendMFABackupCodesRegenerated", to, func(ctx context.Context) error {
		return a.inner.SendMFABackupCodesRegenerated(ctx, to, fullName, locale)
	})
	return nil
}

// SendMFALocked queues the second-factor lock notice (#689).
func (a *Async) SendMFALocked(_ context.Context, to, fullName, locale string) error {
	a.dispatch("SendMFALocked", to, func(ctx context.Context) error { return a.inner.SendMFALocked(ctx, to, fullName, locale) })
	return nil
}

// SendMFAInSessionLocked queues the in-session two-factor lock notice (#1392).
func (a *Async) SendMFAInSessionLocked(_ context.Context, to, fullName, locale string) error {
	a.dispatch("SendMFAInSessionLocked", to, func(ctx context.Context) error { return a.inner.SendMFAInSessionLocked(ctx, to, fullName, locale) })
	return nil
}

// SendDuplicateSignup queues the duplicate sign-up notice (#686).
func (a *Async) SendDuplicateSignup(_ context.Context, to, fullName, signInURL, resetURL, locale string) error {
	a.dispatch("SendDuplicateSignup", to, func(ctx context.Context) error {
		return a.inner.SendDuplicateSignup(ctx, to, fullName, signInURL, resetURL, locale)
	})
	return nil
}

// SendNewSignInAlert queues the new-device notice.
func (a *Async) SendNewSignInAlert(_ context.Context, to, fullName, ip, userAgent string, when time.Time, locale string) error {
	a.dispatch("SendNewSignInAlert", to, func(ctx context.Context) error {
		return a.inner.SendNewSignInAlert(ctx, to, fullName, ip, userAgent, when, locale)
	})
	return nil
}

// dispatch runs fn on its own goroutine with a fresh, bounded context.
//
// A fresh context rather than the request's: the handler returns immediately, so
// the request context is cancelled while the send is still in flight and every
// message would be aborted. The timeout keeps a wedged SMTP server from leaking
// goroutines.
//
// A failed send is logged (#1863). It used to be dropped, so a reset link that
// never left the server showed up nowhere: not to the caller, by design, and not
// to the operator either. The log carries the message kind and the recipient's
// domain, never the full address, the link or its token.
func (a *Async) dispatch(kind, to string, fn func(context.Context) error) {
	if a.inner == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), a.timeout)
		defer cancel()
		// A panic in a mail template must not take the process down.
		defer func() {
			if r := recover(); r != nil {
				a.logFailure(kind, to, fmt.Errorf("panic: %v", r))
			}
		}()
		if err := fn(ctx); err != nil {
			a.logFailure(kind, to, err)
		}
	}()
}

// logFailure records one failed send without the recipient's mailbox. SMTP
// replies often echo the address ("550 <x@y> unknown"), in any case, so it is
// scrubbed from the error text too.
func (a *Async) logFailure(kind, to string, err error) {
	msg := err.Error()
	if to != "" {
		// Case-insensitive: servers often echo the address in another case.
		msg = regexp.MustCompile("(?i)"+regexp.QuoteMeta(to)).ReplaceAllString(msg, "<redacted>")
	}
	a.log.Error().
		Str("email_kind", kind).
		Str("recipient_domain", recipientDomain(to)).
		Str("error", msg).
		Msg("account-security email not sent")
}

// recipientDomain is the part after the last @, or "" when there is none.
func recipientDomain(to string) string {
	if i := strings.LastIndex(to, "@"); i >= 0 {
		return to[i+1:]
	}
	return ""
}
