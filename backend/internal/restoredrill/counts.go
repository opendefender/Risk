// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

// Package restoredrill checks a database and an uploads directory restored
// from a backup by scripts/restore-drill.sh (#1630). It never connects to the
// live stack: the drill points it at a scratch database of its own.
package restoredrill

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// NoTenant is the tenant key of rows whose tenant_id is NULL.
const NoTenant = "-"

// Counts holds row counts per table, then per tenant id (or NoTenant).
type Counts map[string]map[string]int64

// Add adds n rows of tenant to table.
func (c Counts) Add(table, tenant string, n int64) {
	if c[table] == nil {
		c[table] = map[string]int64{}
	}
	c[table][tenant] += n
}

// Tables returns the table names, sorted.
func (c Counts) Tables() []string {
	out := make([]string, 0, len(c))
	for t := range c {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// Tenants returns every tenant id that owns at least one row, sorted,
// without NoTenant.
func (c Counts) Tenants() []string {
	seen := map[string]bool{}
	for _, byTenant := range c {
		for tenant, n := range byTenant {
			if tenant != NoTenant && n > 0 {
				seen[tenant] = true
			}
		}
	}
	out := make([]string, 0, len(seen))
	for t := range seen {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// ReadCounts parses the row-counts.tsv that scripts/lib/dump-counts.awk writes
// from a pg_dump: one "table<TAB>tenant<TAB>rows" line per pair. Blank lines
// and lines starting with # are skipped.
func ReadCounts(r io.Reader) (Counts, error) {
	out := Counts{}
	sc := bufio.NewScanner(r)
	line := 0
	for sc.Scan() {
		line++
		text := strings.TrimRight(sc.Text(), "\r")
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		f := strings.Split(text, "\t")
		if len(f) != 3 || f[0] == "" || f[1] == "" {
			return nil, fmt.Errorf("row counts, line %d: want table, tenant and rows separated by tabs", line)
		}
		n, err := strconv.ParseInt(f[2], 10, 64)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("row counts, line %d: %q is not a row count", line, f[2])
		}
		out.Add(f[0], f[1], n)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("row counts: %w", err)
	}
	return out, nil
}
