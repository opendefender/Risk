// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/pwpolicy"
)

func newPolicyForTest() *pwpolicy.Policy { return pwpolicy.New() }

// fakeEmailTokens mirrors the repository contract: a conditional claim, spent
// tokens staying spent when the address is taken, and the audit entry kept with
// the change.
type fakeEmailTokens struct {
	mu      sync.Mutex
	users   *fakeResetUsers
	rows    []*domain.EmailChangeToken
	audits  []*domain.AuthAuditLog
	applied int
}

func (f *fakeEmailTokens) Reserve(_ context.Context, t *domain.EmailChangeToken, max int, since time.Time, replace bool) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := time.Now()
	n := 0
	for _, r := range f.rows {
		if r.UserID == t.UserID && !r.CreatedAt.Before(since) {
			n++
		}
	}
	if n >= max {
		return false, nil
	}
	if replace {
		for _, r := range f.rows {
			if r.UserID == t.UserID && r.UsedAt == nil {
				r.UsedAt = &now
			}
		}
	}
	t.ID = uuid.New()
	t.CreatedAt = now
	f.rows = append(f.rows, t)
	return true, nil
}

func (f *fakeEmailTokens) SpendPendingForUser(_ context.Context, userID uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := time.Now()
	for _, r := range f.rows {
		if r.UserID == userID && r.UsedAt == nil {
			r.UsedAt = &now
		}
	}
	return nil
}

func (f *fakeEmailTokens) FindByTokenHash(_ context.Context, h string) (*domain.EmailChangeToken, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.rows {
		if r.TokenHash == h {
			c := *r
			return &c, nil
		}
	}
	return nil, nil
}

func (f *fakeEmailTokens) Apply(_ context.Context, in domain.EmailChangeApplication) (domain.EmailChangeOutcome, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var row *domain.EmailChangeToken
	for _, r := range f.rows {
		if r.ID == in.TokenID && r.UserID == in.UserID {
			row = r
		}
	}
	if row == nil || row.UsedAt != nil || !time.Now().Before(row.ExpiresAt) {
		return domain.EmailChangeTokenLost, "", nil
	}
	now := time.Now()
	row.UsedAt = &now
	user := f.users.byID[in.UserID]
	for _, u := range f.users.byID {
		if u.ID != in.UserID && domain.NormaliseEmail(u.Email) == in.NewEmail {
			return domain.EmailChangeAddressTaken, "", nil
		}
	}
	old := user.Email
	user.Email = in.NewEmail
	f.users.byEmail = map[string]*domain.User{}
	for _, u := range f.users.byID {
		f.users.byEmail[domain.NormaliseEmail(u.Email)] = u
	}
	f.audits = append(f.audits, in.Audit)
	f.applied++
	return domain.EmailChangeApplied, old, nil
}

type emailChangeMail struct{ kind, to, arg, locale string }

type fakeEmailMailer struct {
	mu       sync.Mutex
	sent     []emailChangeMail
	resetURL string
}

func (m *fakeEmailMailer) add(s emailChangeMail) {
	m.mu.Lock()
	m.sent = append(m.sent, s)
	m.mu.Unlock()
}
func (m *fakeEmailMailer) SendEmailChangeLink(_ context.Context, to, _, link, locale string) error {
	m.add(emailChangeMail{"link", to, link, locale})
	return nil
}
func (m *fakeEmailMailer) SendEmailChangeRequested(_ context.Context, to, _, masked, resetURL, locale string) error {
	m.resetURL = resetURL
	m.add(emailChangeMail{"requested", to, masked, locale})
	return nil
}
func (m *fakeEmailMailer) SendEmailChanged(_ context.Context, to, _, masked, locale string) error {
	m.add(emailChangeMail{"changed", to, masked, locale})
	return nil
}

const currentPw = "Old-Password-Still-Long-1"

type emailHarness struct {
	user    *domain.User
	other   *domain.User
	users   *fakeResetUsers
	tokens  *fakeEmailTokens
	mailer  *fakeEmailMailer
	revoker *fakeRevoker
	req     *RequestEmailChangeUseCase
	confirm *ConfirmEmailChangeUseCase
}

