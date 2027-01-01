// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/tenantguard"
)

// GormEmailVerificationRepository stores the sign-up confirmation links and the
// confirmed state of accounts (#1869).
//
// No tenant predicate, on purpose: an account's email is global and the link is
// opened with no session. Every query is keyed by the user's id, or by the token
// hash (256 bits, stored hashed, bound to one user).
type GormEmailVerificationRepository struct {
	db *gorm.DB
	// audit chains the deletions the sweep schedules and withdraws, on the
	// transaction that writes them (#2018).
	audit auditTxAppender
}

// NewGormEmailVerificationRepository builds the repository.
func NewGormEmailVerificationRepository(db *gorm.DB) *GormEmailVerificationRepository {
	return &GormEmailVerificationRepository{db: db, audit: NewGormAuditChainRepository(db)}
}

// Reserve stores a new link for an account that still has to confirm.
//
// One transaction, serialised on the user's row: read the confirmed state, count
// the links of the window, spend the earlier ones, insert the new one. The
// address is read under the lock, so the link is for the one the account holds
// now; it is written back into token.Email for the caller.
func (r *GormEmailVerificationRepository) Reserve(ctx context.Context, token *domain.EmailVerificationToken, max int, since time.Time) (domain.EmailVerificationReservation, error) {
	if token.ID == uuid.Nil {
		token.ID = uuid.New()
	}
	var outcome domain.EmailVerificationReservation
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user domain.User
		// tenant: an account is global; the row is the caller's own, by id.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id", "email", "email_unconfirmed_since").
			Where("id = ?", token.UserID).Take(&user).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.NewNotFoundError("user", token.UserID)
			}
			return err
		}
		if user.EmailUnconfirmedSince == nil {
			outcome = domain.EmailVerificationNotNeeded
			return nil
		}
		var n int64
		// tenant: no tenant_id on this table; keyed by the user's id.
		if err := tx.Model(&domain.EmailVerificationToken{}).
			Where("user_id = ? AND created_at >= ?", token.UserID, since).
			Count(&n).Error; err != nil {
			return err
		}
		if n >= int64(max) {
			outcome = domain.EmailVerificationBudgetSpent
			return nil
		}
		if err := spendVerificationTokens(tx, token.UserID, time.Now()); err != nil {
			return err
		}
		token.Email = user.Email
		if err := tx.Create(token).Error; err != nil {
			return err
		}
		outcome = domain.EmailVerificationReserved
		return nil
	})
	return outcome, err
}

// Confirm spends the link and confirms its account, in one transaction with the
// audit entry. It returns (nil, nil), writing nothing, for a link that is
// unknown, expired, already used, sent to an address the account no longer
// holds, or whose account is gone or disabled.
func (r *GormEmailVerificationRepository) Confirm(ctx context.Context, tokenHash string, audit *domain.AuthAuditLog) (*domain.User, error) {
	if tokenHash == "" {
		return nil, nil
	}
	var confirmed *domain.User
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var token domain.EmailVerificationToken
		// tenant: no tenant_id on this table; the token hash is the key, bound to one user.
		err := tx.Where("token_hash = ?", tokenHash).Take(&token).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}

		// The user's row first, as Reserve does, so the two never deadlock.
		var user domain.User
		// tenant: an account is global; the token is bound to this one, by id.
		err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND is_active = ? AND email = ?", token.UserID, true, token.Email).
			Take(&user).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}

		now := time.Now()
		// tenant: no tenant_id on this table; id pins the one row.
		claim := tx.Model(&domain.EmailVerificationToken{}).
			Where("id = ? AND used_at IS NULL AND expires_at > ?", token.ID, now).
			Update("used_at", now)
		if claim.Error != nil {
			return claim.Error
		}
		if claim.RowsAffected != 1 {
			return nil
		}
		if err := confirmUserEmail(ctx, tx, r.audit, user.ID, now); err != nil {
			return err
		}
		if audit != nil {
			id := user.ID
			audit.UserID = &id
			if err := tx.Create(audit).Error; err != nil {
				return err
			}
		}
		user.EmailUnconfirmedSince = nil
		confirmed = &user
		return nil
	})
	if err != nil {
		return nil, err
	}
	return confirmed, nil
}

// ConfirmByMailbox confirms an account whose owner has just proved they read its
// mailbox some other way: a completed password reset.
func (r *GormEmailVerificationRepository) ConfirmByMailbox(ctx context.Context, userID uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return confirmUserEmail(ctx, tx, r.audit, userID, time.Now())
	})
}

// EmailConfirmed reports whether the account has nothing left to confirm. An
// unknown account is an error, never a yes.
func (r *GormEmailVerificationRepository) EmailConfirmed(ctx context.Context, userID uuid.UUID) (bool, error) {
	var user domain.User
	// tenant: an account is global; the row is the caller's own, by id.
	if err := r.db.WithContext(ctx).Select("id", "email_unconfirmed_since").
		Where("id = ?", userID).Take(&user).Error; err != nil {
		return false, err
	}
	return user.EmailUnconfirmedSince == nil, nil
}

