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
}

// NewGormEmailChangeRepository builds the repository.
func NewGormEmailChangeRepository(db *gorm.DB) *GormEmailChangeRepository {
	return &GormEmailChangeRepository{db: db}
}

// CreateReplacingPending spends the user's earlier unused tokens and inserts the
// new one, in one transaction, so a failure never leaves two live links.
func (r *GormEmailChangeRepository) CreateReplacingPending(ctx context.Context, token *domain.EmailChangeToken) error {
	if token.ID == uuid.Nil {
		token.ID = uuid.New()
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// tenant: users and this table carry no tenant_id; keyed by the user's id.
		if err := tx.Model(&domain.EmailChangeToken{}).
			Where("user_id = ? AND used_at IS NULL", token.UserID).
			Update("used_at", time.Now()).Error; err != nil {
			return err
		}
		return tx.Create(token).Error
	})
}

// CountRecentForUser counts the user's requests since a time: the per-user cap.
func (r *GormEmailChangeRepository) CountRecentForUser(ctx context.Context, userID uuid.UUID, since time.Time) (int64, error) {
	var n int64
	// tenant: no tenant_id on this table; keyed by the user's id.
	err := r.db.WithContext(ctx).Model(&domain.EmailChangeToken{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Count(&n).Error
	return n, err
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
		if in.Audit != nil {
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
