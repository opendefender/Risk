// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

// Package clientip resolves the address of the client behind a request.
//
// It is its own package, not part of internal/middleware, because
// internal/middleware imports internal/auth and auth records the address in the
// sign-in log: auth importing middleware would be a cycle.
//
// Why c.IP() is not used (GHSA-85r4-9cw2-62cx): behind a trusted proxy Fiber's
// c.IP() returns the whole raw X-Forwarded-For value, or with EnableIPValidation
// its LEFTMOST valid entry. A proxy appends to that header, so the leftmost
// entry is whatever the client wrote. Each new value was a new rate-limit
// counter and a new audit address. The entry a proxy we trust appended is the
// RIGHTMOST one that is not itself a trusted proxy; that is the one returned.
package clientip

import (
	"net"
	"strings"
	"sync"

	"github.com/gofiber/fiber/v2"
)

// Trusted is the set of proxy addresses whose X-Forwarded-For is believed.
// The zero value and a nil *Trusted trust nobody.
type Trusted struct {
	ips  []net.IP
	nets []*net.IPNet
}

// ParseTrusted builds the set from TRUSTED_PROXIES style entries: bare IPs and
// CIDR ranges, the same shapes fiber.Config.TrustedProxies accepts. An entry
// that is neither is ignored, which can only shrink the trusted set.
func ParseTrusted(entries []string) *Trusted {
	t := &Trusted{}
	for _, e := range entries {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		if strings.Contains(e, "/") {
			if _, n, err := net.ParseCIDR(e); err == nil {
				t.nets = append(t.nets, n)
			}
			continue
		}
		if ip := net.ParseIP(e); ip != nil {
			t.ips = append(t.ips, ip)
		}
	}
	return t
}

// Contains reports whether ip is a trusted proxy.
func (t *Trusted) Contains(ip net.IP) bool {
	if t == nil || ip == nil {
		return false
	}
	for _, p := range t.ips {
		if p.Equal(ip) {
			return true
		}
	}
	for _, n := range t.nets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// parseHop reads one X-Forwarded-For entry: an IP, optionally with a port
// ("1.2.3.4:5", "[::1]:5"). It returns nil for anything else.
func parseHop(s string) net.IP {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if ip := net.ParseIP(s); ip != nil {
		return ip
	}
	if host, _, err := net.SplitHostPort(s); err == nil {
		return net.ParseIP(host)
	}
	return nil
}

// Resolve returns the client address for a request whose socket peer is peer
// and whose X-Forwarded-For header is forwarded (the header values joined by
// commas, "" when absent). The result is a normalised IP string.
//
//   - Peer not trusted: the socket address. The header is ignored entirely.
//   - Peer trusted: the header is walked from the RIGHT, skipping trusted
//     proxies; the first untrusted valid address is the client.
//   - Header empty, every hop trusted, or an unparsable entry reached first:
//     the last valid hop reached (the leftmost one walked), else the socket
//     address. The answer is never empty when peer is valid, so requests with no
//     header do not share one counter keyed on "".
//
// An unparsable peer (no usable socket address) yields "".
func Resolve(peer net.IP, forwarded string, trusted *Trusted) string {
	if peer == nil {
		return ""
	}
	if !trusted.Contains(peer) || strings.TrimSpace(forwarded) == "" {
		return peer.String()
	}
	hops := strings.Split(forwarded, ",")
	best := peer
	for i := len(hops) - 1; i >= 0; i-- {
		ip := parseHop(hops[i])
		if ip == nil {
			return best.String()
		}
		if !trusted.Contains(ip) {
			return ip.String()
		}
		best = ip
	}
	return best.String()
}

// trustedByApp caches the parsed set per Fiber app: the trusted list is fixed
// at app construction, and parsing it on every request would be wasted work.
var trustedByApp sync.Map // *fiber.App -> *Trusted

func trustedFor(c *fiber.Ctx) *Trusted {
	app := c.App()
	if v, ok := trustedByApp.Load(app); ok {
		return v.(*Trusted)
	}
	t := ParseTrusted(app.Config().TrustedProxies)
	trustedByApp.Store(app, t)
	return t
}

// FromFiber is the client address of the request: use it wherever c.IP() would
// have been. The trusted proxies are the ones the Fiber app was configured with
// (TRUSTED_PROXIES, see middleware.TrustedProxies), so there is one list.
//
// The returned string is a fresh allocation, never backed by the request buffer.
func FromFiber(c *fiber.Ctx) string {
	forwarded := strings.Join(headerValues(c, fiber.HeaderXForwardedFor), ",")
	return Resolve(c.Context().RemoteIP(), forwarded, trustedFor(c))
}

func headerValues(c *fiber.Ctx, name string) []string {
	raw := c.Request().Header.PeekAll(name)
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		out = append(out, string(v))
	}
	return out
}
