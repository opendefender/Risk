// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).

package handler

import (
	"context"
	"net/url"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/utils"
	"github.com/rs/zerolog/log"

	appauth "github.com/opendefender/openrisk/internal/application/auth"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/audittrail"
	"github.com/opendefender/openrisk/internal/middleware"
)

// Accepting an organisation invitation through an identity provider (#1165).
//
// The flow is the sign-in flow with one difference: /login was given the
// invitation's token, which waits in the server-side flow record, and the
// callback accepts that invitation instead of looking an account up. A failure
// goes back to the invitation screen, where the person can try another way.

// maxInvitationTokenLen bounds what /login stores. Our tokens are 43 characters.
const maxInvitationTokenLen = 128

// OAuthInvitationAcceptor creates the account an invitation is accepted by.
// *membership.Service implements it.
type OAuthInvitationAcceptor interface {
	AcceptInvitationWithIdentity(ctx context.Context, token string, identity appauth.OAuthIdentity) (*domain.User, error)
}

// ConfigureOAuth2Invitations wires invitation acceptance through a provider.
func ConfigureOAuth2Invitations(a OAuthInvitationAcceptor) { oauthInvitations = a }

// OAuth2Providers lists the providers this deployment has configured, so a
// screen offers only the ones that can work.
//
// GET /auth/oauth2/providers. Public: an invitee has no session. It says nothing
// the sign-in redirects do not already say.
func OAuth2Providers(c *fiber.Ctx) error {
	configured := []string{}
	for _, p := range []string{"google", "github", "azure"} {
		if cfg := providerConfig(p); cfg != nil && cfg.ClientID != "" {
			configured = append(configured, p)
		}
	}
	if samlProvider != nil {
		configured = append(configured, samlProviderName)
	}
	return c.JSON(fiber.Map{"providers": configured})
}

// acceptOAuthInvitation finishes a flow that carries an invitation.
func acceptOAuthInvitation(c *fiber.Ctx, token string, identity appauth.OAuthIdentity, locale string) error {
	if oauthInvitations == nil {
		return oauthInvitationFailure(c, "internal", identity.Provider, locale, token)
	}
	user, err := oauthInvitations.AcceptInvitationWithIdentity(c.UserContext(), token, identity)
	if err != nil {
		code := oauthErrorCode(err)
		if code == "internal" {
			switch domain.HTTPStatusFromError(err) {
			case fiber.StatusNotFound, fiber.StatusGone, fiber.StatusConflict:
				// The screen previews the token again and says which it is:
				// unknown, expired, revoked or already used. A conflict is the
				// last one, found by losing a race.
				code = "invitation_invalid"
			default:
				log.Error().Err(err).Str("provider", identity.Provider).Msg("oauth: could not accept the invitation")
			}
		}
		return oauthInvitationFailure(c, code, identity.Provider, locale, token)
	}
	return issueSSOSession(c, user, identity.Provider, "", locale)
}

// oauthFlowFailure ends a failed flow where it started: on the invitation screen
// when it was accepting one, on the login screen otherwise.
func oauthFlowFailure(c *fiber.Ctx, code, provider, locale, invitation string) error {
	if invitation == "" {
		return oauthFailure(c, code, provider, locale)
	}
	return oauthInvitationFailure(c, code, provider, locale, invitation)
}

// oauthInvitationFailure sends the browser back to the invitation it came from.
// The token is in that URL already: it is the link the person was mailed.
func oauthInvitationFailure(c *fiber.Ctx, code, provider, locale, token string) error {
	q := url.Values{"error": {code}}
	for k, v := range map[string]string{"token": token, "provider": provider, "lang": locale} {
		if v != "" {
			q.Set(k, v)
		}
	}
	return c.Redirect(oauthAppBaseURL+"/invitations/accept?"+q.Encode(), fiber.StatusFound)
}

// withSSOAuditActor stamps where the callback came from, so an account it creates
// is journalled with an address. There is no session yet to take it from.
func withSSOAuditActor(c *fiber.Ctx) context.Context {
	return audittrail.WithActor(c.UserContext(), audittrail.Actor{
		IPAddress: utils.CopyString(c.IP()),
		UserAgent: utils.CopyString(c.Get(fiber.HeaderUserAgent)),
		RequestID: utils.CopyString(middleware.RequestID(c)),
	})
}
