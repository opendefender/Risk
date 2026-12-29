// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package clientip

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestResolve(t *testing.T) {
	trusted := ParseTrusted([]string{"10.0.0.0/8", "192.168.1.10", "fd00::/8", " ", "garbage", "300.0.0.0/8"})
	cases := []struct {
		name, peer, xff, want string
	}{
		{"untrusted peer ignores header", "203.0.113.5", "1.1.1.1", "203.0.113.5"},
		{"untrusted peer, multi-hop header ignored", "203.0.113.5", "1.1.1.1, 10.0.0.1", "203.0.113.5"},
		{"trusted peer, single hop", "10.0.0.1", "203.0.113.9", "203.0.113.9"},
		{"spoofed leftmost is skipped", "10.0.0.1", "6.6.6.6, 203.0.113.9", "203.0.113.9"},
		{"multi-hop with an inner trusted proxy", "10.0.0.1", "6.6.6.6, 203.0.113.9, 10.0.0.7", "203.0.113.9"},
		{"bare-IP trusted entry", "192.168.1.10", "203.0.113.9", "203.0.113.9"},
		{"ipv6 client", "10.0.0.1", "2001:db8::1", "2001:db8::1"},
		{"ipv6 normalised", "10.0.0.1", "2001:0DB8:0:0:0:0:0:1", "2001:db8::1"},
		{"ipv6 trusted peer", "fd00::1", "198.51.100.4", "198.51.100.4"},
		{"ipv4-mapped normalised", "10.0.0.1", "::ffff:203.0.113.9", "203.0.113.9"},
		{"port stripped", "10.0.0.1", "203.0.113.9:4711", "203.0.113.9"},
		{"empty header falls back to socket", "10.0.0.1", "", "10.0.0.1"},
		{"blank header falls back to socket", "10.0.0.1", "  ", "10.0.0.1"},
		{"all-trusted chain gives the leftmost hop", "10.0.0.1", "10.0.0.5, 10.0.0.6", "10.0.0.5"},
		{"garbage rightmost falls back to socket", "10.0.0.1", "203.0.113.9, not-an-ip", "10.0.0.1"},
		{"garbage left of a trusted hop falls back to that hop", "10.0.0.1", "garbage, 10.0.0.9", "10.0.0.9"},
		{"garbage left of the client is never reached", "10.0.0.1", "garbage, 203.0.113.9", "203.0.113.9"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Resolve(net.ParseIP(tc.peer), tc.xff, trusted)
			if got != tc.want {
				t.Fatalf("Resolve(%s, %q) = %q, want %q", tc.peer, tc.xff, got, tc.want)
			}
		})
	}
}

func TestResolve_NoTrustedSet(t *testing.T) {
	if got := Resolve(net.ParseIP("203.0.113.5"), "1.1.1.1", nil); got != "203.0.113.5" {
		t.Fatalf("nil set must trust nobody, got %q", got)
	}
	if got := Resolve(nil, "1.1.1.1", ParseTrusted([]string{"0.0.0.0/0"})); got != "" {
		t.Fatalf("no peer must yield empty, got %q", got)
	}
}

func resolveThroughFiber(t *testing.T, trusted []string, xff ...string) string {
	t.Helper()
	app := fiber.New(fiber.Config{TrustedProxies: trusted})
	var got string
	app.Get("/", func(c *fiber.Ctx) error { got = FromFiber(c); return c.SendString("ok") })
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	for _, v := range xff {
		req.Header.Add(fiber.HeaderXForwardedFor, v)
	}
	if _, err := app.Test(req); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestFromFiber(t *testing.T) {
	// app.Test dials from 0.0.0.0.
	if got := resolveThroughFiber(t, []string{"0.0.0.0"}, "6.6.6.6, 203.0.113.9"); got != "203.0.113.9" {
		t.Fatalf("trusted peer: got %q", got)
	}
	if got := resolveThroughFiber(t, []string{"0.0.0.0"}, "6.6.6.6", "203.0.113.9"); got != "203.0.113.9" {
		t.Fatalf("repeated header lines are one list: got %q", got)
	}
	if got := resolveThroughFiber(t, []string{"0.0.0.0"}); got != "0.0.0.0" {
		t.Fatalf("trusted peer without header: got %q", got)
	}
	if got := resolveThroughFiber(t, nil, "6.6.6.6"); got != "0.0.0.0" {
		t.Fatalf("no trusted proxies: got %q", got)
	}
}
