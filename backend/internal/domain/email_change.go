// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

import (
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	// EmailChangeTTL is how long the link sent to the new address stays usable.
	EmailChangeTTL = time.Hour

	// EmailChangeMaxPerHour caps requests per user per hour (#1916).
	EmailChangeMaxPerHour = 5

	// EmailChangeWindow is the window that cap is measured over.
	EmailChangeWindow = time.Hour

	// maxEmailLength is the RFC 5321 limit on a forward path.
	maxEmailLength = 254
)

// EmailChangeToken is one request to move an account to a new email address.
//
// users has no tenant_id (an account's email is global), so this table has none
// either: it is keyed by UserID, and every query filters on the signed-in
// user's id or on TokenHash. The flow only ever acts on the caller's own account.
type EmailChangeToken struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	UserID uuid.UUID `gorm:"type:uuid;not null;index:idx_email_change_tokens_user_created,priority:1" json:"-"`

	// NewEmail is the normalised address the account moves to on confirmation.
	NewEmail string `gorm:"type:varchar(320);not null" json:"-"`

	// TokenHash is SHA-256 of the secret mailed to NewEmail. A database leak does
	// not yield usable links.
	TokenHash string `gorm:"type:varchar(64);not null;uniqueIndex:uq_email_change_tokens_token_hash" json:"-"`

	ExpiresAt time.Time  `gorm:"not null;index:idx_email_change_tokens_expires_at" json:"-"`
	UsedAt    *time.Time `json:"-"`

	RequestIP        string `gorm:"type:varchar(64)"  json:"-"`
	RequestUserAgent string `gorm:"type:varchar(512)" json:"-"`

	CreatedAt time.Time `gorm:"autoCreateTime;index:idx_email_change_tokens_user_created,priority:2" json:"-"`
}

// TableName specifies the table name.
func (EmailChangeToken) TableName() string { return "email_change_tokens" }

// IsUsable reports whether the token is unspent and inside its window.
func (t *EmailChangeToken) IsUsable() bool {
	return t.UsedAt == nil && time.Now().Before(t.ExpiresAt)
}

// ValidEmailAddress reports whether s, already normalised, is a bare address:
// no display name, no angle brackets, a dotted domain, at most 254 bytes.
func ValidEmailAddress(s string) bool {
	if s == "" || len(s) > maxEmailLength || strings.ContainsAny(s, " <>,;\"") {
		return false
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s {
		return false
	}
	at := strings.LastIndex(s, "@")
	if at < 1 {
		return false
	}
	host := s[at+1:]
	return strings.Contains(host, ".") && !strings.HasPrefix(host, ".") && !strings.HasSuffix(host, ".")
}

// MaskEmail hides most of an address for a notice sent to another mailbox:
// "john@example.org" becomes "j***@example.org". The domain stays whole so the
// owner can tell which address was meant.
func MaskEmail(email string) string {
	at := strings.LastIndex(email, "@")
	if at < 1 {
		return "***"
	}
	local := []rune(email[:at])
	return string(local[:1]) + "***" + email[at:]
}

// EmailChangeOutcome is what the confirmation transaction decided.
type EmailChangeOutcome int

const (
	// EmailChangeApplied: the token was claimed, the address moved, the audit
	// entry written, all in one commit.
	EmailChangeApplied EmailChangeOutcome = iota + 1
	// EmailChangeTokenLost: another request spent the token first, it expired,
	// or the account is gone or inactive. Nothing was written.
	EmailChangeTokenLost
	// EmailChangeAddressTaken: the token was claimed (and stays spent) but
	// another account holds the address now. users.email is unchanged.
	EmailChangeAddressTaken
)

// EmailChangeApplication is the input of the confirmation transaction.
type EmailChangeApplication struct {
	TokenID  uuid.UUID
	UserID   uuid.UUID
	NewEmail string
	// Audit is written in the same transaction as the change. Its UserID is set.
	Audit *AuthAuditLog
}
