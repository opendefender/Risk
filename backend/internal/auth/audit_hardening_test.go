// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/opendefender/openrisk/internal/domain"
	"github.com/opendefender/openrisk/pkg/monitoring"
)

func loggedRow(t *testing.T, headers map[string]string) *domain.AuthAuditLog {
	t.Helper()
	repo := &recordingAuditRepo{}
	svc := NewAuditService(repo)
	app := fiber.New(fiber.Config{TrustedProxies: []string{"0.0.0.0"}, EnableTrustedProxyCheck: true, ProxyHeader: fiber.HeaderXForwardedFor})
	app.Post("/login", func(c *fiber.Ctx) error {
		return svc.LogFiber(c, nil, nil, AuditActionLogin, false, nil)
	})
	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if _, err := app.Test(req); err != nil {
		t.Fatal(err)
	}
	if len(repo.logs) != 1 {
		t.Fatalf("want one row, got %d", len(repo.logs))
	}
	return repo.logs[0]
}

func storable(s string, max int) bool {
	return utf8.ValidString(s) && !strings.ContainsRune(s, 0) && len(s) <= max
}

// GHSA-85r4-9cw2-62cx: each of these values used to make PostgreSQL refuse the
// sign-in row.
func TestLogFiber_ClientHeadersAreCleanedAndBounded(t *testing.T) {
	fp := strings.Repeat("f", 300)
	row := loggedRow(t, map[string]string{
		"User-Agent":           "Mozilla\xff/5.0\x00 (X11)",
		"X-Device-Fingerprint": fp,
		"X-Forwarded-For":      "1.1.1.1, " + strings.Repeat("9", 80),
		"X-Geo-Country":        "USA",
	})
	if !storable(row.UserAgent, domain.AuthAuditUserAgentMaxLen) || row.UserAgent != "Mozilla/5.0 (X11)" {
		t.Errorf("user agent: %q", row.UserAgent)
	}
	if row.DeviceFingerprint == nil || !storable(*row.DeviceFingerprint, domain.AuthAuditFingerprintMaxLen) {
		t.Errorf("fingerprint not bounded: %v", row.DeviceFingerprint)
	}
	if !storable(row.IP, domain.AuthAuditIPMaxLen) {
		t.Errorf("ip not storable: %q", row.IP)
	}
	if row.GeoCountry != nil {
		t.Errorf("a 3-letter country must be dropped, not truncated: %q", *row.GeoCountry)
	}
}

func TestLogFiber_GeoCountryKeptWhenTwoLetters(t *testing.T) {
	row := loggedRow(t, map[string]string{"CF-IPCountry": "fr"})
	if row.GeoCountry == nil || *row.GeoCountry != "FR" {
		t.Fatalf("got %v, want FR", row.GeoCountry)
	}
}

type failingAuditRepo struct{ recordingAuditRepo }

func (f *failingAuditRepo) Create(context.Context, *domain.AuthAuditLog) error {
	return errors.New("pq: invalid byte sequence for encoding \"UTF8\"")
}

// The sign-in log stays best-effort (callers discard the error), but a lost row
// is counted.
func TestLogFiber_FailedWriteIsCountedAndTheRequestStillSucceeds(t *testing.T) {
	counter := monitoring.AuditWriteFailures.WithLabelValues(monitoring.AuditTrailAuthLogs, monitoring.AuditSourceAuthLogin)
	before := testutil.ToFloat64(counter)

	svc := NewAuditService(&failingAuditRepo{})
	app := fiber.New()
	app.Post("/login", func(c *fiber.Ctx) error {
		_ = svc.LogFiber(c, nil, &uuid.UUID{}, AuditActionLogin, false, nil) // best-effort, as the handlers do
		return c.SendStatus(fiber.StatusOK)
	})
	resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/login", nil))
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("login must stay 200: %v %v", err, resp)
	}
	if got := testutil.ToFloat64(counter) - before; got != 1 {
		t.Fatalf("audit_write_failures_total moved by %v, want 1", got)
	}
}

// GHSA-85r4-9cw2-62cx part 2 on the sign-in log: the address is the one the
// trusted proxy appended, not the leftmost entry the client wrote.
func TestLogFiber_SpoofedLeftmostForwardedEntryIsNotAudited(t *testing.T) {
	row := loggedRow(t, map[string]string{"X-Forwarded-For": "6.6.6.6, 203.0.113.9"})
	if row.IP != "203.0.113.9" {
		t.Fatalf("got %q, want 203.0.113.9", row.IP)
	}
}
