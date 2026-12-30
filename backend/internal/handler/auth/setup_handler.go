// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth

import (
	"errors"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/application/setup"
	coreauth "github.com/opendefender/openrisk/internal/auth"
	"github.com/opendefender/openrisk/internal/domain"
)

// SetupHandler serves the two public routes of the first-administrator setup
// (#1917). It parses, delegates to setup.CompleteSetupUseCase and maps the typed
// error to a status through domain.HTTPStatusFromError, the one mapping.
type SetupHandler struct {
	uc    *setup.CompleteSetupUseCase
	audit *coreauth.AuditService
}

func NewSetupHandler(uc *setup.CompleteSetupUseCase, audit *coreauth.AuditService) *SetupHandler {
	return &SetupHandler{uc: uc, audit: audit}
}

// Status answers whether the setup page is open, and nothing else: no token,
// no path, no count, no version.
func (h *SetupHandler) Status(c *fiber.Ctx) error {
	needs, err := h.uc.NeedsSetup(c.UserContext())
	if err != nil {
		log.Printf("setup status: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": genericFailure(resolveLocale(c, "")), "code": "internal_error"})
	}
	return c.JSON(fiber.Map{"needs_setup": needs})
}

type completeSetupRequest struct {
	Token            string `json:"token"`
	FullName         string `json:"full_name"`
	Email            string `json:"email"`
	Password         string `json:"password"`
	OrganizationName string `json:"organization_name"`
	Locale           string `json:"locale,omitempty"`
}

// CompleteSetup creates the first administrator. It answers 201 {"email"}; no
// session is issued, the operator signs in with /auth/login like anyone else,
// which keeps every sign-in rule (MFA policy, lockout, audit) in one path.
//
//	404 setup_not_available   no setup pending, or users already exist
//	403 invalid_setup_token   wrong token (not 401: the SPA reads a 401 as an expired session)
//	400 invalid_email | invalid_fields | weak_password (with "assessment")
//	409 setup_already_done    another request created the administrator first
func (h *SetupHandler) CompleteSetup(c *fiber.Ctx) error {
	var req completeSetupRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body", "code": "invalid_request"})
	}
	locale := resolveLocale(c, req.Locale)

	out, err := h.uc.Execute(c.UserContext(), setup.Input{
		Token:            req.Token,
		FullName:         req.FullName,
		Email:            req.Email,
		Password:         req.Password,
		OrganizationName: req.OrganizationName,
	})
	if err != nil {
		return h.fail(c, err, locale)
	}

	h.logAudit(c, true, nil, &out.UserID)
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"email": out.Email})
}

func (h *SetupHandler) fail(c *fiber.Ctx, err error, locale string) error {
	var weak *setup.WeakPasswordError
	if errors.As(err, &weak) {
		reason := setup.ReasonWeakPassword
		h.logAudit(c, false, &reason, nil)
		message := weak.App.Message
		if len(weak.Assessment.Blocking) > 0 {
			message = weak.Assessment.Blocking[0].Localised(locale)
		}
		return c.Status(domain.HTTPStatusFromError(err)).JSON(fiber.Map{
			"error":      message,
			"code":       reason,
			"assessment": weak.Assessment,
		})
	}

	var appErr *domain.AppError
	if errors.As(err, &appErr) && appErr.Reason != "" {
		// A closed setup answers 404 to anyone: not worth an audit row per probe.
		if appErr.Reason != setup.ReasonNotAvailable {
			h.logAudit(c, false, &appErr.Reason, nil)
		}
		return c.Status(domain.HTTPStatusFromError(err)).JSON(fiber.Map{
			"error": appErr.Message,
			"code":  appErr.Reason,
		})
	}

	log.Printf("setup: %v", err)
	reason := "internal_error"
	h.logAudit(c, false, &reason, nil)
	return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": genericFailure(locale), "code": reason})
}

// logAudit never receives the token: only a reason code and, on success, the new
// administrator's id.
func (h *SetupHandler) logAudit(c *fiber.Ctx, success bool, reason *string, userID *uuid.UUID) {
	if h.audit == nil {
		return
	}
	_ = h.audit.LogFiber(c, userID, nil, coreauth.AuditActionSetupAdmin, success, reason)
}
