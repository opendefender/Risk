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

// EmailVerificationHandler serves the confirmation of a sign-up address (#1869):
// POST /auth/email/verify (public, the link's token is the credential) and
// POST /auth/email/verify/resend (signed in).
type EmailVerificationHandler struct {
	// send is nil when the step is off: there is nothing to send, and every
	// account counts as confirmed.
	send    *appauth.SendEmailVerificationUseCase
	confirm *appauth.ConfirmEmailVerificationUseCase
	users   UserByIDReader
	audit   *coreauth.AuditService
}

// NewEmailVerificationHandler builds the handler.
func NewEmailVerificationHandler(
	send *appauth.SendEmailVerificationUseCase,
	confirm *appauth.ConfirmEmailVerificationUseCase,
	users UserByIDReader,
	audit *coreauth.AuditService,
) *EmailVerificationHandler {
	return &EmailVerificationHandler{send: send, confirm: confirm, users: users, audit: audit}
}

type emailVerificationRequest struct {
	Token  string `json:"token,omitempty"`
	Locale string `json:"locale,omitempty"`
}

// Verify confirms an address from the link's token.
//
// Public: the link may be opened in a browser that holds no session. One 400
// covers unknown, expired and already-used links.
func (h *EmailVerificationHandler) Verify(c *fiber.Ctx) error {
	var req emailVerificationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	locale := resolveLocale(c, req.Locale)
	err := h.confirm.Execute(c.UserContext(), appauth.ConfirmEmailVerificationInput{
		Token:     req.Token,
		IP:        clientip.FromFiber(c),
		UserAgent: c.Get("User-Agent"),
	})
	if err == nil {
		// The success entry is written in the confirmation's own transaction.
		return c.JSON(fiber.Map{"status": "confirmed"})
	}
	return h.fail(c, nil, coreauth.AuditActionEmailVerify, locale, err)
}

// Resend mails a new link to the signed-in user's address and spends the
// earlier ones.
func (h *EmailVerificationHandler) Resend(c *fiber.Ctx) error {
	mwCtx := middleware.GetContext(c)
	if mwCtx == nil || mwCtx.UserID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "authentication required"})
	}
	// The body is optional: it only carries the language.
	var req emailVerificationRequest
	_ = c.BodyParser(&req)
	locale := resolveLocale(c, req.Locale)
	if h.send == nil {
		return c.JSON(fiber.Map{"status": "confirmed"})
	}

	userID := mwCtx.UserID
	user, err := h.users.GetByID(c.UserContext(), userID)
	if err != nil {
		return h.fail(c, &userID, coreauth.AuditActionEmailVerifySend, locale, err)
	}
	if user == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}
	sent, err := h.send.Execute(c.UserContext(), appauth.SendEmailVerificationInput{
		UserID: userID, FullName: user.FullName, Locale: locale,
	})
	if err != nil {
		return h.fail(c, &userID, coreauth.AuditActionEmailVerifySend, locale, err)
	}
	if !sent {
		return c.JSON(fiber.Map{"status": "confirmed"})
	}
	h.logAudit(c, &userID, coreauth.AuditActionEmailVerifySend, true, nil)
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{"status": "sent"})
}

func (h *EmailVerificationHandler) fail(c *fiber.Ctx, userID *uuid.UUID, action coreauth.AuditAction, locale string, err error) error {
	status, reason, message := fiber.StatusInternalServerError, "internal", genericFailure(locale)
	body := fiber.Map{}
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		switch appErr.Reason {
		case appauth.ReasonInvalidToken:
			status, reason = appErr.Code, appErr.Reason
			message = pick(locale,
				"Ce lien n'est plus valide : il a peut-être expiré ou déjà été utilisé. Demandez-en un nouveau.",
				"This link is no longer valid: it may have expired or already been used. Request a new one.")
		case appauth.ReasonRateLimited:
			status, reason = appErr.Code, appErr.Reason
			message = pick(locale,
				"Trop d'e-mails de confirmation demandés. Réessayez dans une heure.",
				"Too many confirmation emails requested. Try again in an hour.")
			secs := int(domain.RetryAfterFromError(err).Seconds())
			c.Set(fiber.HeaderRetryAfter, strconv.Itoa(secs))
			body["retry_after"] = secs
		}
	}
	h.logAudit(c, userID, action, false, &reason)
	body["error"], body["code"] = message, reason
	return c.Status(status).JSON(body)
}

func (h *EmailVerificationHandler) logAudit(c *fiber.Ctx, userID *uuid.UUID, action coreauth.AuditAction, success bool, reason *string) {
	if h.audit == nil {
		return
	}
	_ = h.audit.LogFiber(c, userID, nil, action, success, reason)
}
