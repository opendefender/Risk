// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/testsupport/sqliteschema"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

type emailChangeFixture struct {
	db   *gorm.DB
	repo *GormEmailChangeRepository
	ctx  context.Context
}

func newEmailChangeFixture(t *testing.T) *emailChangeFixture {
	t.Helper()
	// A shared in-memory database with one connection, so the transactions of
	// the concurrency test serialise the way row locks do on Postgres.
	db, err := testdb.Open(t, sqlite.Open("file:emailchange"+uuid.NewString()+"?mode=memory&cache=shared"),
		&gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	for table, model := range map[string]any{
		"users":                 &domain.User{},
		"email_change_tokens":   &domain.EmailChangeToken{},
		"auth_audit_logs":       &domain.AuthAuditLog{},
		"password_reset_tokens": &domain.PasswordResetToken{},
	} {
		if err := db.Exec(`CREATE TABLE ` + table + ` (id TEXT PRIMARY KEY)`).Error; err != nil {
			t.Fatal(err)
		}
		if err := sqliteschema.Reconcile(db, table, model); err != nil {
			t.Fatal(err)
		}
	}
	return &emailChangeFixture{db: db, repo: NewGormEmailChangeRepository(db), ctx: context.Background()}
}

func (f *emailChangeFixture) user(t *testing.T, email string, active bool) *domain.User {
	t.Helper()
	u := &domain.User{ID: uuid.New(), Email: email, Username: email, IsActive: active}
	if err := f.db.Create(u).Error; err != nil {
		t.Fatal(err)
	}
	if !active {
		// default:true would turn the zero value into true on insert.
		if err := f.db.Model(u).Update("is_active", false).Error; err != nil {
			t.Fatal(err)
		}
	}
	return u
}

func (f *emailChangeFixture) token(t *testing.T, userID uuid.UUID, newEmail string, ttl time.Duration) *domain.EmailChangeToken {
	t.Helper()
	tok := &domain.EmailChangeToken{
		UserID: userID, NewEmail: newEmail, TokenHash: domain.HashResetToken(uuid.NewString()),
		ExpiresAt: time.Now().Add(ttl),
	}
	if ok, err := f.repo.Reserve(f.ctx, tok, 1000, time.Now().Add(-time.Hour), true); err != nil || !ok {
		t.Fatalf("Reserve: %v %v", ok, err)
	}
	return tok
}

func (f *emailChangeFixture) emailOf(t *testing.T, id uuid.UUID) string {
	t.Helper()
	var u domain.User
	if err := f.db.First(&u, "id = ?", id).Error; err != nil {
		t.Fatal(err)
	}
	return u.Email
}

func (f *emailChangeFixture) apply(tok *domain.EmailChangeToken) (domain.EmailChangeOutcome, string, error) {
	uid := tok.UserID
	return f.repo.Apply(f.ctx, domain.EmailChangeApplication{
		TokenID: tok.ID, UserID: tok.UserID, NewEmail: tok.NewEmail,
		Audit: &domain.AuthAuditLog{UserID: &uid, Action: "email_change", Success: true, CreatedAt: time.Now()},
	})
}

func (f *emailChangeFixture) auditCount(t *testing.T) int64 {
	t.Helper()
	var n int64
	if err := f.db.Model(&domain.AuthAuditLog{}).Where("action = ?", "email_change").Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestEmailChangeRepository_ApplyMovesTheAddressAndAuditsInOneCommit(t *testing.T) {
	f := newEmailChangeFixture(t)
	u := f.user(t, "old@example.org", true)
	tok := f.token(t, u.ID, "new@example.org", time.Hour)

	out, old, err := f.apply(tok)
	if err != nil || out != domain.EmailChangeApplied || old != "old@example.org" {
		t.Fatalf("Apply: %v %q %v", out, old, err)
	}
	if got := f.emailOf(t, u.ID); got != "new@example.org" {
		t.Fatalf("email: %s", got)
	}
	if f.auditCount(t) != 1 {
		t.Fatal("one audit entry must be written with the change")
	}
	// Single use.
	if out, _, _ := f.apply(tok); out != domain.EmailChangeTokenLost {
		t.Fatalf("second use: %v", out)
	}
	if f.auditCount(t) != 1 {
		t.Fatal("a refused use writes no audit entry")
	}
}

func TestEmailChangeRepository_ApplyRefusesExpiredAndUnknownTokens(t *testing.T) {
	f := newEmailChangeFixture(t)
	u := f.user(t, "old@example.org", true)
	expired := f.token(t, u.ID, "new@example.org", -time.Minute)
	if out, _, err := f.apply(expired); err != nil || out != domain.EmailChangeTokenLost {
		t.Fatalf("expired: %v %v", out, err)
	}
	// A token id of another user never matches: the claim is pinned to user_id.
	other := f.user(t, "other@example.org", true)
	tok := f.token(t, u.ID, "new@example.org", time.Hour)
	tok.UserID = other.ID
	if out, _, _ := f.apply(tok); out != domain.EmailChangeTokenLost {
		t.Fatalf("foreign user: %v", out)
	}
	if f.emailOf(t, u.ID) != "old@example.org" || f.emailOf(t, other.ID) != "other@example.org" {
		t.Fatal("no address may change")
	}
}

func TestEmailChangeRepository_ApplyOnInactiveUserRollsTheClaimBack(t *testing.T) {
	f := newEmailChangeFixture(t)
	u := f.user(t, "old@example.org", false)
	tok := f.token(t, u.ID, "new@example.org", time.Hour)
	out, _, err := f.apply(tok)
	if err != nil || out != domain.EmailChangeTokenLost {
		t.Fatalf("Apply: %v %v", out, err)
	}
	got, _ := f.repo.FindByTokenHash(f.ctx, tok.TokenHash)
	if got == nil || got.UsedAt != nil {
		t.Fatal("an inactive account must not burn the token")
	}
}

func TestEmailChangeRepository_ApplyWhenAddressTakenKeepsTheTokenSpent(t *testing.T) {
	f := newEmailChangeFixture(t)
	u := f.user(t, "old@example.org", true)
	tok := f.token(t, u.ID, "race@example.org", time.Hour)
	f.user(t, "Race@Example.org", true) // taken meanwhile, other casing

	out, _, err := f.apply(tok)
	if err != nil || out != domain.EmailChangeAddressTaken {
		t.Fatalf("Apply: %v %v", out, err)
	}
	if f.emailOf(t, u.ID) != "old@example.org" {
		t.Fatal("the address must not change")
	}
	got, _ := f.repo.FindByTokenHash(f.ctx, tok.TokenHash)
	if got == nil || got.UsedAt == nil {
		t.Fatal("the token stays spent")
	}
	if f.auditCount(t) != 0 {
		t.Fatal("no change, no audit entry")
	}
}

func TestEmailChangeRepository_ConcurrentApplyWinsOnce(t *testing.T) {
	f := newEmailChangeFixture(t)
	u := f.user(t, "old@example.org", true)
	tok := f.token(t, u.ID, "new@example.org", time.Hour)
	var wg sync.WaitGroup
	var mu sync.Mutex
	applied := 0
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if out, _, err := f.apply(tok); err == nil && out == domain.EmailChangeApplied {
				mu.Lock()
				applied++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if applied != 1 || f.auditCount(t) != 1 {
		t.Fatalf("exactly one apply may win: applied=%d audits=%d", applied, f.auditCount(t))
	}
}

func TestEmailChangeRepository_ReserveSpendsEarlierTokensOfThatUserOnly(t *testing.T) {
	f := newEmailChangeFixture(t)
	a := f.user(t, "a@example.org", true)
	b := f.user(t, "b@example.org", true)
	a1 := f.token(t, a.ID, "a1@example.org", time.Hour)
	b1 := f.token(t, b.ID, "b1@example.org", time.Hour)
	a2 := f.token(t, a.ID, "a2@example.org", time.Hour)

	for tok, wantSpent := range map[*domain.EmailChangeToken]bool{a1: true, b1: false, a2: false} {
		got, _ := f.repo.FindByTokenHash(f.ctx, tok.TokenHash)
		if got == nil || (got.UsedAt != nil) != wantSpent {
			t.Fatalf("%s: spent=%v want %v", tok.NewEmail, got != nil && got.UsedAt != nil, wantSpent)
		}
	}
}

func (f *emailChangeFixture) count(t *testing.T, userID uuid.UUID) int64 {
	t.Helper()
	var n int64
	if err := f.db.Model(&domain.EmailChangeToken{}).Where("user_id = ?", userID).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func TestEmailChangeRepository_ReserveEnforcesTheCapPerUser(t *testing.T) {
	f := newEmailChangeFixture(t)
	a := f.user(t, "a@example.org", true)
	b := f.user(t, "b@example.org", true)
	since := time.Now().Add(-time.Hour)
	reserve := func(uid uuid.UUID, replace bool, used bool) bool {
		tok := &domain.EmailChangeToken{UserID: uid, NewEmail: "x@example.org", TokenHash: domain.HashResetToken(uuid.NewString()), ExpiresAt: time.Now().Add(time.Hour)}
		if used {
			now := time.Now()
			tok.UsedAt, tok.ExpiresAt = &now, now
		}
		ok, err := f.repo.Reserve(f.ctx, tok, 5, since, replace)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	for i := 0; i < 5; i++ {
		// Mixed outcomes: live requests and refused (spent) attempts both count.
		if !reserve(a.ID, i%2 == 0, i%2 == 1) {
			t.Fatalf("request %d must be allowed", i+1)
		}
	}
	if reserve(a.ID, true, false) || f.count(t, a.ID) != 5 {
		t.Fatalf("the sixth must be refused and write nothing: %d rows", f.count(t, a.ID))
	}
	if !reserve(b.ID, true, false) {
		t.Fatal("another user's budget is separate")
	}
}

func TestEmailChangeRepository_ReserveConcurrentRequestsNeverExceedTheCap(t *testing.T) {
	f := newEmailChangeFixture(t)
	u := f.user(t, "a@example.org", true)
	var wg sync.WaitGroup
	var mu sync.Mutex
	allowed := 0
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tok := &domain.EmailChangeToken{UserID: u.ID, NewEmail: "x@example.org", TokenHash: domain.HashResetToken(uuid.NewString()), ExpiresAt: time.Now().Add(time.Hour)}
			if ok, err := f.repo.Reserve(f.ctx, tok, 5, time.Now().Add(-time.Hour), true); err == nil && ok {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if allowed != 5 || f.count(t, u.ID) != 5 {
		t.Fatalf("exactly 5 may pass: allowed=%d rows=%d", allowed, f.count(t, u.ID))
	}
}

func TestEmailChangeRepository_SpendPendingForUserSpendsThatUsersOnly(t *testing.T) {
	f := newEmailChangeFixture(t)
	a := f.user(t, "a@example.org", true)
	b := f.user(t, "b@example.org", true)
	ta := f.token(t, a.ID, "a1@example.org", time.Hour)
	tb := f.token(t, b.ID, "b1@example.org", time.Hour)
	if err := f.repo.SpendPendingForUser(f.ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.repo.FindByTokenHash(f.ctx, ta.TokenHash); got.UsedAt == nil {
		t.Fatal("a's pending link must be spent")
	}
	if got, _ := f.repo.FindByTokenHash(f.ctx, tb.TokenHash); got.UsedAt != nil {
		t.Fatal("b's link must be untouched")
	}
	if out, _, _ := f.apply(ta); out != domain.EmailChangeTokenLost {
		t.Fatalf("a spent link cannot be applied: %v", out)
	}
}

func TestEmailChangeRepository_ApplySpendsResetLinksAndAuditsHashesOnly(t *testing.T) {
	f := newEmailChangeFixture(t)
	u := f.user(t, "old@example.org", true)
	other := f.user(t, "other@example.org", true)
	mk := func(uid uuid.UUID) string {
		h := domain.HashResetToken(uuid.NewString())
		if err := f.db.Create(&domain.PasswordResetToken{ID: uuid.New(), EmailHash: "h", UserID: &uid, TokenHash: &h, ExpiresAt: time.Now().Add(time.Hour)}).Error; err != nil {
			t.Fatal(err)
		}
		return h
	}
	mine, theirs := mk(u.ID), mk(other.ID)
	tok := f.token(t, u.ID, "new@example.org", time.Hour)
	if out, _, err := f.apply(tok); err != nil || out != domain.EmailChangeApplied {
		t.Fatalf("Apply: %v %v", out, err)
	}
	var m, o domain.PasswordResetToken
	f.db.First(&m, "token_hash = ?", mine)
	f.db.First(&o, "token_hash = ?", theirs)
	if m.UsedAt == nil {
		t.Fatal("a reset link issued to the old address must be spent")
	}
	// Through the reset flow's own lookup: the link is no longer usable, so the
	// reset confirmation answers with the generic invalid-token error.
	if rec, err := NewGormPasswordResetRepository(f.db).FindByTokenHash(f.ctx, mine); err != nil || rec == nil || rec.IsUsable() {
		t.Fatalf("the reset link must be refused after the email change: %+v %v", rec, err)
	}
	if o.UsedAt != nil {
		t.Fatal("another account's reset link must be untouched")
	}
	var entry domain.AuthAuditLog
	if err := f.db.First(&entry, "action = ?", "email_change").Error; err != nil {
		t.Fatal(err)
	}
	if entry.FailureReason == nil || strings.Contains(*entry.FailureReason, "example.org") ||
		!strings.Contains(*entry.FailureReason, domain.HashEmailForReset("old@example.org")) ||
		!strings.Contains(*entry.FailureReason, domain.HashEmailForReset("new@example.org")) {
		t.Fatalf("the entry must carry keyed hashes of both addresses and no plain address: %v", entry.FailureReason)
	}
}

func TestEmailChangeRepository_FindAndPurge(t *testing.T) {
	f := newEmailChangeFixture(t)
	u := f.user(t, "a@example.org", true)
	if got, err := f.repo.FindByTokenHash(f.ctx, "unknown"); got != nil || err != nil {
		t.Fatalf("a miss is (nil, nil): %v %v", got, err)
	}
	if got, err := f.repo.FindByTokenHash(f.ctx, ""); got != nil || err != nil {
		t.Fatalf("an empty hash finds nothing: %v %v", got, err)
	}
	old := f.token(t, u.ID, "old@example.org", -3*time.Hour)
	live := f.token(t, u.ID, "live@example.org", time.Hour)
	n, err := f.repo.DeleteExpiredBefore(f.ctx, time.Now().Add(-time.Hour))
	if err != nil || n != 1 {
		t.Fatalf("purge: %d %v", n, err)
	}
	if got, _ := f.repo.FindByTokenHash(f.ctx, old.TokenHash); got != nil {
		t.Fatal("the expired row must be gone")
	}
	if got, _ := f.repo.FindByTokenHash(f.ctx, live.TokenHash); got == nil {
		t.Fatal("the live row must stay")
	}
}
