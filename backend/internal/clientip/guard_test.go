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
	"strings"
	"testing"
)

// TestNoRawFiberIPInBackend fails when Fiber's c.IP() reappears in non-test
// backend code. Behind a trusted proxy it returns the raw X-Forwarded-For, whose
// first entry the client chooses: use clientip.FromFiber instead
// (GHSA-85r4-9cw2-62cx).
func TestNoRawFiberIPInBackend(t *testing.T) {
	root := filepath.Join("..", "..") // backend/
	call := regexp.MustCompile(`\b\w+\.IP\(\)`)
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
		for i, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			if call.MatchString(line) {
				t.Errorf("%s:%d: raw .IP() call, use clientip.FromFiber(c): %s", path, i+1, strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
