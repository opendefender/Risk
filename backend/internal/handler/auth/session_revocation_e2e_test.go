// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appauth "github.com/opendefender/openrisk/internal/application/auth"
	coreauth "github.com/opendefender/openrisk/internal/auth"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/middleware"
	"github.com/opendefender/openrisk/pkg/pwpolicy"
)

// ---------------------------------------------------------------------------
// #2025 (BUG-014) — a revoked session stops working on its next request, not when
// its access token expires. Real auth middleware, token manager and session
// repository; only the account and reset-link storage is in memory.
// ---------------------------------------------------------------------------

const (
	revokedOldPw = "Old-Password-Still-Long-1"
	revokedNewPw = "Violet-Kilimanjaro-Anchor-2026!"
)

// access is the status an API call gets with this device's access token.
func (s *sessionStack) access(t *testing.T, pair *coreauth.TokenPair) (int, any) {
	t.Helper()
	res := s.send(t, http.MethodGet, "/api/v1/auth/sessions",
		map[string]string{middleware.AccessTokenCookie: pair.AccessToken}, nil)
	return res.status, res.body["code"]
}

func (s *sessionStack) assertCut(t *testing.T, pair *coreauth.TokenPair, who string) {
	t.Helper()
	status, code := s.access(t, pair)
	assert.Equal(t, http.StatusUnauthorized, status, who)
	assert.Equal(t, "TOKEN_REVOKED", code, who)
}

func (s *sessionStack) assertWorks(t *testing.T, pair *coreauth.TokenPair, who string) {
	t.Helper()
	status, code := s.access(t, pair)
	assert.Equal(t, http.StatusOK, status, "%s: %v", who, code)
}

type oneUser struct{ u *domain.User }

func (o *oneUser) GetByEmail(context.Context, string) (*domain.User, error) { return o.u, nil }
func (o *oneUser) GetByID(context.Context, uuid.UUID) (*domain.User, error) { return o.u, nil }
func (o *oneUser) Update(_ context.Context, u *domain.User) error           { o.u = u; return nil }

type clearHasher struct{}

func (clearHasher) Hash(p string) (string, error)  { return "h:" + p, nil }
func (clearHasher) Verify(hash, plain string) bool { return hash == "h:"+plain }

// oneResetLink holds a single live reset link.
type oneResetLink struct{ token *domain.PasswordResetToken }

