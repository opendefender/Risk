// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendefender/openrisk/internal/domain"
)

type fakeVerifications struct {
	outcome  domain.EmailVerificationReservation
	err      error
	reserved *domain.EmailVerificationToken
	byHash   map[string]*domain.User
	audit    *domain.AuthAuditLog
}

func (f *fakeVerifications) Reserve(_ context.Context, t *domain.EmailVerificationToken, _ int, _ time.Time) (domain.EmailVerificationReservation, error) {
	if f.err != nil {
		return 0, f.err
	}
	t.Email = "awa@example.test"
	f.reserved = t
	return f.outcome, nil
}

func (f *fakeVerifications) Confirm(_ context.Context, hash string, audit *domain.AuthAuditLog) (*domain.User, error) {
	u := f.byHash[hash]
	delete(f.byHash, hash)
	if u != nil {
		f.audit = audit
	}
	return u, f.err
}

type verificationMail struct{ kind, to, link, locale string }

type fakeVerificationMailer struct {
	sent []verificationMail
	err  error
}

func (m *fakeVerificationMailer) SendEmailVerification(_ context.Context, to, _, link, locale string) error {
	m.sent = append(m.sent, verificationMail{"verify", to, link, locale})
	return m.err
}
func (m *fakeVerificationMailer) SendWelcome(_ context.Context, to, _, locale string) error {
	m.sent = append(m.sent, verificationMail{"welcome", to, "", locale})
	return m.err
}
func (m *fakeVerificationMailer) SendUnconfirmedAccountNotice(_ context.Context, to, _, url string, _ time.Time, locale string) error {
	m.sent = append(m.sent, verificationMail{"notice", to, url, locale})
	return m.err
}

func TestSendEmailVerification_Success(t *testing.T) {
	repo := &fakeVerifications{outcome: domain.EmailVerificationReserved}
	mailer := &fakeVerificationMailer{}
	uc := NewSendEmailVerificationUseCase(repo, mailer, "https://risk.example.test/")

	sent, err := uc.Execute(context.Background(), SendEmailVerificationInput{UserID: uuid.New(), Locale: "en"})
	require.NoError(t, err)
	assert.True(t, sent)
	require.Len(t, mailer.sent, 1)
	assert.Equal(t, "awa@example.test", mailer.sent[0].to, "the address comes from the account, never the caller")
	assert.Equal(t, "en", mailer.sent[0].locale)

	secret, ok := strings.CutPrefix(mailer.sent[0].link, "https://risk.example.test/verify-email?token=")
	require.True(t, ok, mailer.sent[0].link)
	assert.Equal(t, domain.HashResetToken(secret), repo.reserved.TokenHash)
	assert.NotContains(t, repo.reserved.TokenHash, secret)
	assert.WithinDuration(t, time.Now().Add(24*time.Hour), repo.reserved.ExpiresAt, time.Minute)
}

func TestSendEmailVerification_AlreadyConfirmedSendsNothing(t *testing.T) {
	mailer := &fakeVerificationMailer{}
	sent, err := NewSendEmailVerificationUseCase(&fakeVerifications{outcome: domain.EmailVerificationNotNeeded}, mailer, "").
		Execute(context.Background(), SendEmailVerificationInput{UserID: uuid.New()})
	require.NoError(t, err)
	assert.False(t, sent)
	assert.Empty(t, mailer.sent)
}

func TestSendEmailVerification_RateLimited(t *testing.T) {
	mailer := &fakeVerificationMailer{}
	_, err := NewSendEmailVerificationUseCase(&fakeVerifications{outcome: domain.EmailVerificationBudgetSpent}, mailer, "").
		Execute(context.Background(), SendEmailVerificationInput{UserID: uuid.New()})
	var appErr *domain.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, ReasonRateLimited, appErr.Reason)
	assert.Empty(t, mailer.sent)
}

