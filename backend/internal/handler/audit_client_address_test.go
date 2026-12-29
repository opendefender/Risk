// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/opendefender/openrisk/internal/infrastructure/audittrail"
)

// Both audit origins must record the address our proxy saw, never the first
// X-Forwarded-For entry, which the client writes itself (#1928).
func TestAuditOrigins_RecordTheProxyReportedAddress(t *testing.T) {
	const forged, real = "6.6.6.6", "203.0.113.7"

	for name, tc := range map[string]struct {
		trusted []string
		want    string
	}{
		"behind a trusted proxy": {[]string{"0.0.0.0"}, real},
		"no trusted proxy":       {nil, "0.0.0.0"},
	} {
		t.Run(name, func(t *testing.T) {
			app := fiber.New(fiber.Config{
				Immutable:               true,
				EnableTrustedProxyCheck: true,
				TrustedProxies:          tc.trusted,
				ProxyHeader:             fiber.HeaderXForwardedFor,
			})
			var risk, sso string
			app.Get("/", func(c *fiber.Ctx) error {
				risk = riskAuditOrigin(c, uuid.New()).IPAddress
				actor, _ := audittrail.ActorFromContext(withSSOAuditActor(c))
				sso = actor.IPAddress
				return nil
			})

			req := httptest.NewRequest("GET", "/", nil)
			req.Header.Set(fiber.HeaderXForwardedFor, forged+", "+real)
			if _, err := app.Test(req); err != nil {
				t.Fatal(err)
			}

			if risk != tc.want {
				t.Errorf("risk lifecycle origin = %q, want %q", risk, tc.want)
			}
			if sso != tc.want {
				t.Errorf("SSO origin = %q, want %q", sso, tc.want)
			}
		})
	}
}
