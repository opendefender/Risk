// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package middleware

import (
	"context"
	"errors"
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

func requestIDFor(t *testing.T, headers map[string]string) string {
	t.Helper()
	app := fiber.New()
	var got string
	app.Get("/", func(c *fiber.Ctx) error { got = RequestID(c); return c.SendStatus(fiber.StatusOK) })
	req := httptest.NewRequest(fiber.MethodGet, "/", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if _, err := app.Test(req); err != nil {
		t.Fatal(err)
	}
	return got
}

// GHSA-85r4-9cw2-62cx rows 1 and 2: an over-long or invalid request id made
// PostgreSQL refuse the audit row.
func TestRequestID_IsBoundedAndClean(t *testing.T) {
	for name, h := range map[string]map[string]string{
		"65 chars":                {"X-Request-ID": strings.Repeat("a", 65)},
		"65 chars correlation id": {"X-Correlation-ID": strings.Repeat("b", 65)},
		"invalid utf8":            {"X-Request-ID": "ab\xff\xfecd"},
		"NUL":                     {"X-Request-ID": "ab\x00cd"},
		"multibyte over bound":    {"X-Request-ID": strings.Repeat("é", 100)},
	} {
		t.Run(name, func(t *testing.T) {
			got := requestIDFor(t, h)
			if got == "" || len(got) > domain.AuditRequestIDMaxLen || !utf8.ValidString(got) || strings.ContainsRune(got, 0) {
				t.Fatalf("request id %q is not storable", got)
			}
		})
	}
	if got := requestIDFor(t, map[string]string{"X-Request-ID": "req-1"}); got != "req-1" {
		t.Fatalf("a clean id must be kept, got %q", got)
	}
	if got := requestIDFor(t, nil); len(got) != 36 {
		t.Fatalf("an absent id must be minted, got %q", got)
	}
}

func TestRequestIDHeader_DoesNotMint(t *testing.T) {
	app := fiber.New()
	var got string
	app.Get("/", func(c *fiber.Ctx) error { got = RequestIDHeader(c); return c.SendStatus(fiber.StatusOK) })
	if _, err := app.Test(httptest.NewRequest(fiber.MethodGet, "/", nil)); err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

type failingAppender struct{ calls int }

func (f *failingAppender) Append(context.Context, *domain.AuditEvent) error {
	f.calls++
	return errors.New("pq: value too long for type character varying(64)")
}

// ADR 0001 D6c / D-004: the write stays best-effort, so the action succeeds, but
// the lost entry is counted.
func TestAuditMutations_FailedAppendIsCountedAndDoesNotFailTheRequest(t *testing.T) {
	counter := monitoring.AuditWriteFailures.WithLabelValues(monitoring.AuditTrailEvents, monitoring.AuditSourceHTTP)
	before := testutil.ToFloat64(counter)

	sink := &failingAppender{}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		SetContext(c, &RequestContext{UserID: uuid.New(), OrganizationID: uuid.New()})
		return c.Next()
	})
	app.Use(AuditMutations(sink))
	app.Patch("/api/v1/risks/:id", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

	resp, err := app.Test(httptest.NewRequest(fiber.MethodPatch, "/api/v1/risks/"+uuid.NewString(), nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("a failed trail write must not fail the action, got %d", resp.StatusCode)
	}
	if sink.calls != 1 {
		t.Fatalf("appender calls = %d, want 1", sink.calls)
	}
	if got := testutil.ToFloat64(counter) - before; got != 1 {
		t.Fatalf("audit_write_failures_total moved by %v, want 1", got)
	}
}
