// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	appinc "github.com/opendefender/openrisk/internal/application/incident"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/service"
)

// IncidentHandler handles incident endpoints
type IncidentHandler struct {
	incidentService *service.IncidentService
	// postMortems backs the structured review. Optional.
	postMortems *appinc.PostMortemService
}

// NewIncidentHandler creates a new incident handler
func NewIncidentHandler(incidentService *service.IncidentService) *IncidentHandler {
	return &IncidentHandler{
		incidentService: incidentService,
	}
}

// CreateIncident creates a new incident
// POST /incidents
func (h *IncidentHandler) CreateIncident(c *fiber.Ctx) error {
	var req domain.IncidentCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	tenantID := safeGetString(c, "tenant_id")
	// A declaration made through the API is always attributed to the caller: a
	// client must not be able to file an incident under someone else's name.
	// Fail closed (#1878): the reporter is now resolved to a name, so a body
	// value kept here would let a caller read any user's name back.
	uid := userID(c)
	if uid == uuid.Nil {
		return writeAppError(c, domain.NewUnauthorizedError("no user"))
	}
	req.ReportedBy = uid.String()
	// Only automatic producers set an origin, and they do not come through this
	// route. Anything arriving here is a human declaration.
	req.Origin = domain.OriginManual
	req.OriginRuleID = nil
	req.OriginExecutionID = nil
	req.OriginRuleName = ""

	incident, err := h.incidentService.CreateIncident(c.UserContext(), tenantID, req)
	if err != nil {
		return writeAppError(c, err)
	}

	return c.Status(http.StatusCreated).JSON(incident)
}

// GetIncident retrieves an incident by ID
// GET /incidents/:incidentId
func (h *IncidentHandler) GetIncident(c *fiber.Ctx) error {
	incidentID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid incident ID",
		})
	}

	tenantID := safeGetString(c, "tenant_id")

	// The sheet reads this: it carries the names of the linked records (#1933).
	incident, err := h.incidentService.GetIncidentDetail(tenantID, uint(incidentID))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Incident not found"})
		}
		return writeAppError(c, err)
	}

	return c.JSON(incident)
}

// ListIncidents lists incidents with filtering
// GET /incidents?status=open&severity=critical&limit=20&offset=0
func (h *IncidentHandler) ListIncidents(c *fiber.Ctx) error {
	tenantID := safeGetString(c, "tenant_id")

	query := domain.IncidentQuery{
		Status:   c.Query("status"),
		Severity: c.Query("severity"),
		Type:     c.Query("type"),
		Limit:    c.QueryInt("limit", 20),
		Offset:   c.QueryInt("offset", 0),
	}

	if riskIDStr := c.Query("risk_id"); riskIDStr != "" {
		if riskID, err := strconv.ParseUint(riskIDStr, 10, 32); err == nil {
			rid := uint(riskID)
			query.RiskID = &rid
		} else if id, err := uuid.Parse(riskIDStr); err == nil {
			// #1933: risks are UUID-keyed; the incidents that name this one.
			query.LinkedRiskID = id.String()
		} else {
			return writeAppError(c, domain.NewValidationError("risk_id must be a risk id"))
		}
	}
	for param, dst := range map[string]*string{"asset_id": &query.LinkedAssetID, "control_id": &query.LinkedControlID} {
		if raw := c.Query(param); raw != "" {
			id, err := uuid.Parse(raw)
			if err != nil {
				return writeAppError(c, domain.NewValidationError(param+" must be a UUID"))
			}
			*dst = id.String()
		}
	}

	incidents, total, err := h.incidentService.ListIncidents(tenantID, query)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to list incidents: %v", err),
		})
	}

	return c.JSON(fiber.Map{
		"incidents": incidents,
		"total":     total,
		"limit":     query.Limit,
		"offset":    query.Offset,
	})
}

// UpdateIncident updates an incident
// PUT /incidents/:incidentId
func (h *IncidentHandler) UpdateIncident(c *fiber.Ctx) error {
	incidentID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid incident ID",
		})
	}

	var req domain.IncidentUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	tenantID := safeGetString(c, "tenant_id")
	userID := safeGetString(c, "user_id")

	incident, err := h.incidentService.UpdateIncident(c.UserContext(), tenantID, uint(incidentID), req, userID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Incident not found"})
		}
		// Typed errors map centrally: an unknown severity is a 400 naming the
		// field, not a 500 that echoes the error (#1519).
		return writeAppError(c, err)
	}

	return c.JSON(incident)
}

// UpdateIncidentLinks replaces the risks, assets and controls of an incident
// PUT /incidents/:id/links (#1933)
func (h *IncidentHandler) UpdateIncidentLinks(c *fiber.Ctx) error {
	incidentID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid incident ID"})
	}
	var req domain.IncidentLinksUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	actor := ""
	if uid := userID(c); uid != uuid.Nil {
		actor = uid.String()
	}
	incident, err := h.incidentService.UpdateIncidentLinks(safeGetString(c, "tenant_id"), uint(incidentID), req, actor)
	if err != nil {
		return writeAppError(c, err)
	}
	return c.JSON(incident)
}

