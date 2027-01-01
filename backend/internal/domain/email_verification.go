// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	// EmailVerificationTTL is how long the link sent at sign-up stays usable.
	EmailVerificationTTL = 24 * time.Hour

	// EmailVerificationMaxPerHour caps the links sent to one account per hour,
	// the one sent at sign-up included.
	EmailVerificationMaxPerHour = 5

	// EmailVerificationWindow is the window that cap is measured over.
	EmailVerificationWindow = time.Hour

	// UnconfirmedAccountNotice is how long before its deletion a never-confirmed
	// account is told about it.
	UnconfirmedAccountNotice = 7 * 24 * time.Hour

	// UnconfirmedAccountPurgeDays is the default age at which an account whose
	// address was never confirmed, and that nobody uses, is erased.
	UnconfirmedAccountPurgeDays = 30

	// OrgDeletionReasonEmailUnconfirmed marks the deletion requests the
	// unconfirmed-account sweep makes. Only those are withdrawn by it.
	OrgDeletionReasonEmailUnconfirmed = "email_never_confirmed"

	// AuditJobUnconfirmedAccounts is the ActorLabel of the entries about those
	// deletions: the system decided them, not the user their request names (#2018).
	AuditJobUnconfirmedAccounts = "unconfirmed-accounts"
)

// UnconfirmedPurgeWithdrawal is why such a deletion was called off.
type UnconfirmedPurgeWithdrawal string

const (
	// PurgeWithdrawnAccountActive: confirmed, used or joined since the notice.
	PurgeWithdrawnAccountActive UnconfirmedPurgeWithdrawal = "account_active"
	// PurgeWithdrawnEmailConfirmed: the address has just been proved.
	PurgeWithdrawnEmailConfirmed UnconfirmedPurgeWithdrawal = "email_confirmed"
	// PurgeWithdrawnSweepDisabled: the operator turned the sweep off.
	PurgeWithdrawnSweepDisabled UnconfirmedPurgeWithdrawal = "sweep_disabled"
)

// UnconfirmedPurgeScheduledEvent is the audit entry of a deletion the system
// scheduled. It holds ids and dates only, never the address or a name: the trail
// outlives the account.
func UnconfirmedPurgeScheduledEvent(orgID, requestID uuid.UUID, at time.Time) *AuditEvent {
	ev := unconfirmedPurgeEvent(orgID, requestID, AuditActionCreate,
		"organization deletion scheduled by the system: sign-up address never confirmed, account unused")
	ev.After = JSONMap{
		"status":             string(DeletionPending),
		"reason":             OrgDeletionReasonEmailUnconfirmed,
		"scheduled_purge_at": at.UTC().Format(time.RFC3339),
	}
	return ev
}

// UnconfirmedPurgeWithdrawnEvent is the audit entry of its withdrawal.
func UnconfirmedPurgeWithdrawnEvent(orgID, requestID uuid.UUID, cause UnconfirmedPurgeWithdrawal) *AuditEvent {
	ev := unconfirmedPurgeEvent(orgID, requestID, AuditActionUpdate,
		"organization deletion withdrawn by the system: "+string(cause))
	ev.Before = JSONMap{"status": string(DeletionPending)}
	ev.After = JSONMap{
		"status":           string(DeletionCanceled),
		"reason":           OrgDeletionReasonEmailUnconfirmed,
		"withdrawal_cause": string(cause),
	}
	ev.ChangedFields = StringList{"status"}
	return ev
}

func unconfirmedPurgeEvent(orgID, requestID uuid.UUID, action AuditAction, summary string) *AuditEvent {
	return &AuditEvent{
		ID:         uuid.New(),
		TenantID:   orgID,
		ActorType:  AuditActorJob,
		ActorLabel: AuditJobUnconfirmedAccounts,
		Action:     action,
		EntityType: "org_deletion_request",
		EntityID:   requestID.String(),
		Summary:    summary,
		Source:     AuditSourceExplicit,
	}
}

// EmailVerificationToken is one confirmation link sent to the address an account
// registered with (#1869).
//
// An account's email is global, so this table has no tenant_id: every query is
// keyed by UserID or by TokenHash.
type EmailVerificationToken struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	UserID uuid.UUID `gorm:"type:uuid;not null;index:idx_email_verification_tokens_user_created,priority:1" json:"-"`

	// Email is the address the link was sent to. The link proves that address and
	// no other: if the account has moved since, it confirms nothing.
	Email string `gorm:"type:varchar(320);not null" json:"-"`

	// TokenHash is SHA-256 of the mailed secret. A database leak yields no link.
	TokenHash string `gorm:"type:varchar(64);not null;uniqueIndex:uq_email_verification_tokens_token_hash" json:"-"`

	ExpiresAt time.Time  `gorm:"not null;index:idx_email_verification_tokens_expires_at" json:"-"`
	UsedAt    *time.Time `json:"-"`
	CreatedAt time.Time  `gorm:"autoCreateTime;index:idx_email_verification_tokens_user_created,priority:2" json:"-"`
}

// TableName specifies the table name.
func (EmailVerificationToken) TableName() string { return "email_verification_tokens" }

// EmailVerificationReservation is what asking for a new link decided.
type EmailVerificationReservation int

const (
	// EmailVerificationReserved: the token is stored, earlier links are spent.
	EmailVerificationReserved EmailVerificationReservation = iota + 1
	// EmailVerificationNotNeeded: the address is already confirmed.
	EmailVerificationNotNeeded
	// EmailVerificationBudgetSpent: too many links this hour. Nothing written.
	EmailVerificationBudgetSpent
)

// UnconfirmedAccount is an account the sweep is about to schedule for deletion.
type UnconfirmedAccount struct {
	UserID         uuid.UUID
	OrganizationID uuid.UUID
	Email          string
	FullName       string
	Locale         string
}
