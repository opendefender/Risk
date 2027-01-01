// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// #1869 — row locks, the create-only column and the sweep's joins only exist on
// PostgreSQL, so these run against a migrated DATABASE_URL.
func verificationDB(t *testing.T) (*gorm.DB, *GormEmailVerificationRepository) {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL not set")
	}
	db, err := testdb.Open(t, postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(20)
	return db, NewGormEmailVerificationRepository(db)
}

// signUp stores an unconfirmed account that owns an organisation, as sign-up
// does, `age` ago.
func signUp(t *testing.T, db *gorm.DB, age time.Duration) (*domain.User, *domain.Organization) {
	t.Helper()
	at := time.Now().Add(-age)
	id, orgID := uuid.New(), uuid.New()
	short := strings.ReplaceAll(id.String(), "-", "")[:12]
	org := &domain.Organization{ID: orgID, Name: "Org " + short, Slug: "org-" + short, OwnerID: id, IsActive: true}
	user := &domain.User{
		ID: id, Email: short + "@example.test", Username: short, FullName: "Awa", Password: "x",
		IsActive: true, DefaultOrgID: &orgID, EmailUnconfirmedSince: &at,
	}
	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		if err := tx.Create(org).Error; err != nil {
			return err
		}
		return tx.Create(&domain.OrganizationMember{
			ID: uuid.New(), OrganizationID: orgID, UserID: id, Role: domain.RoleRoot, IsActive: true,
		}).Error
	}))
	t.Cleanup(func() {
		db.Exec(`DELETE FROM org_deletion_requests WHERE organization_id = ?`, orgID)
		db.Exec(`DELETE FROM email_verification_tokens WHERE user_id = ?`, id)
		db.Exec(`DELETE FROM organization_members WHERE organization_id = ?`, orgID)
		db.Exec(`UPDATE users SET default_org_id = NULL WHERE id = ?`, id)
		db.Exec(`DELETE FROM organizations WHERE id = ?`, orgID)
		db.Exec(`DELETE FROM users WHERE id = ?`, id)
	})
	return user, org
}

func reserve(t *testing.T, repo *GormEmailVerificationRepository, userID uuid.UUID, ttl time.Duration) (string, domain.EmailVerificationReservation) {
	t.Helper()
	hash := strings.ReplaceAll(uuid.NewString()+uuid.NewString(), "-", "")
	outcome, err := repo.Reserve(context.Background(), &domain.EmailVerificationToken{
		UserID: userID, TokenHash: hash, ExpiresAt: time.Now().Add(ttl),
	}, domain.EmailVerificationMaxPerHour, time.Now().Add(-time.Hour))
	require.NoError(t, err)
	return hash, outcome
}

