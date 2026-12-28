// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial

package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/crewjam/saml"
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/require"

	appauth "github.com/opendefender/openrisk/internal/application/auth"
	"github.com/opendefender/openrisk/internal/infrastructure/samlsp"
	"github.com/opendefender/openrisk/internal/infrastructure/samlsp/samltest"
	"github.com/opendefender/openrisk/internal/service"
)

// SAML sign-in through the real routes, answered by a test identity provider
// that signs its assertions (#1045).

type samlFixture struct {
	t   *testing.T
	app *fiber.App
	idp *samltest.IDP
	fx  *ssoFixture
}

func newSAMLFixture(t *testing.T) *samlFixture {
	t.Helper()
	fx := setupSSOSession(t, nil)
	idp := samltest.New(t)
	provider, err := samlsp.New(samlsp.Config{IDPMetadataFile: idp.MetadataFile(), EntityID: samltest.EntityID, ACSURL: samltest.ACSURL})
	require.NoError(t, err)

	prevProvider, prevStates, prevResolver, prevInv := samlProvider, oauthStateService, oauthResolver, oauthInvitations
	t.Cleanup(func() {
		samlProvider, oauthStateService, oauthResolver, oauthInvitations = prevProvider, prevStates, prevResolver, prevInv
	})
	ConfigureSAML2(provider)
	oauthStateService = service.NewOAuthStateService()
	oauthResolver = appauth.NewResolveOAuthIdentityUseCase(linkedUserRepo{fx.user}, linkedRepo{fx.user.ID})

	app := fiber.New()
	app.Get("/api/v1/auth/oauth2/providers", OAuth2Providers)
	app.Get("/api/v1/auth/saml2/login", SAML2InitiateLogin)
	app.Get("/api/v1/auth/saml2/metadata", SAMLMetadata)
	app.Post("/api/v1/auth/saml2/acs", SAML2ACS)
	return &samlFixture{t: t, app: app, idp: idp, fx: fx}
}

func (f *samlFixture) get(path string) *http.Response {
	f.t.Helper()
	resp, err := f.app.Test(httptest.NewRequest(http.MethodGet, path, nil), -1)
	require.NoError(f.t, err)
	return resp
}

// start begins a sign-in and returns the redirect, the state and the cookie.
func (f *samlFixture) start(query string) (redirect, state string, cookie *http.Cookie) {
	f.t.Helper()
	resp := f.get("/api/v1/auth/saml2/login" + query)
	require.Equal(f.t, http.StatusFound, resp.StatusCode)
	redirect = resp.Header.Get("Location")
	u, err := url.Parse(redirect)
	require.NoError(f.t, err)
	require.Equal(f.t, "idp.example.com", u.Host)
	cookie = cookiesByName(resp)[SAMLFlowCookie]
	require.NotNil(f.t, cookie)
	return redirect, u.Query().Get("RelayState"), cookie
}

func (f *samlFixture) answer(redirect string, edit func(*samltest.Reply)) string {
	f.t.Helper()
	md, err := io.ReadAll(f.get("/api/v1/auth/saml2/metadata").Body)
	require.NoError(f.t, err)
	r := samltest.Reply{Metadata: md, Redirect: redirect, NameID: "u-1", Attributes: map[string][]string{"mail": {"member@opendefender.io"}}}
	if edit != nil {
		edit(&r)
	}
	return f.idp.Respond(r)
}

func (f *samlFixture) post(response, state, cookie string) *http.Response {
	f.t.Helper()
	form := url.Values{"SAMLResponse": {response}, "RelayState": {state}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/saml2/acs", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: SAMLFlowCookie, Value: cookie})
	}
	resp, err := f.app.Test(req, -1)
	require.NoError(f.t, err)
	return resp
}

func requireSAMLLoginError(t *testing.T, resp *http.Response, code string) {
	t.Helper()
	require.Equal(t, http.StatusFound, resp.StatusCode)
	loc, err := resp.Location()
	require.NoError(t, err)
	require.Equal(t, "/login", loc.Path)
	require.Equal(t, code, loc.Query().Get("error"))
	require.NotContains(t, cookiesByName(resp), "or_access")
}

func TestSAMLACS_Success(t *testing.T) {
	f := newSAMLFixture(t)
	redirect, state, cookie := f.start("?return_to=%2Frisks")
	require.True(t, cookie.HttpOnly)
	require.True(t, cookie.Secure)
	require.Equal(t, http.SameSiteNoneMode, cookie.SameSite)
	require.Equal(t, "/api/v1/auth/saml2/acs", cookie.Path)

	resp := f.post(f.answer(redirect, nil), state, cookie.Value)

	requireSessionCookiesWithoutLeak(t, resp)
	require.Equal(t, ssoTestBase+"/auth/sso/complete?next=%2Frisks", resp.Header.Get("Location"))
	require.Empty(t, cookiesByName(resp)[SAMLFlowCookie].Value, "the flow cookie is spent")
}

