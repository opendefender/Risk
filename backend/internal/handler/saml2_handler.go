// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package handler

import (
	"crypto/subtle"
	"errors"
	"strings"
	"time"

	"github.com/crewjam/saml"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/utils"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	appauth "github.com/opendefender/openrisk/internal/application/auth"
	"github.com/opendefender/openrisk/internal/infrastructure/samlsp"
	"github.com/opendefender/openrisk/internal/service"
)

// SAML sign-in (#1045, ADR 0018).
//
// It was turned off by #866 because a hand-written parser believed any XML it
// was posted. Verification now belongs to internal/infrastructure/samlsp. SAML
// is off until the operator gives the identity provider's metadata, and while it
// is off the three routes below send the browser to the login screen.
//
// Once the identity is proven, the rules are those of the OAuth2 callback: same
// linking, same invitation, same MFA gate, same session.

const samlProviderName = "saml2"

// SAMLFlowCookie binds a sign-in to the browser that started it. The identity
// provider answers with a cross-site POST, which a Lax cookie does not
// accompany, so this one is SameSite=None. It holds only the flow's random ID.
const SAMLFlowCookie = "or_saml_flow"

var samlProvider *samlsp.Provider

// ConfigureSAML2 turns SAML on. A nil provider leaves it off.
func ConfigureSAML2(p *samlsp.Provider) { samlProvider = p }

func samlFlowCookie(value string, maxAge time.Duration) *fiber.Cookie {
	return &fiber.Cookie{
		Name:     SAMLFlowCookie,
		Value:    value,
		Path:     samlProvider.ACSPath(),
		MaxAge:   int(maxAge / time.Second),
		Expires:  time.Now().Add(maxAge),
		HTTPOnly: true,
		// Browsers drop a SameSite=None cookie that is not Secure. They accept a
		// Secure one from http://localhost.
		Secure:   true,
		SameSite: fiber.CookieSameSiteNoneMode,
	}
}

// SAML2InitiateLogin sends the browser to the identity provider. It takes the
// `return_to`, `lang` and `invitation` parameters of the OAuth2 login.
func SAML2InitiateLogin(c *fiber.Ctx) error {
	locale := oauthLocale(c)
	invitation := utils.CopyString(c.Query("invitation"))
	if len(invitation) > maxInvitationTokenLen {
		return oauthInvitationFailure(c, "invitation_invalid", samlProviderName, locale, "")
	}
	if samlProvider == nil {
		return oauthFlowFailure(c, "provider_not_configured", samlProviderName, locale, invitation)
	}

	state := uuid.NewString()
	target, requestID, err := samlProvider.Start(state)
	if err != nil {
		log.Error().Err(err).Msg("saml: could not start a sign-in")
		return oauthFlowFailure(c, "internal", samlProviderName, locale, invitation)
	}
	oauthStateService.StoreFlow(&service.OAuthState{
		State:           state,
		Provider:        samlProviderName,
		RequestID:       requestID,
		Locale:          locale,
		ReturnTo:        sanitiseReturnTo(utils.CopyString(c.Query("return_to"))),
		InvitationToken: invitation,
	}, oauthStateTTL)
	c.Cookie(samlFlowCookie(state, oauthStateTTL))
	return c.Redirect(target, fiber.StatusFound)
}

// SAML2ACS receives the identity provider's response. Nothing in it is read
// before the flow it belongs to is found, and nothing is believed before the
// signature is checked.
func SAML2ACS(c *fiber.Ctx) error {
	locale := oauthLocale(c)
	if samlProvider == nil {
		return oauthFailure(c, "provider_not_configured", samlProviderName, locale)
	}

	state := utils.CopyString(c.FormValue("RelayState"))
	cookie := c.Cookies(SAMLFlowCookie)
	bound := cookie != "" && subtle.ConstantTimeCompare([]byte(cookie), []byte(state)) == 1
	c.Cookie(samlFlowCookie("", -time.Hour))
	if !bound {
		// Also where a sign-in started from the identity provider's own portal
		// lands: we made no request, so there is nothing its answer could match.
		return oauthFailure(c, "state_invalid", samlProviderName, locale)
	}
	flow, err := oauthStateService.ConsumeFlow(state, samlProviderName)
	if err != nil {
		return oauthFailure(c, "state_invalid", samlProviderName, locale)
	}
	if flow.Locale != "" {
		locale = flow.Locale
	}

	proven, err := samlProvider.Verify(c.FormValue("SAMLResponse"), flow.RequestID)
	if err != nil {
		code, reason := "assertion_rejected", err.Error()
		var status saml.ErrBadStatus
		if errors.As(err, &status) {
			// The identity provider itself said no; its answer is not a sign-in.
			// Its free text is left out: nothing has been verified at this point.
			code, reason = "provider_error", "status "+status.Status+" "+status.SubStatus
		}
		log.Warn().Str("reason", clip(reason, maxLoggedReason)).Msg("saml: response refused")
		return oauthFlowFailure(c, code, samlProviderName, locale, flow.InvitationToken)
	}

	identity := appauth.OAuthIdentity{
		Provider: samlProviderName,
		Subject:  proven.Subject,
		Email:    proven.Email,
		// The operator chose this one identity provider, and its signature covers
		// the address. docs/SAML_OAUTH2_INTEGRATION.md says what that implies.
		EmailVerified: proven.Email != "",
		FullName:      proven.Name,
	}
	c.SetUserContext(withSSOAuditActor(c))

	if flow.InvitationToken != "" {
		return acceptOAuthInvitation(c, flow.InvitationToken, identity, locale)
	}
	if oauthResolver == nil {
		return oauthFailure(c, "internal", samlProviderName, locale)
	}
	result, err := oauthResolver.Execute(c.UserContext(), identity)
	if err != nil {
		return oauthResolveFailure(c, err, samlProviderName, locale)
	}
	return issueSSOSession(c, result.User, samlProviderName, flow.ReturnTo, locale)
}

// maxLoggedReason bounds what a refused response can write to the log: some
// reasons quote it, and anyone can post one.
const maxLoggedReason = 500

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return strings.ToValidUTF8(s[:n], "") + "…"
}

// SAMLMetadata serves the service provider metadata, once SAML is on.
func SAMLMetadata(c *fiber.Ctx) error {
	if samlProvider == nil {
		return oauthFailure(c, "provider_not_configured", samlProviderName, oauthLocale(c))
	}
	md, err := samlProvider.Metadata()
	if err != nil {
		log.Error().Err(err).Msg("saml: could not build the metadata")
		return oauthFailure(c, "internal", samlProviderName, oauthLocale(c))
	}
	c.Set(fiber.HeaderContentType, "application/samlmetadata+xml")
	return c.Send(md)
}
