// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/application/risk"
)

// Closing an untreated risk (#1965): a reason, then the agreement of a second
// person. Who may ask and approve is decided in the use case.

// RequestClosureInput is the body of POST /risks/:id/closure.
type RequestClosureInput struct {
	Reason           string     `json:"reason"`
	SecondApproverID *uuid.UUID `json:"second_approver_id"`
}

// DecideClosureInput is the body of POST /risks/:id/closure/decide.
type DecideClosureInput struct {
	RequestID uuid.UUID            `json:"request_id"`
	Decision  risk.ClosureDecision `json:"decision"`
	Comment   string               `json:"comment"`
}

// GetClosure GET /risks/:id/closure
func (h *RiskHandler) GetClosure(c *fiber.Ctx) error {
	riskID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid UUID"})
	}
	view, err := h.transitionStateUC.Closure(c.UserContext(), tenantID(c), riskID, userID(c), c.Query("locale", "fr"))
	if err != nil {
		return writeAppError(c, err)
	}
	return c.JSON(view)
}

// RequestClosure POST /risks/:id/closure
func (h *RiskHandler) RequestClosure(c *fiber.Ctx) error {
	riskID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid UUID"})
	}
	in := new(RequestClosureInput)
	if err := c.BodyParser(in); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}
	res, err := h.transitionStateUC.RequestClosure(c.UserContext(), tenantID(c), riskID, risk.RequestClosureInput{
		Reason: in.Reason, SecondApproverID: in.SecondApproverID,
		Actor: userID(c), Locale: c.Query("locale", "fr"), Origin: riskAuditOrigin(c, userID(c)),
	})
	if err != nil {
		return writeAppError(c, err)
	}
	return h.closureDone(c, fiber.StatusCreated, riskID, res)
}

// DecideClosure POST /risks/:id/closure/decide
func (h *RiskHandler) DecideClosure(c *fiber.Ctx) error {
	riskID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid UUID"})
	}
	in := new(DecideClosureInput)
	if err := c.BodyParser(in); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}
	res, err := h.transitionStateUC.DecideClosure(c.UserContext(), tenantID(c), riskID, risk.DecideClosureInput{
		RequestID: in.RequestID, Decision: in.Decision, Comment: in.Comment,
		Actor: userID(c), Locale: c.Query("locale", "fr"), Origin: riskAuditOrigin(c, userID(c)),
	})
	if err != nil {
		return writeAppError(c, err)
	}
	return h.closureDone(c, fiber.StatusOK, riskID, res)
}

// closureDone answers with the closure as the caller now sees it.
func (h *RiskHandler) closureDone(c *fiber.Ctx, status int, riskID uuid.UUID, res *risk.ClosureResult) error {
	markJournaledWith(c, res.AuditEvent)
	view, err := h.transitionStateUC.Closure(c.UserContext(), tenantID(c), riskID, userID(c), c.Query("locale", "fr"))
	if err != nil {
		return writeAppError(c, err)
	}
	return c.Status(status).JSON(view)
}