// DeleteExpiredBefore deletes the links that expired before `before`. Global by
// design: the table has no tenant_id.
func (r *GormEmailVerificationRepository) DeleteExpiredBefore(ctx context.Context, before time.Time) (int64, error) {
	// tenant: no tenant_id on this table; the purge is global by design.
	res := r.db.WithContext(ctx).Where("expires_at < ?", before).Delete(&domain.EmailVerificationToken{})
	return res.RowsAffected, res.Error
}

// abandonedFrom selects the accounts that registered before a date, never
// confirmed their address, and on which no session was opened or renewed since
// that date. abandonedArgs binds it.
//
// It is deliberately narrow, because what follows is an erasure. The account
// must own its organisation and be alone in it, belong to no other, hold no
// subscription at a payment provider, and have no deletion already pending.
const abandonedFrom = ` FROM users u
		JOIN organizations o ON o.id = u.default_org_id AND o.owner_id = u.id
		WHERE u.email_unconfirmed_since < @before AND u.deleted_at IS NULL AND o.is_active
		  AND (u.last_login IS NULL OR u.last_login < @before)
		  AND (u.unconfirmed_seen_at IS NULL OR u.unconfirmed_seen_at < @before)
		  AND NOT EXISTS (SELECT 1 FROM refresh_tokens r WHERE r.user_id = u.id AND r.created_at >= @before)
		  AND NOT EXISTS (SELECT 1 FROM organization_members m WHERE m.organization_id = o.id AND m.user_id <> u.id)
		  AND NOT EXISTS (SELECT 1 FROM organization_members m WHERE m.user_id = u.id AND m.organization_id <> o.id)
		  AND NOT EXISTS (SELECT 1 FROM subscriptions s WHERE s.organization_id = o.id AND s.provider_subscription_id <> '')
		  AND NOT EXISTS (SELECT 1 FROM org_deletion_requests d WHERE d.organization_id = o.id AND d.status = @pending)`

func abandonedArgs(before time.Time) map[string]any {
	return map[string]any{"before": before, "pending": domain.DeletionPending}
}

// ListAbandoned returns the accounts abandonedFrom selects, in random
// order: addresses the mail server always refuses must not hold every place of a
// limited sweep. They may hold data: "abandoned" is about use, not content.
func (r *GormEmailVerificationRepository) ListAbandoned(ctx context.Context, before time.Time, limit int) ([]domain.UnconfirmedAccount, error) {
	var out []domain.UnconfirmedAccount
	db := tenantguard.CrossTenant(r.db.WithContext(ctx), "unconfirmed-account sweep across tenants; each row carries its organisation")
	args := abandonedArgs(before)
	args["limit"] = limit
	err := db.Raw(`SELECT u.id AS user_id, o.id AS organization_id, u.email, u.full_name,
			COALESCE(NULLIF(u.locale, ''), o.settings->>'default_locale', '') AS locale`+abandonedFrom+`
		ORDER BY random()
		LIMIT @limit`, args).Scan(&out).Error
	return out, err
}

// SchedulePurge records the deletion of an abandoned account's organisation. The
// existing organisation purge (#1533) erases it, and the account with it, once
// `at` has passed.
//
// It reports false, writing nothing, when the account no longer qualifies: every
// condition of ListAbandoned is read again under the lock of the user's row, so
// a sign-in since the listing counts, and two replicas sweeping together
// schedule, and warn, once.
//
// The audit entry names the system, not the user the request carries. notify
// warns the owner. It runs last before the commit, under that lock, and its
// failure leaves nothing recorded, the audit entry included.
func (r *GormEmailVerificationRepository) SchedulePurge(ctx context.Context, a domain.UnconfirmedAccount, before, at time.Time, notify func() error) (bool, error) {
	scheduled := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var locked []uuid.UUID
		// tenant: an account is global; the row is addressed by id.
		if err := tx.Raw(`SELECT id FROM users WHERE id = ? FOR UPDATE`, a.UserID).Scan(&locked).Error; err != nil || len(locked) == 0 {
			return err
		}
		args := abandonedArgs(before)
		args["user"], args["org"] = a.UserID, a.OrganizationID
		var n int64
		db := tenantguard.CrossTenant(tx, "unconfirmed-account sweep: reads one account and its own organisation, by id")
		if err := db.Raw(`SELECT count(*)`+abandonedFrom+` AND u.id = @user AND o.id = @org`, args).Scan(&n).Error; err != nil || n == 0 {
			return err
		}
		requestID := uuid.New()
		if err := tx.Create(&domain.OrgDeletionRequest{
			ID:               requestID,
			OrganizationID:   a.OrganizationID,
			RequestedBy:      a.UserID,
			Status:           domain.DeletionPending,
			Reason:           domain.OrgDeletionReasonEmailUnconfirmed,
			ScheduledPurgeAt: at,
		}).Error; err != nil {
			return err
		}
		if err := r.audit.AppendTx(ctx, tx, domain.UnconfirmedPurgeScheduledEvent(a.OrganizationID, requestID, at)); err != nil {
			return fmt.Errorf("audit: %w", err)
		}
		if err := notify(); err != nil {
			return err
		}
		scheduled = true
		return nil
	})
	return scheduled && err == nil, err
}