func TestEmailVerification_ALinkWorksOnce_Postgres(t *testing.T) {
	db, repo := verificationDB(t)
	ctx := context.Background()
	user, _ := signUp(t, db, 0)

	ok, err := repo.EmailConfirmed(ctx, user.ID)
	require.NoError(t, err)
	assert.False(t, ok)

	replaced, _ := reserve(t, repo, user.ID, time.Hour)
	link, outcome := reserve(t, repo, user.ID, time.Hour)
	require.Equal(t, domain.EmailVerificationReserved, outcome)
	got, err := repo.Confirm(ctx, replaced, nil)
	require.NoError(t, err)
	assert.Nil(t, got, "a newer link replaces the earlier ones")

	var wins atomic.Int32
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			u, err := repo.Confirm(ctx, link, nil)
			assert.NoError(t, err)
			if u != nil {
				wins.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()
	assert.EqualValues(t, 1, wins.Load())

	ok, err = repo.EmailConfirmed(ctx, user.ID)
	require.NoError(t, err)
	assert.True(t, ok)

	_, outcome = reserve(t, repo, user.ID, time.Hour)
	assert.Equal(t, domain.EmailVerificationNotNeeded, outcome)

	// user still holds the old state in memory: saving it must not bring it back.
	require.NotNil(t, user.EmailUnconfirmedSince)
	require.NoError(t, db.Save(user).Error)
	ok, err = repo.EmailConfirmed(ctx, user.ID)
	require.NoError(t, err)
	assert.True(t, ok, "a stale save must not unconfirm the account")
}

func TestEmailVerification_LinksThatConfirmNothing_Postgres(t *testing.T) {
	db, repo := verificationDB(t)
	ctx := context.Background()

	refused := func(t *testing.T, hash string, id uuid.UUID) {
		t.Helper()
		u, err := repo.Confirm(ctx, hash, nil)
		require.NoError(t, err)
		assert.Nil(t, u)
		ok, err := repo.EmailConfirmed(ctx, id)
		require.NoError(t, err)
		assert.False(t, ok)
	}
	t.Run("expired", func(t *testing.T) {
		user, _ := signUp(t, db, 0)
		link, _ := reserve(t, repo, user.ID, -time.Second)
		refused(t, link, user.ID)
	})
	t.Run("sent to an address the account no longer holds", func(t *testing.T) {
		user, _ := signUp(t, db, 0)
		link, _ := reserve(t, repo, user.ID, time.Hour)
		require.NoError(t, db.Exec(`UPDATE users SET email = ? WHERE id = ?`, "moved-"+user.Email, user.ID).Error)
		refused(t, link, user.ID)
	})
	t.Run("disabled account", func(t *testing.T) {
		user, _ := signUp(t, db, 0)
		link, _ := reserve(t, repo, user.ID, time.Hour)
		require.NoError(t, db.Exec(`UPDATE users SET is_active = false WHERE id = ?`, user.ID).Error)
		refused(t, link, user.ID)
	})
	t.Run("unknown account", func(t *testing.T) {
		_, err := repo.EmailConfirmed(ctx, uuid.New())
		require.Error(t, err, "an unknown account is never a yes")
	})
}

func TestEmailVerification_HourlyBudgetHoldsUnderConcurrency_Postgres(t *testing.T) {
	db, repo := verificationDB(t)
	user, _ := signUp(t, db, 0)
	var stored atomic.Int32
	var wg sync.WaitGroup
	for range 15 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			outcome, err := repo.Reserve(context.Background(), &domain.EmailVerificationToken{
				UserID: user.ID, TokenHash: strings.ReplaceAll(uuid.NewString()+uuid.NewString(), "-", ""),
				ExpiresAt: time.Now().Add(time.Hour),
			}, domain.EmailVerificationMaxPerHour, time.Now().Add(-time.Hour))
			assert.NoError(t, err)
			if outcome == domain.EmailVerificationReserved {
				stored.Add(1)
			}
		}()
	}
	wg.Wait()
	assert.EqualValues(t, domain.EmailVerificationMaxPerHour, stored.Load())
}