// RequestIncidentDowngrade asks for a lower severity
// POST /incidents/:id/severity-downgrade (#1964)
func (h *IncidentHandler) RequestIncidentDowngrade(c *fiber.Ctx) error {
	tenantID, incidentID, actor, err := incidentActor(c)
	if err != nil {
		return writeAppError(c, err)
	}
	var req domain.IncidentDowngradeRequest
	if err := c.BodyParser(&req); err != nil {
		return writeAppError(c, domain.NewValidationError("invalid request body"))
	}
	incident, err := h.incidentService.RequestDowngrade(tenantID, incidentID, req, actor)
	if err != nil {
		return writeAppError(c, err)
	}
	return c.JSON(incident)
}

// DecideIncidentDowngrade approves, refuses or withdraws the pending downgrade
// POST /incidents/:id/severity-downgrade/decision (#1964)
func (h *IncidentHandler) DecideIncidentDowngrade(c *fiber.Ctx) error {
	tenantID, incidentID, actor, err := incidentActor(c)
	if err != nil {
		return writeAppError(c, err)
	}
	var req domain.IncidentDowngradeDecision
	if err := c.BodyParser(&req); err != nil {
		return writeAppError(c, domain.NewValidationError("invalid request body"))
	}
	incident, err := h.incidentService.DecideDowngrade(tenantID, incidentID, req, actor)
	if err != nil {
		return writeAppError(c, err)
	}
	return c.JSON(incident)
}

// incidentActor reads the tenant, the incident and the caller of a request. The
// caller always comes from the session: the four-eyes rule compares it.
func incidentActor(c *fiber.Ctx) (string, uint, uuid.UUID, error) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return "", 0, uuid.Nil, domain.NewValidationError("invalid incident id")
	}
	return safeGetString(c, "tenant_id"), uint(id), userID(c), nil
}

// DeleteIncident deletes an incident
// DELETE /incidents/:incidentId
func (h *IncidentHandler) DeleteIncident(c *fiber.Ctx) error {
	incidentID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid incident ID",
		})
	}

	tenantID := safeGetString(c, "tenant_id")

	if err := h.incidentService.DeleteIncident(c.UserContext(), tenantID, uint(incidentID)); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Incident not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to delete incident: %v", err),
		})
	}

	return c.Status(http.StatusNoContent).Send(nil)
}

// GetIncidentTimeline retrieves incident timeline
// GET /incidents/:incidentId/timeline
func (h *IncidentHandler) GetIncidentTimeline(c *fiber.Ctx) error {
	incidentID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid incident ID",
		})
	}

	tenantID := safeGetString(c, "tenant_id")

	timeline, err := h.incidentService.GetTimeline(tenantID, uint(incidentID))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Incident not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to get timeline: %v", err),
		})
	}

	return c.JSON(timeline)
}

// CreateIncidentAction creates a mitigation action
// POST /incidents/:incidentId/actions
func (h *IncidentHandler) CreateIncidentAction(c *fiber.Ctx) error {
	incidentID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid incident ID",
		})
	}

	var req struct {
		Title       string    `json:"title" binding:"required"`
		Description string    `json:"description"`
		AssignedTo  string    `json:"assigned_to" binding:"required"`
		DueDate     time.Time `json:"due_date" binding:"required"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	tenantID := safeGetString(c, "tenant_id")

	action, err := h.incidentService.CreateIncidentAction(
		tenantID, uint(incidentID), req.Title, req.Description, req.DueDate, req.AssignedTo)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Incident not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to create action: %v", err),
		})
	}

	return c.Status(http.StatusCreated).JSON(action)
}

// GetIncidentActions retrieves incident actions
// GET /incidents/:incidentId/actions
func (h *IncidentHandler) GetIncidentActions(c *fiber.Ctx) error {
	incidentID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid incident ID",
		})
	}

	tenantID := safeGetString(c, "tenant_id")

	actions, err := h.incidentService.GetIncidentActions(tenantID, uint(incidentID))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Incident not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to get actions: %v", err),
		})
	}

	return c.JSON(actions)
}

// UpdateIncidentAction updates action status
// PUT /incidents/:incidentId/actions/:actionId
func (h *IncidentHandler) UpdateIncidentAction(c *fiber.Ctx) error {
	actionID, err := strconv.ParseUint(c.Params("actionId"), 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid action ID",
		})
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	tenantID := safeGetString(c, "tenant_id")

	if err := h.incidentService.UpdateIncidentAction(tenantID, uint(actionID), req.Status); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Action not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to update action: %v", err),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Action updated successfully",
	})
}

// GetIncidentStats returns incident statistics
// GET /incidents/stats
func (h *IncidentHandler) GetIncidentStats(c *fiber.Ctx) error {
	tenantID := safeGetString(c, "tenant_id")

	stats := h.incidentService.GetIncidentStats(tenantID)

	return c.JSON(stats)
}

// GetIncidents retrieves all incidents with pagination
func (h *IncidentHandler) GetIncidents(c *fiber.Ctx) error {
	tenantID := safeGetString(c, "tenant_id")

	query := domain.IncidentQuery{
		Status:   c.Query("status"),
		Severity: c.Query("severity"),
		Type:     c.Query("type"),
		Limit:    c.QueryInt("limit", 20),
		Offset:   c.QueryInt("offset", 0),
	}

	incidents, total, err := h.incidentService.ListIncidents(tenantID, query)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to list incidents: %v", err),
		})
	}

	return c.JSON(fiber.Map{
		"incidents": incidents,
		"total":     total,
	})
}