func newEmailHarness() *emailHarness {
	user := userWithPassword(currentPw)
	user.Email = "john@opendefender.io"
	other := activeUser("taken@example.org")
	users := newFakeResetUsers(user, other)
	tokens := &fakeEmailTokens{users: users}
	mailer := &fakeEmailMailer{}
	revoker := &fakeRevoker{}
	return &emailHarness{
		user: user, other: other, users: users, tokens: tokens, mailer: mailer, revoker: revoker,
		req:     NewRequestEmailChangeUseCase(users, tokens, fakeHasher{}, mailer),
		confirm: NewConfirmEmailChangeUseCase(users, tokens, revoker, mailer),
	}
}

func (h *emailHarness) request(newEmail string) error {
	return h.req.Execute(context.Background(), RequestEmailChangeInput{
		UserID: h.user.ID, NewEmail: newEmail, CurrentPassword: currentPw, Locale: "en", BaseURL: "https://app.test/",
	})
}

// secret extracts the token of the last link mail.
func (h *emailHarness) secret(t *testing.T) string {
	t.Helper()
	for i := len(h.mailer.sent) - 1; i >= 0; i-- {
		if h.mailer.sent[i].kind == "link" {
			return strings.TrimPrefix(h.mailer.sent[i].arg, "https://app.test/confirm-email?token=")
		}
	}
	t.Fatal("no link mail")
	return ""
}

func asAppErr(t *testing.T, err error) *domain.AppError {
	t.Helper()
	var a *domain.AppError
	if !errors.As(err, &a) {
		t.Fatalf("want an AppError, got %v", err)
	}
	return a
}

// ---------------------------------------------------------------------------
// Request
// ---------------------------------------------------------------------------

func TestRequestEmailChange_Success(t *testing.T) {
	h := newEmailHarness()
	if err := h.request("  New.Address@Example.ORG "); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if h.user.Email != "john@opendefender.io" {
		t.Fatal("the address must not change before confirmation")
	}
	if len(h.tokens.rows) != 1 || h.tokens.rows[0].NewEmail != "new.address@example.org" {
		t.Fatalf("stored request: %+v", h.tokens.rows)
	}
	row := h.tokens.rows[0]
	if time.Until(row.ExpiresAt) > time.Hour || time.Until(row.ExpiresAt) < 59*time.Minute {
		t.Fatalf("lifetime must be one hour, expires %v", row.ExpiresAt)
	}
	secret := h.secret(t)
	if row.TokenHash != domain.HashResetToken(secret) || strings.Contains(row.TokenHash, secret) {
		t.Fatal("only the hash of the secret may be stored")
	}
	if len(h.mailer.sent) != 2 {
		t.Fatalf("want a link and a notice, got %+v", h.mailer.sent)
	}
	link, notice := h.mailer.sent[0], h.mailer.sent[1]
	if link.kind != "link" || link.to != "new.address@example.org" {
		t.Fatalf("the link goes to the NEW address: %+v", link)
	}
	if notice.kind != "requested" || notice.to != "john@opendefender.io" || notice.arg != "n***@example.org" {
		t.Fatalf("the notice goes to the CURRENT address with the new one masked: %+v", notice)
	}
	if strings.Contains(notice.arg, "new.address") {
		t.Fatal("the notice must not carry the full new address")
	}
	if h.mailer.resetURL != "https://app.test/forgot-password" {
		t.Fatalf("the notice must link to the password reset: %q", h.mailer.resetURL)
	}
}

func TestRequestEmailChange_NotFound(t *testing.T) {
	h := newEmailHarness()
	err := h.req.Execute(context.Background(), RequestEmailChangeInput{UserID: uuid.New(), NewEmail: "a@b.io", CurrentPassword: currentPw})
	if a := asAppErr(t, err); a.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %v", err)
	}
	h.user.IsActive = false
	err = h.req.Execute(context.Background(), RequestEmailChangeInput{UserID: h.user.ID, NewEmail: "a@b.io", CurrentPassword: currentPw})
	if a := asAppErr(t, err); a.Code != http.StatusNotFound {
		t.Fatalf("an inactive account reads as absent: %v", err)
	}
	if len(h.tokens.rows) != 0 || len(h.mailer.sent) != 0 {
		t.Fatal("nothing may be written or sent")
	}
}

