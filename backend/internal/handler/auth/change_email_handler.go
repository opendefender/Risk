// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	appauth "github.com/opendefender/openrisk/internal/application/auth"
	coreauth "github.com/opendefender/openrisk/internal/auth"
	"github.com/opendefender/openrisk/internal/clientip"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/middleware"
)

// EmailChangeHandler serves the account email change (#1916, D-171):
// POST /auth/email/change (signed in, password re-proved) and
// POST /auth/email/confirm (public, the link's token is the credential).
type EmailChangeHandler struct {
	request *appauth.RequestEmailChangeUseCase
	confirm *appauth.ConfirmEmailChangeUseCase
	baseURL string
	audit   *coreauth.AuditService
}

// NewEmailChangeHandler builds the handler. baseURL is the SPA origin the link
// points at, the same value the password-reset link uses.
func NewEmailChangeHandler(
	request *appauth.RequestEmailChangeUseCase,
	confirm *appauth.ConfirmEmailChangeUseCase,
	baseURL string,
	audit *coreauth.AuditService,
) *EmailChangeHandler {
	return &EmailChangeHandler{request: request, confirm: confirm, baseURL: baseURL, audit: audit}
}

type changeEmailRequest struct {
	NewEmail        string `json:"new_email"`
	CurrentPassword string `json:"current_password"`
	Locale          string `json:"locale,omitempty"`
}

// RequestChange starts an email change for the signed-in user.
//
// The user comes from the session, never from the body. The errors that the
// password change already defines keep its status codes and body shape.
func (h *EmailChangeHandler) RequestChange(c *fiber.Ctx) error {
	mwCtx := middleware.GetContext(c)
	if mwCtx == nil || mwCtx.UserID == uuid.Nil || h.request == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "authentication required"})
	}
	// Same rule as the password change: a script's token does not move the
	// account's sign-in address.
	if c.Locals("is_pat") == true {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "personal access tokens cannot change the email address"})
	}
	var req changeEmailRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	locale := resolveLocale(c, req.Locale)
	userID := mwCtx.UserID

	err := h.request.Execute(c.UserContext(), appauth.RequestEmailChangeInput{
		UserID:          userID,
		NewEmail:        req.NewEmail,
		CurrentPassword: req.CurrentPassword,
		Locale:          locale,
		IP:              clientip.FromFiber(c),
		UserAgent:       c.Get("User-Agent"),
		BaseURL:         h.baseURL,
	})

	fail := func(status int, reason, code, message string, extra fiber.Map) error {
		h.logAudit(c, &userID, coreauth.AuditActionEmailChangeRequest, false, &reason)
		body := fiber.Map{"error": message, "code": code}
		for k, v := range extra {
			body[k] = v
		}
		return c.Status(status).JSON(body)
	}

	switch {
	case err == nil:
		h.logAudit(c, &userID, coreauth.AuditActionEmailChangeRequest, true, nil)
		return c.Status(fiber.StatusAccepted).JSON(fiber.Map{"status": "pending"})
	case errors.Is(err, appauth.ErrCurrentPasswordIncorrect):
		return fail(fiber.StatusForbidden, "wrong_current_password", "wrong_current_password",
			pick(locale, "Le mot de passe actuel est incorrect.", "The current password is incorrect."), nil)
	case errors.Is(err, appauth.ErrNoLocalPassword):
		return fail(fiber.StatusConflict, "no_local_password", "no_local_password",
			pick(locale,
				"Ce compte se connecte via votre fournisseur d'identité : son adresse e-mail se change chez lui.",
				"This account signs in through your identity provider: its email address is changed there."), nil)
	}

	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		reason := appErr.Reason
		if reason == "" {
			reason = "rejected"
		}
		switch reason {
		case appauth.ReasonRateLimited:
			secs := int(domain.RetryAfterFromError(err).Seconds())
			c.Set(fiber.HeaderRetryAfter, strconv.Itoa(secs))
			return fail(appErr.Code, reason, reason, emailChangeMessage(locale, reason),
				fiber.Map{"retry_after": secs})
		case appauth.ReasonInvalidEmail, appauth.ReasonSameEmail, appauth.ReasonEmailTaken:
			return fail(appErr.Code, reason, reason, emailChangeMessage(locale, reason), nil)
		}
		return fail(appErr.Code, reason, reason, domain.MessageFromError(err), nil)
	}
	return fail(fiber.StatusInternalServerError, "internal", "internal", genericFailure(locale), nil)
}

type confirmEmailRequest struct {
	Token  string `json:"token"`
	Locale string `json:"locale,omitempty"`
}

// ConfirmChange completes an email change from the link's token.
//
// Public: the token is the credential. One 400 covers unknown, expired and
// already-used tokens and inactive accounts alike.
func (h *EmailChangeHandler) ConfirmChange(c *fiber.Ctx) error {
	if h.confirm == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "email change is not available"})
	}
	var req confirmEmailRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	locale := resolveLocale(c, req.Locale)

	out, err := h.confirm.Execute(c.UserContext(), appauth.ConfirmEmailChangeInput{
		Token:     req.Token,
		Locale:    locale,
		IP:        clientip.FromFiber(c),
		UserAgent: c.Get("User-Agent"),
	})

	// The success entry is written by the use case, in the change's transaction.
	// Only failures are logged here, with a reason code and never the token.
	switch {
	case err == nil || (errors.Is(err, appauth.ErrEmailChangeSessionsNotRevoked) && out != nil):
		// The sessions of this browser are dead (or are about to be): do not keep
		// sending their cookies.
		middleware.ClearSessionCookies(c)
		return c.JSON(fiber.Map{"email": out.Email, "sessions_revoked": out.SessionsRevoked})
	}

	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		reason := appErr.Reason
		if reason == "" {
			reason = "rejected"
		}
		h.logAudit(c, nil, coreauth.AuditActionEmailChange, false, &reason)
		return c.Status(appErr.Code).JSON(fiber.Map{
			"error": emailChangeMessage(locale, reason),
			"code":  reason,
		})
	}
	reason := "internal"
	h.logAudit(c, nil, coreauth.AuditActionEmailChange, false, &reason)
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": genericFailure(locale), "code": "internal"})
}

func (h *EmailChangeHandler) logAudit(c *fiber.Ctx, userID *uuid.UUID, action coreauth.AuditAction, success bool, reason *string) {
	if h.audit == nil {
		return
	}
	_ = h.audit.LogFiber(c, userID, nil, action, success, reason)
}

func emailChangeMessage(locale, reason string) string {
	switch reason {
	case appauth.ReasonInvalidEmail:
		return pick(locale, "Cette adresse e-mail n'est pas valide.", "This email address is not valid.")
	case appauth.ReasonSameEmail:
		return pick(locale, "Cette adresse est déjà celle du compte.", "This is already the account's address.")
	case appauth.ReasonEmailTaken:
		return pick(locale, "Cette adresse est déjà utilisée par un autre compte.", "This address is already used by another account.")
	case appauth.ReasonRateLimited:
		return pick(locale, "Trop de demandes de changement d'adresse. Réessayez dans une heure.", "Too many email change requests. Try again in an hour.")
	case appauth.ReasonInvalidToken:
		return pick(locale,
			"Ce lien n'est plus valide : il a peut-être expiré ou déjà été utilisé. Demandez-en un nouveau.",
			"This link is no longer valid: it may have expired or already been used. Request a new one.")
	}
	return genericFailure(locale)
}
