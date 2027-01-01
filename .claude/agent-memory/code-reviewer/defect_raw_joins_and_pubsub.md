---
name: raw-joins-and-pubsub-recalc
description: Recurring OpenRisk defect patterns to check on diffs touching raw SQL joins or Redis-event recalculation
metadata:
  type: project
---

- `Table()/Joins()` queries get neither GORM's soft-delete filter nor a tenant scope on the joined table. Compare each one with what the equivalent `Preload` returns.
- Recalculation is driven by Redis pub/sub (at-most-once, every instance subscribes, no reconciliation job seen as of 2027-01-01, #2016). A new trigger inherits event loss and duplicate processing.

**Why:** a deleted asset kept weighing on scores (#2016).
**How to apply:** check both on any diff that adds a join or a score trigger; verify the reconciliation gap still exists before reporting it.