func TestRequestEmailChange_Unauthorized(t *testing.T) {
	h := newEmailHarness()
	err := h.req.Execute(context.Background(), RequestEmailChangeInput{UserID: uuid.Nil, NewEmail: "a@b.io", CurrentPassword: currentPw})
	if a := asAppErr(t, err); a.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %v", err)
	}
	if len(h.tokens.rows) != 0 || len(h.mailer.sent) != 0 {
		t.Fatal("nothing may be written or sent")
	}
}

func TestRequestEmailChange_WrongOrMissingPasswordSendsNothing(t *testing.T) {
	for _, pw := range []string{"", "not-the-password"} {
		h := newEmailHarness()
		err := h.req.Execute(context.Background(), RequestEmailChangeInput{UserID: h.user.ID, NewEmail: "new@example.org", CurrentPassword: pw})
		if !errors.Is(err, ErrCurrentPasswordIncorrect) {
			t.Fatalf("password %q: want ErrCurrentPasswordIncorrect, got %v", pw, err)
		}
		if len(h.mailer.sent) != 0 || len(h.tokens.rows) != 0 {
			t.Fatalf("password %q: no mail and no row may result: %+v", pw, h.mailer.sent)
		}
	}
}

func TestRequestEmailChange_RefusesAccountWithoutLocalPassword(t *testing.T) {
	h := newEmailHarness()
	h.user.Password = ""
	err := h.request("new@example.org")
	if !errors.Is(err, ErrNoLocalPassword) {
		t.Fatalf("want ErrNoLocalPassword, got %v", err)
	}
	if len(h.mailer.sent) != 0 || len(h.tokens.rows) != 0 {
		t.Fatal("nothing may be written or sent")
	}
}

func TestRequestEmailChange_Validation(t *testing.T) {
	cases := map[string]string{
		"":                        ReasonInvalidEmail,
		"   ":                     ReasonInvalidEmail,
		"not-an-email":            ReasonInvalidEmail,
		"a@b":                     ReasonInvalidEmail,
		"Bob <bob@example.org>":   ReasonInvalidEmail,
		"john@opendefender.io":    ReasonSameEmail,
		"  JOHN@OpenDefender.IO ": ReasonSameEmail,
	}
	for in, reason := range cases {
		h := newEmailHarness()
		err := h.request(in)
		a := asAppErr(t, err)
		if a.Code != http.StatusBadRequest || a.Reason != reason {
			t.Fatalf("%q: want 400 %s, got %d %s", in, reason, a.Code, a.Reason)
		}
		if len(h.mailer.sent) != 0 || len(h.tokens.rows) != 0 {
			t.Fatalf("%q: nothing may be written or sent", in)
		}
	}
}

func TestRequestEmailChange_ConflictOnAddressOfAnotherAccount(t *testing.T) {
	h := newEmailHarness()
	// Normalised before the comparison: case and padding do not dodge it.
	err := h.request("  TAKEN@Example.org ")
	a := asAppErr(t, err)
	if a.Code != http.StatusConflict || a.Reason != ReasonEmailTaken {
		t.Fatalf("want 409 email_taken, got %v", err)
	}
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatal("must be a typed ErrConflict")
	}
	if len(h.mailer.sent) != 0 {
		t.Fatal("nothing may be sent")
	}
	// Only a spent row, so the attempt counts against the cap and no link exists.
	if len(h.tokens.rows) != 1 || h.tokens.rows[0].UsedAt == nil {
		t.Fatalf("a refused attempt is recorded as a spent row: %+v", h.tokens.rows)
	}
}

