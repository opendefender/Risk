// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/opendefender/openrisk/internal/domain"
)

// GormEmailChangeRepository stores account email-change requests (#1916).
//
// No tenant predicate, on purpose: users has no tenant_id (an account's email
// is global), so email_change_tokens has none either. Every query is keyed by
// the signed-in user's id, or by the token hash (256 bits, stored hashed, bound
// to one user) on the public confirmation.
type GormEmailChangeRepository struct {
	db *gorm.DB
	// audit records the withdrawal of a scheduled deletion, when the new address
	// is the account's first proved one (#2018).
	audit auditTxAppender
}

// NewGormEmailChangeRepository builds the repository.
func NewGormEmailChangeRepository(db *gorm.DB) *GormEmailChangeRepository {
	return &GormEmailChangeRepository{db: db, audit: NewGormAuditChainRepository(db)}
}

// Reserve records a request against the user's hourly budget, atomically.
//
// One transaction: lock the user's row (FOR UPDATE), count the user's requests
// since `since`, and insert the token only when fewer than max exist. Two
// concurrent requests of the same user serialise on the lock, so the count and
// the insert cannot interleave and the sixth request of the hour is always
// refused. With replacePending the user's earlier unused tokens are spent
// first, in the same transaction, so a failure never leaves two live links.
func (r *GormEmailChangeRepository) Reserve(ctx context.Context, token *domain.EmailChangeToken, max int, since time.Time, replacePending bool) (bool, error) {
	if token.ID == uuid.Nil {
		token.ID = uuid.New()
	}
	allowed := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var locked domain.User
		// tenant: users has no tenant_id; the lock is on the requesting user's own row, by id.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id").Where("id = ?", token.UserID).Take(&locked).Error; err != nil {
			return err
		}
		var n int64
		// tenant: no tenant_id on this table; keyed by the user's id.
		if err := tx.Model(&domain.EmailChangeToken{}).
			Where("user_id = ? AND created_at >= ?", token.UserID, since).
			Count(&n).Error; err != nil {
			return err
		}
		if n >= int64(max) {
			return nil
		}
		if replacePending {
			// tenant: users and this table carry no tenant_id; keyed by the user's id.
			if err := tx.Model(&domain.EmailChangeToken{}).
				Where("user_id = ? AND used_at IS NULL", token.UserID).
				Update("used_at", time.Now()).Error; err != nil {
				return err
			}
		}
		if err := tx.Create(token).Error; err != nil {
			return err
		}
		allowed = true
		return nil
	})
	return allowed, err
}

// SpendPendingForUser spends every unused token of a user: a password reset or
// change cancels the email changes requested with the old credentials.
func (r *GormEmailChangeRepository) SpendPendingForUser(ctx context.Context, userID uuid.UUID) error {
	// tenant: no tenant_id on this table; keyed by the user's id.
	return r.db.WithContext(ctx).Model(&domain.EmailChangeToken{}).
		Where("user_id = ? AND used_at IS NULL", userID).
		Update("used_at", time.Now()).Error
}

