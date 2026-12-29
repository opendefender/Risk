// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/clientip"
	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/middleware"
)

const (
	riskOriginIPMax        = 64
	riskOriginRequestIDMax = 64
	riskOriginMethodMax    = 8
	riskOriginPathMax      = 255
)

// riskAuditOrigin is the origin recorded for a lifecycle change.
func riskAuditOrigin(c *fiber.Ctx, actorID uuid.UUID) domain.AuditOrigin {
	o := domain.AuditOrigin{
		IPAddress: riskOriginText(clientip.FromFiber(c), riskOriginIPMax),
		UserAgent: riskOriginText(c.Get("User-Agent"), 0),
		RequestID: riskOriginText(middleware.RequestID(c), riskOriginRequestIDMax),
		Method:    riskOriginText(c.Method(), riskOriginMethodMax),
		Path:      riskOriginText(c.Path(), riskOriginPathMax),
	}
	// A personal access token is recorded as such, with its id (#486).
	if isPAT, _ := c.Locals("is_pat").(bool); isPAT {
		o.ActorType = domain.AuditActorServiceToken
		if id, ok := c.Locals("token_id").(uuid.UUID); ok && id != uuid.Nil {
			o.ActorLabel = id.String()
		}
	} else if actorID != uuid.Nil {
		o.ActorType = domain.AuditActorUser
	}
	return o
}

// riskOriginText trims a value for storage. The result owns its bytes, Fiber
// reuses the request's buffers.
func riskOriginText(s string, max int) string {
	s = strings.ReplaceAll(strings.ToValidUTF8(s, ""), "\x00", "")
	if max > 0 {
		n := 0
		for i := range s {
			if n == max {
				s = s[:i]
				break
			}
			n++
		}
	}
	return strings.Clone(s)
}
