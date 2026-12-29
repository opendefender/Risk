// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package clientip

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Behind a trusted proxy Fiber's c.IP() is the raw X-Forwarded-For, whose first
// entry the client chooses, and reading the forwarded headers by hand has the
// same flaw. The client address comes from clientip.FromFiber alone
// (GHSA-85r4-9cw2-62cx).
var forbidden = []*regexp.Regexp{
	regexp.MustCompile(`\b\w+\.IP\(\)`),
	regexp.MustCompile(`\.IPs\(\)`),
	regexp.MustCompile(`(?i)x-forwarded-for`),
	regexp.MustCompile(`HeaderXForwardedFor`),
	regexp.MustCompile(`(?i)x-real-ip`),
	regexp.MustCompile(`HeaderXRealIP`),
}

// allowed says whether a line may name a forwarded header: the resolver itself
// reads it, and main.go hands the header name to fiber.Config.ProxyHeader.
func allowed(path, line string) bool {
	path = filepath.ToSlash(path)
	if strings.HasSuffix(path, "internal/clientip/clientip.go") {
		return true
	}
	return strings.HasSuffix(path, "cmd/server/main.go") &&
		strings.Contains(line, "ProxyHeader:") && strings.Contains(line, "fiber.HeaderXForwardedFor")
}

// violations returns the offending lines of one source file.
func violations(path, src string) []string {
	var out []string
	for i, line := range strings.Split(src, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "//") || allowed(path, line) {
			continue
		}
		for _, re := range forbidden {
			if re.MatchString(line) {
				out = append(out, path+":"+strconv.Itoa(i+1)+": "+strings.TrimSpace(line))
				break
			}
		}
	}
	return out
}

func TestNoRawClientAddressReadsInBackend(t *testing.T) {
	root := filepath.Join("..", "..") // backend/
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, v := range violations(path, string(b)) {
			t.Errorf("raw client-address read, use clientip.FromFiber(c): %s", v)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The guard itself: each of these must be caught, and the two allowed lines
// must not be.
func TestGuardCatchesTheForwardedHeaderReads(t *testing.T) {
	for _, src := range []string{
		`ip := c.IP()`,
		`ips := c.IPs()`,
		`v := c.Get("X-Forwarded-For")`,
		`v := c.Get("x-forwarded-for")`,
		`v := c.Get(fiber.HeaderXForwardedFor)`,
		`v := c.Get("X-Real-IP")`,
		`v := c.Get(fiber.HeaderXRealIP)`,
	} {
		if len(violations("internal/handler/x.go", src)) != 1 {
			t.Errorf("guard missed: %s", src)
		}
	}
	if v := violations("cmd/server/main.go", "\t\tProxyHeader:             fiber.HeaderXForwardedFor,"); len(v) != 0 {
		t.Errorf("main.go ProxyHeader line must be allowed: %v", v)
	}
	if v := violations("cmd/server/main.go", `v := c.Get(fiber.HeaderXForwardedFor)`); len(v) != 1 {
		t.Error("main.go may only name the header in ProxyHeader")
	}
	if v := violations("internal/clientip/clientip.go", `c.Request().Header.PeekAll(fiber.HeaderXForwardedFor)`); len(v) != 0 {
		t.Errorf("the resolver may read the header: %v", v)
	}
	if v := violations("a.go", "// c.IP() and X-Forwarded-For in a comment"); len(v) != 0 {
		t.Errorf("comments are not code: %v", v)
	}
}
