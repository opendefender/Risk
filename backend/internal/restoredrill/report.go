// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

package restoredrill

import (
	"fmt"
	"strings"
)

// Markdown renders the result as the checks section of the drill report.
// It names tables, tenants, evidence ids and hashes, never row contents.
func Markdown(r *Result) string {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }

	ran := map[string]bool{}
	for _, c := range r.Ran {
		ran[c] = true
	}
	status := func(check string) string {
		switch {
		case !ran[check]:
			return "not run (an earlier check failed)"
		case r.Failed == check:
			return "FAILED"
		default:
			return "passed"
		}
	}

	w("## Checks\n\n")
	w("| Check | Result |\n|---|---|\n")
	w("| Rows per tenant match the counts recorded with the backup | %s |\n", status(CheckRows))
	w("| Every evidence file matches its content_hash | %s |\n", status(CheckEvidence))
	w("| Every tenant's audit chain verifies | %s |\n\n", status(CheckAudit))

	w("### Rows per tenant\n\n")
	tenants := r.Expected.Tenants()
	w("%d tables hold rows with a tenant_id, across %d tenants.\n\n", r.Tables, len(tenants))
	if len(tenants) > 0 {
		w("| Tenant | Rows in the backup | Rows restored |\n|---|---|---|\n")
		for _, t := range tenants {
			w("| %s | %d | %d |\n", t, sumTenant(r.Expected, t), sumTenant(r.Restored, t))
		}
		w("\n")
	}
	if len(r.Mismatches) > 0 {
		w("Mismatches:\n\n| Table | Tenant | Rows in the backup | Rows restored |\n|---|---|---|---|\n")
		for _, m := range r.Mismatches {
			w("| %s | %s | %d | %d |\n", m.Table, m.Tenant, m.Expected, m.Restored)
		}
		w("\n")
	}

	if ran[CheckEvidence] {
		w("### Evidence files\n\n")
		w("%d files hashed, %d mismatched, %d legacy files without a recorded hash.\n\n",
			r.EvidenceChecked, len(r.EvidenceBad), len(r.Unhashed))
		if len(r.EvidenceBad) > 0 {
			w("| Evidence | Tenant | Expected sha256 | Observed |\n|---|---|---|---|\n")
			for _, e := range r.EvidenceBad {
				w("| %s | %s | %s | %s |\n", e.EvidenceID, e.TenantID, e.Expected, e.Observed)
			}
			w("\n")
		}
		if len(r.Unhashed) > 0 {
			w("Legacy evidence without a hash (not checked): %s\n\n", strings.Join(r.Unhashed, ", "))
		}
	}

	if ran[CheckAudit] {
		w("### Audit chains\n\n")
		for _, a := range r.Audit {
			w("- %s: %d events\n", a.TenantID, a.Events)
		}
		if len(r.Audit) > 0 {
			w("\n")
		}
		if len(r.AuditBad) > 0 {
			w("| Tenant | Sequence | Break | Detail |\n|---|---|---|---|\n")
			for _, a := range r.AuditBad {
				w("| %s | %d | %s | %s |\n", a.TenantID, a.Sequence, a.Kind, a.Detail)
			}
			w("\n")
		}
	}
	return b.String()
}

func sumTenant(c Counts, tenant string) int64 {
	var n int64
	for _, byTenant := range c {
		n += byTenant[tenant]
	}
	return n
}
