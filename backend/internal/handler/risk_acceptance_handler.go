// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/application/governance"
)

// RiskAcceptanceHandler serves the acceptance request of a risk (#1985).
type RiskAcceptanceHandler struct {
	uc *governance.RequestAcceptanceUseCase
}

func NewRiskAcceptanceHandler(uc *governance.RequestAcceptanceUseCase) *RiskAcceptanceHandler {
	return &RiskAcceptanceHandler{uc: uc}
}

type requestAcceptanceBody struct {
	Reason             string     `json:"reason"`
	Months             int        `json:"months"`
	Measures           string     `json:"compensating_measures"`
	ProposedApproverID *uuid.UUID `json:"proposed_approver_id"`
}

// Get GET /risks/:id/acceptance — whether the risk can be accepted now, who
// would sign, and the request already waiting.
func (h *RiskAcceptanceHandler) Get(c *fiber.Ctx) error {
	riskID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid UUID"})
	}
	view, err := h.uc.View(c.UserContext(), tenantID(c), userID(c), riskID)
	if err != nil {
		return writeAppError(c, err)
	}
	return c.JSON(view)
}

// Request POST /risks/:id/acceptance — asks for the risk to be accepted.
func (h *RiskAcceptanceHandler) Request(c *fiber.Ctx) error {
	riskID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid UUID"})
	}
	var body requestAcceptanceBody
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid input format"})
	}
	req, err := h.uc.Execute(govCtx(c), tenantID(c), userID(c), riskID, governance.RequestAcceptanceInput{
		Reason: body.Reason, Months: body.Months, Measures: body.Measures,
		ProposedApproverID: body.ProposedApproverID, Locale: c.Query("locale", "fr"),
	})
	if err != nil {
		return writeAppError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(req)
}