// FindByTokenHash returns the request in any state, or (nil, nil) on a miss.
func (r *GormEmailChangeRepository) FindByTokenHash(ctx context.Context, tokenHash string) (*domain.EmailChangeToken, error) {
	if tokenHash == "" {
		return nil, nil
	}
	var t domain.EmailChangeToken
	// tenant: no tenant_id on this table; the token hash is the key and is bound to one user.
	err := r.db.WithContext(ctx).Where("token_hash = ?", tokenHash).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// Apply runs the confirmation in one transaction: claim the token (conditional
// update on used_at IS NULL and the window), re-check the address is free,
// update users.email, write the audit entry.
//
// A taken address commits the claim alone: the token stays spent, users.email is
// untouched, and EmailChangeAddressTaken is returned. A lost claim, an inactive
// or missing account writes nothing.
func (r *GormEmailChangeRepository) Apply(ctx context.Context, in domain.EmailChangeApplication) (domain.EmailChangeOutcome, string, error) {
	outcome, oldEmail, err := r.apply(ctx, in)
	if err != nil && isUniqueViolation(err) {
		// The address was taken between our check and the update: the transaction
		// rolled back, so spend the token on its own. Same answer as a taken
		// address found by the check.
		_ = r.claimOnly(ctx, in)
		return domain.EmailChangeAddressTaken, "", nil
	}
	return outcome, oldEmail, err
}

func (r *GormEmailChangeRepository) apply(ctx context.Context, in domain.EmailChangeApplication) (domain.EmailChangeOutcome, string, error) {
	outcome := domain.EmailChangeTokenLost
	var oldEmail string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		// tenant: no tenant_id on this table; id and user_id pin the one row.
		claim := tx.Model(&domain.EmailChangeToken{}).
			Where("id = ? AND user_id = ? AND used_at IS NULL AND expires_at > ?", in.TokenID, in.UserID, now).
			Update("used_at", now)
		if claim.Error != nil {
			return claim.Error
		}
		if claim.RowsAffected != 1 {
			return nil
		}

		// Lock the account row: the address it holds now is the "old" one.
		var user domain.User
		// tenant: users has no tenant_id; the account is the signed-in user's own, by id.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND is_active = ?", in.UserID, true).
			Take(&user).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// Account gone or disabled: undo the claim too.
				outcome = domain.EmailChangeTokenLost
				return errAbortEmailChange
			}
			return err
		}
		oldEmail = user.Email

		// Free for this account? Case-insensitive, soft-deleted rows included: the
		// unique index spans them.
		var taken int64
		// tenant: users has no tenant_id; email is global, excluding the account itself.
		if err := tx.Unscoped().Model(&domain.User{}).
			Where("LOWER(email) = ? AND id <> ?", in.NewEmail, in.UserID).
			Count(&taken).Error; err != nil {
			return err
		}
		if taken > 0 {
			outcome = domain.EmailChangeAddressTaken
			return nil // commit the claim: the token stays spent
		}

		// tenant: users has no tenant_id; the update is pinned to the account by id.
		if err := tx.Model(&domain.User{}).
			Where("id = ?", in.UserID).
			Updates(map[string]any{"email": in.NewEmail, "updated_at": now}).Error; err != nil {
			return err
		}
		// Reset links issued to the old address must not outlive it: whoever still
		// reads that mailbox could otherwise take the account by resetting the
		// password after the change.
		// tenant: no tenant_id on this table; keyed by the account's user_id.
		if err := tx.Model(&domain.PasswordResetToken{}).
			Where("user_id = ? AND used_at IS NULL", in.UserID).
			Update("used_at", now).Error; err != nil {
			return err
		}
		// The link was opened from the new mailbox: that address is proved, whether
		// or not the sign-up one ever was (#1869). After the audited write above, not
		// before: this may hold the organisation's audit chain until the commit, and
		// the audit plugin appends on another connection (#2018).
		if err := confirmUserEmail(ctx, tx, r.audit, in.UserID, now); err != nil {
			return err
		}
		if in.Audit != nil {
			// The entry names both addresses by keyed hash only (HMAC under the
			// server key), never in the clear: enough to tell two changes apart,
			// useless to someone holding the trail and a list of candidates. The
			// failure_reason column carries this detail on a successful entry.
			detail := "old_email_hash=" + domain.HashEmailForReset(oldEmail) + " new_email_hash=" + domain.HashEmailForReset(in.NewEmail)
			in.Audit.FailureReason = &detail
			if err := tx.Create(in.Audit).Error; err != nil {
				return err
			}
		}
		outcome = domain.EmailChangeApplied
		return nil
	})
	if errors.Is(err, errAbortEmailChange) {
		return domain.EmailChangeTokenLost, "", nil
	}
	if err != nil {
		return 0, "", err
	}
	if outcome != domain.EmailChangeApplied {
		oldEmail = ""
	}
	return outcome, oldEmail, nil
}

func (r *GormEmailChangeRepository) claimOnly(ctx context.Context, in domain.EmailChangeApplication) error {
	now := time.Now()
	// tenant: no tenant_id on this table; id and user_id pin the one row.
	return r.db.WithContext(ctx).Model(&domain.EmailChangeToken{}).
		Where("id = ? AND user_id = ? AND used_at IS NULL", in.TokenID, in.UserID).
		Update("used_at", now).Error
}

// DeleteExpiredBefore deletes requests whose link expired before `before`.
// A row is read only inside the hourly cap's window and its link's life; past
// both it holds nothing but a pending address. Global by design: no tenant_id.
func (r *GormEmailChangeRepository) DeleteExpiredBefore(ctx context.Context, before time.Time) (int64, error) {
	// tenant: no tenant_id on this table; the purge is global by design.
	res := r.db.WithContext(ctx).Where("expires_at < ?", before).Delete(&domain.EmailChangeToken{})
	return res.RowsAffected, res.Error
}

var errAbortEmailChange = errors.New("email change aborted")
