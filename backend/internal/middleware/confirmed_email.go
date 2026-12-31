// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package middleware

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// EmailNotConfirmedCode is the machine-readable code the SPA switches on.
const EmailNotConfirmedCode = "EMAIL_NOT_CONFIRMED"

// EmailStatusUnavailableCode is returned when the state could not be read:
// "confirm your address" would send the user after a mail that changes nothing.
const EmailStatusUnavailableCode = "EMAIL_STATUS_UNAVAILABLE"

// EmailConfirmationReader says whether an account's address is confirmed.
type EmailConfirmationReader interface {
	EmailConfirmed(ctx context.Context, userID uuid.UUID) (bool, error)
}

// RequireConfirmedEmail refuses a route to an account whose sign-up address is
// not confirmed yet (#1869, D-180). It guards what reaches other people or takes
// data out: invitations, exports and API tokens.
//
// A nil reader is a no-op: the install sends no mail, or the operator turned the
// step off, and nobody could ever confirm. The state is read on each call, so
// confirming takes effect on the next request without a new session. It applies
// to personal access tokens too.
func RequireConfirmedEmail(reader EmailConfirmationReader) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if reader == nil {
			return c.Next()
		}
		mwCtx := GetContext(c)
		if mwCtx == nil || mwCtx.UserID == uuid.Nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "authentication required"})
		}
		ok, err := reader.EmailConfirmed(c.UserContext(), mwCtx.UserID)
		if err != nil {
			// Fail closed, and say what is true.
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"code":  EmailStatusUnavailableCode,
				"error": "Could not check whether your email address is confirmed. Please retry.",
			})
		}
		if !ok {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"code":  EmailNotConfirmedCode,
				"error": "Confirm your email address to do this. Open the link we sent you, or ask for a new one.",
			})
		}
		return c.Next()
	}
}
