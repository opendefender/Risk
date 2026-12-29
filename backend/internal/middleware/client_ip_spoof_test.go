// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package middleware

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
)

// GHSA-85r4-9cw2-62cx part 2: behind a trusted proxy that APPENDS to
// X-Forwarded-For, the first entry is whatever the client wrote. A limiter
// keyed on it hands out a fresh counter per request.
//
// The proxy here is 0.0.0.0, the peer address app.Test dials from.
func spoofedLimitApp(validateIP bool, limiter fiber.Handler) *fiber.App {
	app := fiber.New(fiber.Config{
		EnableTrustedProxyCheck: true,
		TrustedProxies:          []string{"0.0.0.0"},
		ProxyHeader:             fiber.HeaderXForwardedFor,
		EnableIPValidation:      validateIP,
	})
	app.Use(limiter)
	app.Get("/x", func(c *fiber.Ctx) error { return c.SendString("ok") })
	return app
}

// eightSpoofedRequests sends 8 requests from ONE real client (198.51.100.7),
// each with a different spoofed leftmost entry, as the proxy would forward them.
func eightSpoofedRequests(t *testing.T, app *fiber.App) (ok, limited int) {
	t.Helper()
	for i := 0; i < 8; i++ {
		req, _ := http.NewRequest(http.MethodGet, "http://example.com/x", nil)
		req.Header.Set("X-Forwarded-For", fmt.Sprintf("10.66.%d.%d, 198.51.100.7", i, i+1))
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("request %d: %v", i+1, err)
		}
		resp.Body.Close()
		switch resp.StatusCode {
		case fiber.StatusOK:
			ok++
		case fiber.StatusTooManyRequests:
			limited++
		default:
			t.Fatalf("request %d: unexpected status %d", i+1, resp.StatusCode)
		}
	}
	return ok, limited
}

func TestRateLimit_SpoofedLeftmostForwardedEntryCannotResetCounter(t *testing.T) {
	for _, validate := range []bool{false, true} {
		t.Run(fmt.Sprintf("EnableIPValidation=%v", validate), func(t *testing.T) {
			app := spoofedLimitApp(validate, RateLimit(RateLimitConfig{
				MaxRequests: 3, WindowSize: time.Minute, Store: NewRateLimitStore(),
			}))
			if ok, limited := eightSpoofedRequests(t, app); ok != 3 || limited != 5 {
				t.Fatalf("limit 3 over 8 requests: %d passed, %d limited; want 3 and 5", ok, limited)
			}
		})
	}
}

func TestIPRateLimit_SpoofedLeftmostForwardedEntryCannotResetCounter(t *testing.T) {
	for _, validate := range []bool{false, true} {
		t.Run(fmt.Sprintf("EnableIPValidation=%v", validate), func(t *testing.T) {
			app := spoofedLimitApp(validate, IPRateLimit(NewRateLimitStore(), QuotaConfig{IPRequestsPerMinute: 3}))
			if ok, limited := eightSpoofedRequests(t, app); ok != 3 || limited != 5 {
				t.Fatalf("limit 3 over 8 requests: %d passed, %d limited; want 3 and 5", ok, limited)
			}
		})
	}
}

// A trusted peer that sends no header used to be keyed on "" (c.IP()), one
// shared bucket for all such requests; it now falls back to the peer address.
func TestRateLimit_TrustedPeerWithoutForwardedHeaderKeysOnPeer(t *testing.T) {
	store := NewRateLimitStore()
	app := spoofedLimitApp(false, RateLimit(RateLimitConfig{MaxRequests: 1, WindowSize: time.Minute, Store: store}))
	req, _ := http.NewRequest(http.MethodGet, "http://example.com/x", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if store.IsAllowed("0.0.0.0", 1, time.Minute) {
		t.Fatal("the request was not counted against the peer address")
	}
}