func TestRequestEmailChange_RefusedAttemptsCountAgainstTheCap(t *testing.T) {
	h := newEmailHarness()
	if err := h.request("pending@example.org"); err != nil {
		t.Fatal(err)
	}
	pending := h.secret(t)
	for i := 0; i < domain.EmailChangeMaxPerHour-1; i++ {
		if a := asAppErr(t, h.request("taken@example.org")); a.Reason != ReasonEmailTaken {
			t.Fatalf("attempt %d: %v", i, a)
		}
	}
	// Whatever the outcome, the next one is a 429.
	for _, addr := range []string{"taken@example.org", "free@example.org"} {
		if a := asAppErr(t, h.request(addr)); a.Code != http.StatusTooManyRequests || a.Reason != ReasonRateLimited {
			t.Fatalf("%s: want 429, got %+v", addr, a)
		}
	}
	// A refused (taken) attempt never cancelled the valid pending link.
	out, err := h.confirm.Execute(context.Background(), ConfirmEmailChangeInput{Token: pending})
	if err != nil || out.Email != "pending@example.org" {
		t.Fatalf("the pending link must survive refused attempts: %+v, %v", out, err)
	}
}

func TestRequestEmailChange_SixthRequestInAnHourIsRefused(t *testing.T) {
	h := newEmailHarness()
	for i := 0; i < domain.EmailChangeMaxPerHour; i++ {
		if err := h.request("new" + string(rune('a'+i)) + "@example.org"); err != nil {
			t.Fatalf("request %d: %v", i+1, err)
		}
	}
	err := h.request("sixth@example.org")
	a := asAppErr(t, err)
	if a.Code != http.StatusTooManyRequests || a.Reason != ReasonRateLimited || a.RetryAfter != time.Hour {
		t.Fatalf("want 429 rate_limited with Retry-After, got %+v", a)
	}
	if len(h.tokens.rows) != domain.EmailChangeMaxPerHour {
		t.Fatalf("the refused request must not be recorded: %d rows", len(h.tokens.rows))
	}
	// Requests older than the window stop counting.
	for _, r := range h.tokens.rows {
		r.CreatedAt = time.Now().Add(-2 * time.Hour)
	}
	if err := h.request("sixth@example.org"); err != nil {
		t.Fatalf("the cap is per hour: %v", err)
	}
}

func TestRequestEmailChange_NewRequestKillsEarlierLinks(t *testing.T) {
	h := newEmailHarness()
	if err := h.request("first@example.org"); err != nil {
		t.Fatal(err)
	}
	first := h.secret(t)
	if err := h.request("second@example.org"); err != nil {
		t.Fatal(err)
	}
	_, err := h.confirm.Execute(context.Background(), ConfirmEmailChangeInput{Token: first})
	if a := asAppErr(t, err); a.Code != http.StatusBadRequest || a.Reason != ReasonInvalidToken {
		t.Fatalf("an older link is dead after a new request: %v", err)
	}
	if h.user.Email != "john@opendefender.io" {
		t.Fatal("the dead link must not change the address")
	}
	out, err := h.confirm.Execute(context.Background(), ConfirmEmailChangeInput{Token: h.secret(t)})
	if err != nil || out.Email != "second@example.org" {
		t.Fatalf("the latest link works: %+v, %v", out, err)
	}
}

// ---------------------------------------------------------------------------
// Confirm
// ---------------------------------------------------------------------------

