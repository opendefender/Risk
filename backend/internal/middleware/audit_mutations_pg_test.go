// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package middleware

import (
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// GHSA-85r4-9cw2-62cx part 1, one row of the advisory's table per case: the
// real middleware and the real repository on PostgreSQL, hostile request
// headers, and the audit_events row must exist with storable values. The
// request header values are set on the fasthttp request directly, as the server
// would hand them over (net/http refuses to send a NUL).
func TestAuditMutations_Postgres_HostileHeadersStillJournal(t *testing.T) {
	cases := map[string]map[string]string{
		"X-Request-ID of 65 characters":          {"X-Request-ID": strings.Repeat("a", 65)},
		"X-Correlation-ID of 65 characters":      {"X-Correlation-ID": strings.Repeat("c", 65)},
		"request id with invalid UTF-8":          {"X-Request-ID": "req-\xff\xfe-1"},
		"User-Agent with invalid UTF-8":          {"User-Agent": "Mozilla\xff/5.0"},
		"User-Agent with a NUL byte":             {"User-Agent": "Mozilla\x00/5.0"},
		"trusted proxy, X-Forwarded-For over 64": {"X-Forwarded-For": strings.Repeat("1.1.1.1, ", 12) + "203.0.113.9"},
		"trusted proxy, one 100-char entry":      {"X-Forwarded-For": strings.Repeat("9", 100)},
	}
	for name, headers := range cases {
		t.Run(name, func(t *testing.T) {
			testdb.InRolledBackPostgresTx(t, "audit_events", func(tx *gorm.DB) {
				tenant := uuid.New()
				repo := repository.NewGormAuditChainRepository(tx)

				app := fiber.New(fiber.Config{TrustedProxies: []string{"0.0.0.0"}, EnableTrustedProxyCheck: true, ProxyHeader: fiber.HeaderXForwardedFor})
				app.Use(func(c *fiber.Ctx) error {
					for k, v := range headers {
						c.Request().Header.Set(k, v)
					}
					SetContext(c, &RequestContext{UserID: uuid.New(), OrganizationID: tenant})
					return c.Next()
				})
				app.Use(AuditMutations(repo))
				app.Patch("/api/v1/risks/:id", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

				resp, err := app.Test(httptest.NewRequest(fiber.MethodPatch, "/api/v1/risks/"+uuid.NewString(), nil))
				if err != nil || resp.StatusCode != fiber.StatusOK {
					t.Fatalf("action must succeed: %v %v", err, resp)
				}

				var rows []domain.AuditEvent
				if err := tx.Where("tenant_id = ?", tenant).Find(&rows).Error; err != nil {
					t.Fatal(err)
				}
				if len(rows) != 1 {
					t.Fatalf("want exactly one audit_events row, got %d", len(rows))
				}
				r := rows[0]
				for field, c := range map[string]struct {
					v   string
					max int
				}{
					"request_id": {r.RequestID, domain.AuditRequestIDMaxLen}, "ip_address": {r.IPAddress, domain.AuditIPMaxLen},
					"user_agent": {r.UserAgent, domain.AuditUserAgentMaxLen},
				} {
					if len(c.v) > c.max || !utf8.ValidString(c.v) || strings.ContainsRune(c.v, 0) {
						t.Errorf("%s stored unclean: %q", field, c.v)
					}
				}
				if r.RequestID == "" {
					t.Error("request_id must still tie the entry to the request")
				}
				if r.IPAddress == "" {
					t.Error("ip_address must never be empty")
				}
			})
		})
	}
}
