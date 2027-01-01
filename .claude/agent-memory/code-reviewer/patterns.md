---
name: recurring-defect-patterns
description: Defect patterns to check first when reviewing OpenRisk backend diffs
metadata:
  type: feedback
---

- Postgres-only tests (`t.Skip("PostgreSQL only")`) pass as "ok" locally on SQLite; claims backed only by them (p95, locking, SKIP LOCKED) are unverified in review. Say so.
- Docs drift: ADR prose often not updated when the implementer deviates (lease, placeholder rows). Compare ADR text with code, ask for an amendment.
- Comments naming a test file that does not exist (test lives elsewhere). Grep the cited path.
- "Every write path marks X" claims: grep for other writers (boot reconcilers, workers) of the same tables.
- Multi-row `UPDATE ... IN (...)` inside request transactions: lock-order deadlock risk on legacy write paths; flag as WARNING.
- Form simplification that stops sending a field: check for a discriminator queried server-side (`assets.category = 'vendor'` IS the vendor register). Grep `<field> = ?` and every other opener of the shared modal (`initialType`). A test asserting the field is absent can lock the defect in.

**Why:** these recurred in the #555 review.
**How to apply:** run these greps before reading the diff line by line.
- Server-side token revocation changes: the SPA keeps a per-tab in-memory Bearer that beats the (shared, fresher) cookie, and `lib/api.ts` treats TOKEN_REVOKED as final. Check other tabs and in-flight requests of the device that is meant to stay signed in; Go e2e tests send cookies only and miss it.