func TestConfirmEmailChange_Success(t *testing.T) {
	h := newEmailHarness()
	if err := h.request("new.address@example.org"); err != nil {
		t.Fatal(err)
	}
	secret := h.secret(t)
	h.mailer.sent = nil
	out, err := h.confirm.Execute(context.Background(), ConfirmEmailChangeInput{Token: secret, Locale: "en", IP: "203.0.113.9"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if out.Email != "new.address@example.org" || !out.SessionsRevoked {
		t.Fatalf("output: %+v", out)
	}
	if h.user.Email != "new.address@example.org" {
		t.Fatalf("the address must change: %s", h.user.Email)
	}
	if len(h.revoker.revoked) != 1 || h.revoker.revoked[0] != h.user.ID {
		t.Fatalf("every session of the user must end: %v", h.revoker.revoked)
	}
	if len(h.tokens.audits) != 1 || h.tokens.audits[0].Action != "email_change" || !h.tokens.audits[0].Success ||
		h.tokens.audits[0].UserID == nil || *h.tokens.audits[0].UserID != h.user.ID {
		t.Fatalf("audit entry: %+v", h.tokens.audits)
	}
	if len(h.mailer.sent) != 1 || h.mailer.sent[0].kind != "changed" || h.mailer.sent[0].to != "john@opendefender.io" {
		t.Fatalf("the OLD address must be told: %+v", h.mailer.sent)
	}
	if strings.Contains(h.mailer.sent[0].arg, "new.address") {
		t.Fatal("the notice carries the new address masked only")
	}
}

func TestConfirmEmailChange_NotFound(t *testing.T) {
	h := newEmailHarness()
	for _, tok := range []string{"", "never-issued"} {
		_, err := h.confirm.Execute(context.Background(), ConfirmEmailChangeInput{Token: tok})
		if a := asAppErr(t, err); a.Code != http.StatusBadRequest || a.Reason != ReasonInvalidToken {
			t.Fatalf("%q: want the generic 400, got %v", tok, err)
		}
	}
	// An account that vanished or was disabled gets the same answer.
	if err := h.request("new@example.org"); err != nil {
		t.Fatal(err)
	}
	h.user.IsActive = false
	_, err := h.confirm.Execute(context.Background(), ConfirmEmailChangeInput{Token: h.secret(t)})
	if a := asAppErr(t, err); a.Reason != ReasonInvalidToken {
		t.Fatalf("inactive user: want the generic 400, got %v", err)
	}
	if h.tokens.applied != 0 || len(h.revoker.revoked) != 0 {
		t.Fatal("nothing may be applied")
	}
}

func TestConfirmEmailChange_Unauthorized(t *testing.T) {
	// The confirmation is public: its credential is the token. A token that is
	// expired or already used is refused with the same generic error, writes
	// nothing and revokes nothing.
	h := newEmailHarness()
	if err := h.request("new@example.org"); err != nil {
		t.Fatal(err)
	}
	secret := h.secret(t)

	h.tokens.rows[0].ExpiresAt = time.Now().Add(-time.Minute)
	_, err := h.confirm.Execute(context.Background(), ConfirmEmailChangeInput{Token: secret})
	if a := asAppErr(t, err); a.Code != http.StatusBadRequest || a.Reason != ReasonInvalidToken {
		t.Fatalf("expired: %v", err)
	}

	h.tokens.rows[0].ExpiresAt = time.Now().Add(time.Hour)
	if _, err := h.confirm.Execute(context.Background(), ConfirmEmailChangeInput{Token: secret}); err != nil {
		t.Fatalf("first use: %v", err)
	}
	_, err = h.confirm.Execute(context.Background(), ConfirmEmailChangeInput{Token: secret})
	if a := asAppErr(t, err); a.Code != http.StatusBadRequest || a.Reason != ReasonInvalidToken {
		t.Fatalf("used: %v", err)
	}
	if h.tokens.applied != 1 || len(h.revoker.revoked) != 1 {
		t.Fatalf("single use: applied %d, revoked %d", h.tokens.applied, len(h.revoker.revoked))
	}
}

func TestConfirmEmailChange_ConcurrentUseChangesOnce(t *testing.T) {
	h := newEmailHarness()
	if err := h.request("new@example.org"); err != nil {
		t.Fatal(err)
	}
	secret := h.secret(t)
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := h.confirm.Execute(context.Background(), ConfirmEmailChangeInput{Token: secret}); err == nil {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if ok != 1 {
		t.Fatalf("exactly one confirmation may win, got %d", ok)
	}
}

func TestConfirmEmailChange_AddressTakenInTheMeantime(t *testing.T) {
	h := newEmailHarness()
	if err := h.request("race@example.org"); err != nil {
		t.Fatal(err)
	}
	secret := h.secret(t)
	// Another account takes the address after the request.
	h.other.Email = "race@example.org"

	_, err := h.confirm.Execute(context.Background(), ConfirmEmailChangeInput{Token: secret})
	a := asAppErr(t, err)
	if a.Code != http.StatusConflict || a.Reason != ReasonEmailTaken {
		t.Fatalf("want 409 email_taken, got %v", err)
	}
	if h.user.Email != "john@opendefender.io" {
		t.Fatal("the address must not change")
	}
	if len(h.revoker.revoked) != 0 {
		t.Fatal("no session may end when nothing changed")
	}
	if h.tokens.rows[0].UsedAt == nil {
		t.Fatal("the token stays spent")
	}
	if len(h.tokens.audits) != 0 {
		t.Fatal("no change, no change entry")
	}
}

func TestConfirmEmailChange_SessionRevocationFailureIsReported(t *testing.T) {
	h := newEmailHarness()
	h.revoker.err = errors.New("redis down")
	if err := h.request("new@example.org"); err != nil {
		t.Fatal(err)
	}
	out, err := h.confirm.Execute(context.Background(), ConfirmEmailChangeInput{Token: h.secret(t)})
	if !errors.Is(err, ErrEmailChangeSessionsNotRevoked) || out == nil || out.Email != "new@example.org" || out.SessionsRevoked {
		t.Fatalf("the change stands and says sessions were not ended: %+v, %v", out, err)
	}
}

func TestMaskEmail(t *testing.T) {
	for in, want := range map[string]string{
		"john@example.org": "j***@example.org",
		"j@example.org":    "j***@example.org",
		"éric@example.fr":  "é***@example.fr",
		"nonsense":         "***",
	} {
		if got := domain.MaskEmail(in); got != want {
			t.Errorf("MaskEmail(%q) = %q, want %q", in, got, want)
		}
	}
}

// A link requested with the old password must not survive its replacement.
func TestEmailChange_PasswordResetCancelsPendingChange(t *testing.T) {
	h := newEmailHarness()
	if err := h.request("attacker@example.org"); err != nil {
		t.Fatal(err)
	}
	secret := h.secret(t)

	resets := &fakeResetTokens{}
	token := issueToken(t, h.users, resets, h.user.Email)
	uc := newConfirmUC(h.users, resets, &fakeRevoker{}, &fakeMailer{}).WithEmailChangeCanceller(h.tokens)
	if _, err := uc.Execute(context.Background(), ConfirmPasswordResetInput{Token: token, NewPassword: strongPassword}); err != nil {
		t.Fatalf("reset: %v", err)
	}

	_, err := h.confirm.Execute(context.Background(), ConfirmEmailChangeInput{Token: secret})
	if a := asAppErr(t, err); a.Reason != ReasonInvalidToken {
		t.Fatalf("the change link must be dead after a reset: %v", err)
	}
	if h.user.Email != "john@opendefender.io" {
		t.Fatal("the address must not change")
	}
}

func TestEmailChange_InSessionPasswordChangeCancelsPendingChange(t *testing.T) {
	h := newEmailHarness()
	if err := h.request("attacker@example.org"); err != nil {
		t.Fatal(err)
	}
	secret := h.secret(t)

	uc := NewChangePasswordUseCase(h.users, fakeHasher{}, newPolicyForTest(), &fakeReissuer{}, nil).WithEmailChangeCanceller(h.tokens)
	if _, err := uc.Execute(context.Background(), ChangePasswordInput{
		UserID: h.user.ID, TenantID: uuid.New(), CurrentPassword: currentPw, NewPassword: strongPassword,
	}); err != nil {
		t.Fatalf("change: %v", err)
	}
	_, err := h.confirm.Execute(context.Background(), ConfirmEmailChangeInput{Token: secret})
	if a := asAppErr(t, err); a.Reason != ReasonInvalidToken {
		t.Fatalf("the change link must be dead after a password change: %v", err)
	}
}
