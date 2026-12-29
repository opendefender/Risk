// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/internal/infrastructure/repository"
	"github.com/opendefender/openrisk/internal/testsupport/testdb"
)

// GHSA-85r4-9cw2-62cx part 1, auth_audit_logs column of the advisory's table:
// the real sign-in audit service and repository on PostgreSQL. A failed login
// carrying each hostile header must still leave its row.
func TestLogFiber_Postgres_HostileHeadersStillWriteTheSignInRow(t *testing.T) {
	cases := map[string]map[string]string{
		"request id of 65 characters":   {"X-Request-ID": strings.Repeat("a", 65)},
		"request id with invalid UTF-8": {"X-Request-ID": "req-\xff-1"},
		"User-Agent with invalid UTF-8": {"User-Agent": "Mozilla\xff/5.0"},
		"User-Agent with a NUL byte":    {"User-Agent": "Mozilla\x00/5.0"},
		"X-Device-Fingerprint of 300":   {"X-Device-Fingerprint": strings.Repeat("f", 300)},
		"X-Forwarded-For entry over 45": {"X-Forwarded-For": strings.Repeat("9", 100)},
		"X-Forwarded-For list over 64":  {"X-Forwarded-For": strings.Repeat("1.1.1.1, ", 12) + "203.0.113.9"},
		"three-letter country":          {"X-Geo-Country": "USA"},
		"all of them at once":           {"User-Agent": "a\x00\xff", "X-Device-Fingerprint": strings.Repeat("f", 300), "X-Forwarded-For": strings.Repeat("9", 100), "X-Geo-Country": "USA"},
	}
	for name, headers := range cases {
		t.Run(name, func(t *testing.T) {
			testdb.InRolledBackPostgresTx(t, "auth_audit_logs", func(tx *gorm.DB) {
				svc := NewAuditService(repository.NewGormAuthAuditLogRepository(tx))
				app := fiber.New(fiber.Config{TrustedProxies: []string{"0.0.0.0"}, EnableTrustedProxyCheck: true, ProxyHeader: fiber.HeaderXForwardedFor})
				var logErr error
				app.Post("/login", func(c *fiber.Ctx) error {
					for k, v := range headers {
						c.Request().Header.Set(k, v)
					}
					logErr = svc.LogFiber(c, nil, nil, AuditActionLogin, false, nil)
					return c.SendStatus(fiber.StatusUnauthorized)
				})
				// A marker action lets the assertion find this request's row.
				before := countRows(t, tx)
				if _, err := app.Test(httptest.NewRequest(http.MethodPost, "/login", nil)); err != nil {
					t.Fatal(err)
				}
				if logErr != nil {
					t.Fatalf("sign-in row refused: %v", logErr)
				}
				if got := countRows(t, tx); got != before+1 {
					t.Fatalf("want one new auth_audit_logs row, rows %d -> %d", before, got)
				}
				var row domain.AuthAuditLog
				if err := tx.Order("created_at DESC").Limit(1).Take(&row).Error; err != nil {
					t.Fatal(err)
				}
				if !storable(row.IP, domain.AuthAuditIPMaxLen) || row.IP == "" || !storable(row.UserAgent, domain.AuthAuditUserAgentMaxLen) {
					t.Errorf("stored unclean: ip=%q ua=%q", row.IP, row.UserAgent)
				}
				if row.DeviceFingerprint != nil && !storable(*row.DeviceFingerprint, domain.AuthAuditFingerprintMaxLen) {
					t.Errorf("fingerprint not bounded: %d", len(*row.DeviceFingerprint))
				}
			})
		})
	}
}

func countRows(t *testing.T, tx *gorm.DB) int64 {
	t.Helper()
	var n int64
	// tenant: the sign-in log has no tenant to filter on for a failed login.
	if err := tx.Model(&domain.AuthAuditLog{}).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

// The resolver normalises the address now, so a header can no longer put 100
// characters in the ip column; LogEvent still bounds any caller's value.
func TestLogEvent_Postgres_OverlongValuesStillWriteTheRow(t *testing.T) {
	testdb.InRolledBackPostgresTx(t, "auth_audit_logs", func(tx *gorm.DB) {
		svc := NewAuditService(repository.NewGormAuthAuditLogRepository(tx))
		fp, geo := strings.Repeat("f", 300), "USA"
		if err := svc.LogEvent(context.Background(), nil, nil, AuditActionLogin, false, nil,
			strings.Repeat("9", 100), "ua\x00\xff"+strings.Repeat("u", 900), &geo, &fp); err != nil {
			t.Fatalf("row refused: %v", err)
		}
	})
}