func TestEmailVerification_SweepPicksOnlyAbandonedAccounts_Postgres(t *testing.T) {
	db, repo := verificationDB(t)
	ctx := context.Background()
	const day = 24 * time.Hour
	before := time.Now().Add(-23 * day)

	abandoned, abandonedOrg := signUp(t, db, 40*day)
	recent, _ := signUp(t, db, 2*day)
	returned, _ := signUp(t, db, 40*day)
	require.NoError(t, db.Exec(`UPDATE users SET last_login = now() WHERE id = ?`, returned.ID).Error)
	// Signed in with MFA, then out: no last_login, no session row left (#1869).
	signedOut, _ := signUp(t, db, 40*day)
	require.NoError(t, db.Exec(`UPDATE users SET unconfirmed_seen_at = now() WHERE id = ?`, signedOut.ID).Error)
	shared, sharedOrg := signUp(t, db, 40*day)
	colleague, _ := signUp(t, db, 0)
	require.NoError(t, db.Create(&domain.OrganizationMember{
		ID: uuid.New(), OrganizationID: sharedOrg.ID, UserID: colleague.ID, Role: domain.RoleUser, IsActive: true,
	}).Error)
	confirmed, _ := signUp(t, db, 40*day)
	require.NoError(t, repo.ConfirmByMailbox(ctx, confirmed.ID))

	listed := func() map[uuid.UUID]domain.UnconfirmedAccount {
		rows, err := repo.ListAbandoned(ctx, before, 1000)
		require.NoError(t, err)
		out := map[uuid.UUID]domain.UnconfirmedAccount{}
		for _, r := range rows {
			out[r.UserID] = r
		}
		return out
	}
	got := listed()
	require.Contains(t, got, abandoned.ID)
	assert.Equal(t, abandonedOrg.ID, got[abandoned.ID].OrganizationID)
	for name, id := range map[string]uuid.UUID{
		"recent": recent.ID, "signed in since": returned.ID, "used and signed out": signedOut.ID, "has a colleague": shared.ID, "confirmed": confirmed.ID,
	} {
		assert.NotContains(t, got, id, name)
	}

	status := func() string {
		var s string
		require.NoError(t, db.Raw(`SELECT status FROM org_deletion_requests WHERE organization_id = ? ORDER BY created_at DESC LIMIT 1`, abandonedOrg.ID).Scan(&s).Error)
		return s
	}
	at := time.Now().Add(domain.UnconfirmedAccountNotice)
	warned := func() error { return nil }
	ok, err := repo.SchedulePurge(ctx, got[abandoned.ID], before, at, warned)
	require.NoError(t, err)
	assert.True(t, ok)
	ok, err = repo.SchedulePurge(ctx, got[abandoned.ID], before, at, warned)
	require.NoError(t, err)
	assert.False(t, ok, "one deletion, one notice")
	assert.NotContains(t, listed(), abandoned.ID)

	// Nothing moved: the deletion stands.
	_, err = repo.WithdrawPurges(ctx, false, time.Now())
	require.NoError(t, err)
	assert.Equal(t, string(domain.DeletionPending), status())

	// The owner opens a session: withdrawn.
	require.NoError(t, db.Exec(`UPDATE users SET unconfirmed_seen_at = ? WHERE id = ?`, time.Now().Add(time.Second), abandoned.ID).Error)
	_, err = repo.WithdrawPurges(ctx, false, time.Now())
	require.NoError(t, err)
	assert.Equal(t, string(domain.DeletionCanceled), status())

	ok, err = repo.SchedulePurge(ctx, got[abandoned.ID], before, at, warned)
	require.NoError(t, err)
	assert.False(t, ok, "used since it was listed")

	// The warning could not be sent: nothing is recorded.
	require.NoError(t, db.Exec(`UPDATE users SET unconfirmed_seen_at = NULL WHERE id = ?`, abandoned.ID).Error)
	ok, err = repo.SchedulePurge(ctx, got[abandoned.ID], before, at, func() error { return errors.New("smtp down") })
	require.Error(t, err)
	assert.False(t, ok)
	var pending int64
	require.NoError(t, db.Raw(`SELECT count(*) FROM org_deletion_requests WHERE requested_by = ? AND status = 'pending'`, abandoned.ID).Scan(&pending).Error)
	assert.Zero(t, pending)

	// Scheduled again, then the link is opened: withdrawn in the same commit.
	ok, err = repo.SchedulePurge(ctx, got[abandoned.ID], before, at, warned)
	require.NoError(t, err)
	require.True(t, ok)
	link, _ := reserve(t, repo, abandoned.ID, time.Hour)
	u, err := repo.Confirm(ctx, link, nil)
	require.NoError(t, err)
	require.NotNil(t, u)
	assert.Equal(t, string(domain.DeletionCanceled), status())

	ok, err = repo.SchedulePurge(ctx, got[abandoned.ID], before, at, warned)
	require.NoError(t, err)
	assert.False(t, ok, "confirmed since it was listed")
}

// A deletion the owner asked for is never touched by the sweep.
func TestEmailVerification_WithdrawLeavesOwnerRequests_Postgres(t *testing.T) {
	db, repo := verificationDB(t)
	user, org := signUp(t, db, 0)
	require.NoError(t, db.Create(&domain.OrgDeletionRequest{
		ID: uuid.New(), OrganizationID: org.ID, RequestedBy: user.ID, Status: domain.DeletionPending,
		Reason: "closing down", ScheduledPurgeAt: time.Now().Add(time.Hour),
	}).Error)
	_, err := repo.WithdrawPurges(context.Background(), true, time.Now())
	require.NoError(t, err)
	require.NoError(t, repo.ConfirmByMailbox(context.Background(), user.ID))
	var s string
	require.NoError(t, db.Raw(`SELECT status FROM org_deletion_requests WHERE organization_id = ?`, org.ID).Scan(&s).Error)
	assert.Equal(t, string(domain.DeletionPending), s)
}
