// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial

package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	appauth "github.com/opendefender/openrisk/internal/application/auth"
	"github.com/opendefender/openrisk/internal/application/membership"
	"github.com/opendefender/openrisk/internal/domain"
)

// fakeAcceptor stands in for the membership service.
type fakeAcceptor struct {
	user     *domain.User
	err      error
	token    string
	identity appauth.OAuthIdentity
	calls    int
}

func (f *fakeAcceptor) AcceptInvitationWithIdentity(_ context.Context, token string, id appauth.OAuthIdentity) (*domain.User, error) {
	f.calls++
	f.token, f.identity = token, id
	return f.user, f.err
}

func invitationFlow(t *testing.T, acceptor OAuthInvitationAcceptor) (app *fiber.App, p *stubProvider) {
	t.Helper()
	p = newStubProvider(t)
	p.userInfo = map[string]any{"id": "google-sub-1", "email": "member@opendefender.app", "verified_email": true, "name": "Member"}
	app = newOAuthTestApp(t, "google", p)
	prev, prevResolver := oauthInvitations, oauthResolver
	t.Cleanup(func() { oauthInvitations, oauthResolver = prev, prevResolver })
	oauthInvitations, oauthResolver = acceptor, nil
	return app, p
}

func startInvitationFlow(t *testing.T, app *fiber.App, token string) (state string, resp *http.Response) {
	t.Helper()
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/auth/oauth2/login/google?lang=en&invitation="+url.QueryEscape(token), nil), -1)
	require.NoError(t, err)
	require.Equal(t, http.StatusFound, resp.StatusCode)
	loc, err := resp.Location()
	require.NoError(t, err)
	return loc.Query().Get("state"), resp
}

func finishInvitationFlow(t *testing.T, app *fiber.App, p *stubProvider, state string) *http.Response {
	t.Helper()
	code := "auth-code-" + state
	registerChallengeForCode(t, p, "google", state, code)
	return callbackWithCookie(t, app, "google", "state="+state+"&code="+code, state)
}

func requireInvitationFailure(t *testing.T, resp *http.Response, code, token string) {
	t.Helper()
	require.Equal(t, http.StatusFound, resp.StatusCode)
	loc, err := resp.Location()
	require.NoError(t, err)
	require.Equal(t, "/invitations/accept", loc.Path)
	require.Equal(t, code, loc.Query().Get("error"))
	require.Equal(t, token, loc.Query().Get("token"))
	for _, ck := range resp.Cookies() {
		require.NotContains(t, []string{"or_access", "or_refresh", "or_csrf"}, ck.Name)
	}
}

func TestOAuthInvitation_Success(t *testing.T) {
	fx := setupSSOSession(t, nil)
	acceptor := &fakeAcceptor{user: fx.user}
	app, p := invitationFlow(t, acceptor)

	state, start := startInvitationFlow(t, app, "tok-123")
	require.NotContains(t, start.Header.Get("Location"), "tok-123", "the provider must never see the invitation token")
	resp := finishInvitationFlow(t, app, p, state)

	requireSessionCookiesWithoutLeak(t, resp)
	require.Equal(t, ssoTestBase+"/auth/sso/complete", resp.Header.Get("Location"))
	require.Equal(t, "tok-123", acceptor.token)
	require.Equal(t, "google-sub-1", acceptor.identity.Subject)
	require.True(t, acceptor.identity.EmailVerified)
}

func TestOAuthInvitation_RefusalsReturnToTheInvitation(t *testing.T) {
	for want, err := range map[string]error{
		"invitation_mismatch":       membership.ErrInvitationIdentityMismatch,
		"invitation_account_exists": membership.ErrInvitationAccountExists,
		"identity_in_use":           membership.ErrProviderIdentityInUse,
		"email_unverified":          appauth.ErrOAuthEmailUnverified,
		"invitation_invalid":        domain.NewConflictError("invitation", "status"),
		"internal":                  domain.NewInternalError("boom"),
	} {
		t.Run(want, func(t *testing.T) {
			setupSSOSession(t, nil)
			app, p := invitationFlow(t, &fakeAcceptor{err: err})
			state, _ := startInvitationFlow(t, app, "tok-123")
			requireInvitationFailure(t, finishInvitationFlow(t, app, p, state), want, "tok-123")
		})
	}
}

func TestOAuthInvitation_CancelledAtTheProvider(t *testing.T) {
	acceptor := &fakeAcceptor{}
	app, _ := invitationFlow(t, acceptor)

	state, _ := startInvitationFlow(t, app, "tok-123")
	resp := callbackWithCookie(t, app, "google", "state="+state+"&error=access_denied", state)
	requireInvitationFailure(t, resp, "access_denied", "tok-123")

	// Another browser must not learn the token from somebody else's state.
	state, _ = startInvitationFlow(t, app, "tok-456")
	resp = callbackWithCookie(t, app, "google", "state="+state+"&error=access_denied", "")
	require.NotContains(t, resp.Header.Get("Location"), "tok-456")
	require.True(t, strings.HasPrefix(resp.Header.Get("Location"), oauthAppBaseURL+"/login?"))
	require.Zero(t, acceptor.calls)
}

func TestOAuthInvitation_UnwiredFailsClosed(t *testing.T) {
	setupSSOSession(t, nil)
	app, p := invitationFlow(t, nil)
	state, _ := startInvitationFlow(t, app, "tok-123")
	requireInvitationFailure(t, finishInvitationFlow(t, app, p, state), "internal", "tok-123")
}

func TestOAuthInvitation_OversizedTokenIsNotStored(t *testing.T) {
	app, _ := invitationFlow(t, &fakeAcceptor{})
	_, resp := startInvitationFlow(t, app, strings.Repeat("a", maxInvitationTokenLen+1))
	requireInvitationFailure(t, resp, "invitation_invalid", "")
}

func TestOAuth2Providers_ListsOnlyTheConfiguredOnes(t *testing.T) {
	prev := oauth2Config
	t.Cleanup(func() { oauth2Config = prev })
	app := fiber.New()
	app.Get("/p", OAuth2Providers)

	for _, tc := range []struct {
		cfg  *OAuth2Config
		want []string
	}{
		{nil, []string{}},
		{&OAuth2Config{GoogleConfig: &oauth2.Config{}, GitHubConfig: &oauth2.Config{ClientID: "x", ClientSecret: "y"}}, []string{"github"}},
	} {
		oauth2Config = tc.cfg
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/p", nil), -1)
		require.NoError(t, err)
		var body struct {
			Providers []string `json:"providers"`
		}
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
		require.Equal(t, tc.want, body.Providers)
	}
}