func TestSendEmailVerification_NotFound(t *testing.T) {
	_, err := NewSendEmailVerificationUseCase(&fakeVerifications{err: domain.NewNotFoundError("user", "x")}, &fakeVerificationMailer{}, "").
		Execute(context.Background(), SendEmailVerificationInput{UserID: uuid.New()})
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestSendEmailVerification_Unauthorized(t *testing.T) {
	_, err := NewSendEmailVerificationUseCase(&fakeVerifications{}, &fakeVerificationMailer{}, "").
		Execute(context.Background(), SendEmailVerificationInput{})
	assert.ErrorIs(t, err, domain.ErrUnauthorized)
}

func TestConfirmEmailVerification_SuccessThenNotFoundOnReuse(t *testing.T) {
	repo := &fakeVerifications{byHash: map[string]*domain.User{domain.HashResetToken("s3cret"): {ID: uuid.New()}}}
	uc := NewConfirmEmailVerificationUseCase(repo)
	in := ConfirmEmailVerificationInput{Token: "s3cret", IP: "10.0.0.1"}
	require.NoError(t, uc.Execute(context.Background(), in))
	require.NotNil(t, repo.audit)
	assert.Equal(t, "email_verify", repo.audit.Action)

	for _, token := range []string{"s3cret", "unknown", ""} {
		err := uc.Execute(context.Background(), ConfirmEmailVerificationInput{Token: token})
		var appErr *domain.AppError
		require.ErrorAs(t, err, &appErr, token)
		assert.Equal(t, ReasonInvalidToken, appErr.Reason)
	}
}

// ---------------------------------------------------------------------------
// Registration
// ---------------------------------------------------------------------------

func TestRegister_RefusesAnInvalidAddress(t *testing.T) {
	for _, email := range []string{"a@b", "a", "x <a@b.io>"} {
		uc, _, _, accounts := newRegisterHarness()
		in := validInput()
		in.Email = email
		_, err := uc.Execute(context.Background(), in)
		var appErr *domain.AppError
		require.ErrorAs(t, err, &appErr, email)
		assert.Equal(t, ReasonSignupInvalidEmail, appErr.Reason)
		assert.Zero(t, accounts.calls, "nothing is written for %q", email)
	}
}

func TestRegister_AsksToConfirmInTheSignupLanguage(t *testing.T) {
	uc, _, _, accounts := newRegisterHarness()
	mailer := &fakeVerificationMailer{}
	uc.WithEmailVerification(NewSendEmailVerificationUseCase(
		&fakeVerifications{outcome: domain.EmailVerificationReserved}, mailer, "https://x.test"))
	in := validInput()
	in.Locale = "fr"
	out, err := uc.Execute(context.Background(), in)
	require.NoError(t, err)
	assert.True(t, out.ConfirmationPending)
	assert.NotNil(t, accounts.user.EmailUnconfirmedSince)
	require.Len(t, mailer.sent, 1, "one mail, not a welcome and a link")
	assert.Equal(t, "fr", mailer.sent[0].locale)
	assert.Contains(t, out.Message, "link sent")
}

func TestRegister_AFailedMailNeitherFailsTheSignupNorClaimsAMail(t *testing.T) {
	uc, _, _, accounts := newRegisterHarness()
	uc.WithEmailVerification(NewSendEmailVerificationUseCase(
		&fakeVerifications{err: errors.New("db down")}, &fakeVerificationMailer{}, "https://x.test"))
	out, err := uc.Execute(context.Background(), validInput())
	require.NoError(t, err)
	assert.Equal(t, 1, accounts.calls)
	assert.True(t, out.ConfirmationPending, "still to confirm: the user can ask for a link")
	assert.NotContains(t, out.Message, "link sent")
}

func TestRegister_StepOff_WelcomesAndConfirmsNothing(t *testing.T) {
	uc, _, _, accounts := newRegisterHarness()
	mailer := &fakeVerificationMailer{}
	uc.welcome = mailer
	in := validInput()
	in.Locale = "fr"
	out, err := uc.Execute(context.Background(), in)
	require.NoError(t, err)
	assert.False(t, out.ConfirmationPending)
	assert.Nil(t, accounts.user.EmailUnconfirmedSince)
	assert.Equal(t, []verificationMail{{"welcome", "karim@alpha.test", "", "fr"}}, mailer.sent)
	assert.NotContains(t, out.Message, "email")
}

// ---------------------------------------------------------------------------
// Email change on an account that never confirmed
// ---------------------------------------------------------------------------

func TestEmailChange_AnUnprovedOldAddressIsToldNothing(t *testing.T) {
	since := time.Now()
	for name, unconfirmed := range map[string]*time.Time{"unconfirmed": &since, "confirmed": nil} {
		t.Run(name, func(t *testing.T) {
			id := uuid.New()
			user := &domain.User{ID: id, Email: "typo@example.test", Password: "hashed:pw", IsActive: true, EmailUnconfirmedSince: unconfirmed}
			users := &fakeResetUsers{byID: map[uuid.UUID]*domain.User{id: user}, byEmail: map[string]*domain.User{user.Email: user}}
			tokens := &fakeEmailTokens{users: users}
			mailer := &fakeEmailMailer{}
			require.NoError(t, NewRequestEmailChangeUseCase(users, tokens, registerHasher{}, mailer).Execute(context.Background(),
				RequestEmailChangeInput{UserID: id, NewEmail: "right@example.test", CurrentPassword: "pw", BaseURL: "https://x.test"}))
			_, secret, _ := strings.Cut(mailer.sent[0].arg, "token=")
			_, err := NewConfirmEmailChangeUseCase(users, tokens, nil, mailer).Execute(context.Background(), ConfirmEmailChangeInput{Token: secret})
			require.NoError(t, err)
			toOld := 0
			for _, m := range mailer.sent {
				if m.to == "typo@example.test" {
					toOld++
				}
			}
			if unconfirmed != nil {
				assert.Zero(t, toOld)
			} else {
				assert.Equal(t, 2, toOld, "a proved address is still warned of both steps")
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Sweep
// ---------------------------------------------------------------------------

type fakeUnconfirmedStore struct {
	calls     []string
	before    time.Time
	at        time.Time
	accounts  []domain.UnconfirmedAccount
	skip      map[uuid.UUID]bool
	withdrawn error
}

func (f *fakeUnconfirmedStore) ListAbandoned(_ context.Context, before time.Time, _ int) ([]domain.UnconfirmedAccount, error) {
	f.calls, f.before = append(f.calls, "list"), before
	return f.accounts, nil
}
func (f *fakeUnconfirmedStore) CancelPurge(_ context.Context, _ domain.UnconfirmedAccount, _ time.Time) error {
	f.calls = append(f.calls, "cancel")
	return nil
}
func (f *fakeUnconfirmedStore) SchedulePurge(_ context.Context, a domain.UnconfirmedAccount, _, at time.Time) (bool, error) {
	f.calls, f.at = append(f.calls, "schedule"), at
	return !f.skip[a.UserID], nil
}
func (f *fakeUnconfirmedStore) WithdrawPurges(_ context.Context, all bool, _ time.Time) (int64, error) {
	name := "withdraw"
	if all {
		name = "withdraw-all"
	}
	f.calls = append(f.calls, name)
	return 0, f.withdrawn
}

func TestSweepUnconfirmedAccounts(t *testing.T) {
	const day = 24 * time.Hour
	now := time.Date(2027, 1, 31, 0, 0, 0, 0, time.UTC)
	confirmedMeanwhile := uuid.New()
	accounts := []domain.UnconfirmedAccount{{UserID: uuid.New(), Email: "a@x.test", Locale: "en"}, {UserID: confirmedMeanwhile, Email: "b@x.test"}}
	run := func(store *fakeUnconfirmedStore, maxAge time.Duration) (*fakeVerificationMailer, int, error) {
		mailer := &fakeVerificationMailer{}
		uc := NewSweepUnconfirmedAccountsUseCase(store, mailer, "https://x.test", maxAge)
		uc.now = func() time.Time { return now }
		n, err := uc.Execute(context.Background())
		return mailer, n, err
	}

	t.Run("warns a week ahead, and only who is scheduled", func(t *testing.T) {
		store := &fakeUnconfirmedStore{accounts: accounts, skip: map[uuid.UUID]bool{confirmedMeanwhile: true}}
		mailer, n, err := run(store, 30*day)
		require.NoError(t, err)
		assert.Equal(t, 1, n)
		assert.Equal(t, "withdraw", store.calls[0], "accounts used since are let go first")
		assert.Equal(t, now.Add(-23*day), store.before)
		assert.Equal(t, now.Add(7*day), store.at)
		assert.Equal(t, []verificationMail{{"notice", "a@x.test", "https://x.test/login", "en"}}, mailer.sent)
	})
	t.Run("a deletion nobody could be warned of is withdrawn", func(t *testing.T) {
		store := &fakeUnconfirmedStore{accounts: accounts[:1]}
		uc := NewSweepUnconfirmedAccountsUseCase(store, &fakeVerificationMailer{err: errors.New("smtp down")}, "https://x.test", 30*day)
		n, err := uc.Execute(context.Background())
		require.NoError(t, err)
		assert.Zero(t, n)
		assert.Equal(t, []string{"withdraw", "list", "schedule", "cancel"}, store.calls)
	})
	t.Run("off withdraws everything and schedules nothing", func(t *testing.T) {
		store := &fakeUnconfirmedStore{accounts: accounts}
		_, n, err := run(store, 0)
		require.NoError(t, err)
		assert.Zero(t, n)
		assert.Equal(t, []string{"withdraw-all"}, store.calls)
	})
	t.Run("a failed withdrawal is an error, so the purge is skipped", func(t *testing.T) {
		_, _, err := run(&fakeUnconfirmedStore{withdrawn: errors.New("db down")}, 30*day)
		assert.Error(t, err)
	})
}