func TestSAMLACS_Unauthorized(t *testing.T) {
	for name, edit := range map[string]func(*samltest.Reply){
		"unsigned": func(r *samltest.Reply) { r.Unsigned = true },
		"tampered": func(r *samltest.Reply) {
			r.Tamper = func(b []byte) []byte {
				return bytes.ReplaceAll(b, []byte("member@opendefender.io"), []byte("admin@opendefender.io"))
			}
		},
		"wrong audience": func(r *samltest.Reply) {
			r.Edit = func(a *saml.Assertion) { a.Conditions.AudienceRestrictions[0].Audience.Value = "https://other.example" }
		},
		"expired": func(r *samltest.Reply) {
			r.Edit = func(a *saml.Assertion) { a.Conditions.NotOnOrAfter = a.IssueInstant.AddDate(0, 0, -1) }
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newSAMLFixture(t)
			redirect, state, cookie := f.start("")
			requireSAMLLoginError(t, f.post(f.answer(redirect, edit), state, cookie.Value), "assertion_rejected")
		})
	}
}

func TestSAMLACS_NotFound(t *testing.T) {
	f := newSAMLFixture(t)
	redirect, state, cookie := f.start("")
	response := f.answer(redirect, nil)

	t.Run("another browser", func(t *testing.T) {
		requireSAMLLoginError(t, f.post(response, state, ""), "state_invalid")
	})
	t.Run("a flow we never started", func(t *testing.T) {
		requireSAMLLoginError(t, f.post(response, "unknown", "unknown"), "state_invalid")
	})
	t.Run("InResponseTo names another request", func(t *testing.T) {
		_, otherState, otherCookie := f.start("")
		requireSAMLLoginError(t, f.post(response, otherState, otherCookie.Value), "assertion_rejected")
	})
	t.Run("the same response twice", func(t *testing.T) {
		requireSessionCookiesWithoutLeak(t, f.post(response, state, cookie.Value))
		requireSAMLLoginError(t, f.post(response, state, cookie.Value), "state_invalid")
	})
}

func TestSAMLACS_RefusedByTheIdentityProvider(t *testing.T) {
	f := newSAMLFixture(t)
	redirect, state, cookie := f.start("")
	response := f.answer(redirect, func(r *samltest.Reply) { r.StatusCode = saml.StatusResponder })
	requireSAMLLoginError(t, f.post(response, state, cookie.Value), "provider_error")
}

func TestSAMLACS_LogsABoundedReason(t *testing.T) {
	var logged bytes.Buffer
	prev := log.Logger
	t.Cleanup(func() { log.Logger = prev })
	log.Logger = zerolog.New(&logged)

	f := newSAMLFixture(t)
	redirect, state, cookie := f.start("")
	response := f.answer(redirect, func(r *samltest.Reply) {
		r.StatusCode, r.Unsigned = saml.StatusResponder, true // anyone can post this
		r.Tamper = func(b []byte) []byte {
			return bytes.ReplaceAll(b, []byte("refused"), bytes.Repeat([]byte("secret "), 5000))
		}
	})
	requireSAMLLoginError(t, f.post(response, state, cookie.Value), "provider_error")
	require.Contains(t, logged.String(), saml.StatusResponder)
	require.NotContains(t, logged.String(), "secret")

	require.Len(t, clip(strings.Repeat("a", 600), 500), 500+len("…"))
}

func TestSAMLACS_AcceptsAnInvitation(t *testing.T) {
	f := newSAMLFixture(t)
	acceptor := &fakeAcceptor{user: f.fx.user}
	oauthInvitations, oauthResolver = acceptor, nil

	redirect, state, cookie := f.start("?invitation=tok-123&lang=en")
	require.NotContains(t, redirect, "tok-123")
	resp := f.post(f.answer(redirect, nil), state, cookie.Value)
	requireSessionCookiesWithoutLeak(t, resp)
	require.Equal(t, "tok-123", acceptor.token)
	require.Equal(t, "saml2", acceptor.identity.Provider)
	require.Equal(t, "member@opendefender.io", acceptor.identity.Email)
	require.True(t, acceptor.identity.EmailVerified)

	// A refused assertion goes back to the invitation and accepts nothing.
	redirect, state, cookie = f.start("?invitation=tok-123")
	resp = f.post(f.answer(redirect, func(r *samltest.Reply) { r.Unsigned = true }), state, cookie.Value)
	requireInvitationFailure(t, resp, "assertion_rejected", "tok-123")
	require.Equal(t, 1, acceptor.calls)
}

func TestSAMLMetadata_OnlyWhileSAMLIsOn(t *testing.T) {
	f := newSAMLFixture(t)
	resp := f.get("/api/v1/auth/saml2/metadata")
	require.Equal(t, http.StatusOK, resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Contains(t, string(body), `WantAssertionsSigned="true"`)

	ConfigureSAML2(nil)
	requireSAMLLoginError(t, f.get("/api/v1/auth/saml2/metadata"), "provider_not_configured")
}

func TestOAuth2Providers_ListsSAMLWhenItIsOn(t *testing.T) {
	f := newSAMLFixture(t)
	list := func() []string {
		var out struct{ Providers []string }
		require.NoError(t, json.NewDecoder(f.get("/api/v1/auth/oauth2/providers").Body).Decode(&out))
		return out.Providers
	}
	require.Contains(t, list(), "saml2")
	ConfigureSAML2(nil)
	require.NotContains(t, list(), "saml2")
}