func (o *oneResetLink) Create(context.Context, *domain.PasswordResetToken) error { return nil }
func (o *oneResetLink) FindByTokenHash(context.Context, string) (*domain.PasswordResetToken, error) {
	return o.token, nil
}
func (o *oneResetLink) ClaimToken(context.Context, uuid.UUID) (bool, error) { return true, nil }
func (o *oneResetLink) CountRecentByEmailHash(context.Context, string, time.Time) (int64, error) {
	return 0, nil
}
func (o *oneResetLink) InvalidateOutstandingForUser(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

func (s *sessionStack) account() *oneUser {
	return &oneUser{u: &domain.User{ID: s.userID, Email: "a@x.io", IsActive: true, Password: "h:" + revokedOldPw}}
}

// resetPassword completes a reset for the stack's user, from a device that
// holds no session.
func (s *sessionStack) resetPassword(t *testing.T) *appauth.ConfirmPasswordResetOutput {
	t.Helper()
	hash := "x"
	links := &oneResetLink{token: &domain.PasswordResetToken{ID: uuid.New(), UserID: &s.userID, TokenHash: &hash,
		ExpiresAt: time.Now().Add(time.Hour)}}
	out, err := appauth.NewConfirmPasswordResetUseCase(s.account(), links, clearHasher{}, pwpolicy.New(), s.tokens, nil).
		Execute(context.Background(), appauth.ConfirmPasswordResetInput{Token: "link", NewPassword: revokedNewPw})
	require.NoError(t, err)
	return out
}

func TestPasswordResetE2E_CutsEveryOpenSession(t *testing.T) {
	s := newSessionStack(t)
	laptop := s.signIn(t, "laptop")
	refreshed := s.rotate(t, laptop)
	phone := s.signIn(t, "phone")
	otherOrg, err := s.tokens.IssueSessionForOrg(context.Background(), s.userID, uuid.New(), coreauth.DeviceContext{})
	require.NoError(t, err)
	stranger, err := s.tokens.IssueSessionForOrg(context.Background(), uuid.New(), s.orgID, coreauth.DeviceContext{})
	require.NoError(t, err)
	s.assertWorks(t, phone, "control: the session works before the reset")

	assert.True(t, s.resetPassword(t).SessionsRevoked)

	s.assertCut(t, laptop, "a token from before the last refresh")
	s.assertCut(t, refreshed, "the laptop")
	s.assertCut(t, phone, "the phone")
	s.assertCut(t, otherOrg, "a session in another organisation")
	s.assertWorks(t, stranger, "another user")
	s.assertWorks(t, s.signIn(t, "laptop"), "signing in again right after the reset")
}

// The device signed out from the list leaves no row for the reset to find: it
// must be refused already.
func TestRevokeSessionE2E_CutsThatDeviceOnly(t *testing.T) {
	s := newSessionStack(t)
	laptop := s.signIn(t, "laptop")
	phone := s.signIn(t, "phone")
	var phoneRow string
	for _, row := range s.listSessions(t, laptop) {
		if row["user_agent"] == "phone" {
			phoneRow = row["id"].(string)
		}
	}
	require.NotEmpty(t, phoneRow)
	// The phone refreshes after the list was loaded, so the row shown is spent.
	refreshed := s.rotate(t, phone)

	res := s.send(t, http.MethodDelete, "/api/v1/auth/sessions/"+phoneRow, browserCookies(laptop), browserHeaders)
	require.Less(t, res.status, 300, res.body)

	s.assertCut(t, refreshed, "the phone")
	assert.Equal(t, http.StatusUnauthorized, s.refresh(t, refreshed.RefreshToken).status, "and it cannot refresh")
	s.assertWorks(t, laptop, "the caller")
}

func TestRevokeOtherSessionsE2E_CutsTheOthersAtOnce(t *testing.T) {
	t.Run("caller named by its access token", func(t *testing.T) {
		s := newSessionStack(t)
		laptop := s.rotate(t, s.signIn(t, "laptop"))
		phone := s.signIn(t, "phone")
		res := s.send(t, http.MethodDelete, "/api/v1/auth/sessions/others", browserCookies(laptop), browserHeaders)
		require.Equal(t, http.StatusOK, res.status, res.body)
		s.assertCut(t, phone, "the phone")
		s.assertWorks(t, laptop, "the caller")
		s.assertWorks(t, s.rotate(t, laptop), "the caller after a refresh")
	})
	// This path also deletes the caller's spent rows, which share its session.
	t.Run("caller named by its refresh token", func(t *testing.T) {
		s := newSessionStack(t)
		client := s.rotate(t, s.signIn(t, "ci-runner"))
		phone := s.signIn(t, "phone")
		res := s.send(t, http.MethodDelete, "/api/v1/auth/sessions/others", browserCookies(s.legacyAccessToken(t)),
			map[string]string{middleware.CSRFHeader: "csrf-727", "X-Refresh-Token": client.RefreshToken})
		require.Equal(t, http.StatusOK, res.status, res.body)
		s.assertCut(t, phone, "the phone")
		s.assertWorks(t, client, "the caller")
	})
}

func TestChangePasswordE2E_CutsTheOldSessionsAndKeepsTheNewOne(t *testing.T) {
	s := newSessionStack(t)
	laptop, phone := s.signIn(t, "laptop"), s.signIn(t, "phone")

	out, err := appauth.NewChangePasswordUseCase(s.account(), clearHasher{}, pwpolicy.New(), s.tokens, nil).
		Execute(context.Background(), appauth.ChangePasswordInput{UserID: s.userID, TenantID: s.orgID,
			CurrentPassword: revokedOldPw, NewPassword: revokedNewPw})
	require.NoError(t, err)
	require.NotNil(t, out.TokenPair)

	s.assertCut(t, laptop, "the old session of the device that changed it")
	s.assertCut(t, phone, "the phone")
	s.assertWorks(t, out.TokenPair, "the new session, minted in the same second")
}

// A logout that names only the refresh token must not hide the session from a
// later reset while its access token still works.
func TestLogoutE2E_RefreshTokenAloneCutsTheAccessToken(t *testing.T) {
	s := newSessionStack(t)
	intruder, phone := s.signIn(t, "intruder"), s.signIn(t, "phone")

	res := s.send(t, http.MethodPost, "/api/v1/auth/logout",
		map[string]string{middleware.RefreshTokenCookie: intruder.RefreshToken, middleware.CSRFCookie: "csrf-727"}, browserHeaders)
	require.Equal(t, http.StatusOK, res.status, res.body)

	s.assertCut(t, intruder, "right after the logout")
	s.assertWorks(t, phone, "another session of the same user")
	s.resetPassword(t)
	s.assertCut(t, intruder, "after the reset")
}