// WithdrawPurges cancels the deletions the sweep scheduled for accounts that
// were confirmed or used since, or every one of them when all is set. A purge
// that already locked its organisation out is past recall. Each withdrawal and
// its audit entry commit together.
func (r *GormEmailVerificationRepository) WithdrawPurges(ctx context.Context, all bool, now time.Time) (int64, error) {
	cause := domain.PurgeWithdrawnSweepDisabled
	sql := `UPDATE org_deletion_requests SET status = ?, canceled_at = ?
		WHERE status = ? AND reason = ? AND locked_at IS NULL`
	args := []any{domain.DeletionCanceled, now, domain.DeletionPending, domain.OrgDeletionReasonEmailUnconfirmed}
	if !all {
		cause = domain.PurgeWithdrawnAccountActive
		sql += ` AND (
			EXISTS (SELECT 1 FROM users u WHERE u.id = org_deletion_requests.requested_by
				AND (u.email_unconfirmed_since IS NULL OR u.last_login >= org_deletion_requests.created_at
					OR u.unconfirmed_seen_at >= org_deletion_requests.created_at))
			OR EXISTS (SELECT 1 FROM refresh_tokens r WHERE r.user_id = org_deletion_requests.requested_by
				AND r.created_at >= org_deletion_requests.created_at)
			OR EXISTS (SELECT 1 FROM organization_members m WHERE m.organization_id = org_deletion_requests.organization_id
				AND m.user_id <> org_deletion_requests.requested_by))`
	}
	var n int64
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		db := tenantguard.CrossTenant(tx, "unconfirmed-account sweep across tenants; touches only the requests it made")
		n, err = withdrawUnconfirmedPurges(ctx, db, r.audit, cause, sql, args...)
		return err
	})
	if err != nil {
		return 0, err
	}
	return n, nil
}

// withdrawUnconfirmedPurges runs an UPDATE that cancels requests the sweep made, and writes one
// audit entry per request in its own organisation's trail. tx is the caller's
// transaction marked cross-tenant for that UPDATE; the entries do not inherit
// the mark, AppendTx runs them on ctx.
func withdrawUnconfirmedPurges(ctx context.Context, tx *gorm.DB, audit auditTxAppender, cause domain.UnconfirmedPurgeWithdrawal, sql string, args ...any) (int64, error) {
	var rows []struct{ ID, OrganizationID uuid.UUID }
	if err := tx.Raw(sql+` RETURNING id, organization_id`, args...).Scan(&rows).Error; err != nil {
		return 0, err
	}
	// Each append holds its organisation's chain until the commit: always in the
	// same order, so two of these never wait on each other.
	sort.Slice(rows, func(i, j int) bool {
		return rows[i].OrganizationID.String() < rows[j].OrganizationID.String()
	})
	for _, row := range rows {
		if err := audit.AppendTx(ctx, tx, domain.UnconfirmedPurgeWithdrawnEvent(row.OrganizationID, row.ID, cause)); err != nil {
			return 0, fmt.Errorf("audit: %w", err)
		}
	}
	return int64(len(rows)), nil
}

// confirmUserEmail records, inside tx, that the account's address is proved. It
// is a no-op on an account with nothing to confirm. The links still out are
// spent, and a deletion scheduled because nobody confirmed is withdrawn in the
// same commit; the purge reads the request again, locked, before it starts.
func confirmUserEmail(ctx context.Context, tx *gorm.DB, audit auditTxAppender, userID uuid.UUID, now time.Time) error {
	// Raw SQL: the column is create-only in the model, so that saving a user read
	// a moment earlier cannot put an old value back.
	// tenant: an account is global; the update is pinned to it by id.
	res := tx.Exec(`UPDATE users SET email_unconfirmed_since = NULL, updated_at = ?
		WHERE id = ? AND email_unconfirmed_since IS NOT NULL`, now, userID)
	if res.Error != nil || res.RowsAffected == 0 {
		return res.Error
	}
	if err := spendVerificationTokens(tx, userID, now); err != nil {
		return err
	}
	db := tenantguard.CrossTenant(tx, "withdraws the deletion the unconfirmed-account sweep requested for this user, by id")
	_, err := withdrawUnconfirmedPurges(ctx, db, audit, domain.PurgeWithdrawnEmailConfirmed,
		`UPDATE org_deletion_requests SET status = ?, canceled_at = ?
		WHERE requested_by = ? AND status = ? AND reason = ? AND locked_at IS NULL`,
		domain.DeletionCanceled, now, userID, domain.DeletionPending, domain.OrgDeletionReasonEmailUnconfirmed)
	return err
}

func spendVerificationTokens(tx *gorm.DB, userID uuid.UUID, now time.Time) error {
	// tenant: no tenant_id on this table; keyed by the user's id.
	return tx.Model(&domain.EmailVerificationToken{}).
		Where("user_id = ? AND used_at IS NULL", userID).
		Update("used_at", now).Error
}
