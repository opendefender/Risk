// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package repository

import (
	"context"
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
		"users":               &domain.User{},
		"email_change_tokens": &domain.EmailChangeToken{},
		"auth_audit_logs":     &domain.AuthAuditLog{},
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
	if err := f.repo.CreateReplacingPending(f.ctx, tok); err != nil {
		t.Fatal(err)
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

func TestEmailChangeRepository_CreateReplacingPendingSpendsEarlierTokensOfThatUserOnly(t *testing.T) {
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
	n, err := f.repo.CountRecentForUser(f.ctx, a.ID, time.Now().Add(-time.Hour))
	if err != nil || n != 2 {
		t.Fatalf("count for a: %d %v", n, err)
	}
	if n, _ := f.repo.CountRecentForUser(f.ctx, b.ID, time.Now().Add(-time.Hour)); n != 1 {
		t.Fatalf("count for b: %d", n)
	}
	if n, _ := f.repo.CountRecentForUser(f.ctx, a.ID, time.Now().Add(time.Minute)); n != 0 {
		t.Fatalf("outside the window: %d", n)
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
