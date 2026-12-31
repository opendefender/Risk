---
name: control-link-journal-posture
description: "#1976 review 2026-12-31 (d26a5096) PASS - control link journal, empty asset_ids unlink; open debt: asset link changes on a risk are not in the audit trail"
metadata:
  type: project
---

#1976 reviewed 2026-12-31 at d26a5096: PASS, no CRITICAL/HIGH.

- Mapping delete now requires the mapping to belong to the path risk and tenant; before, the risk id in the path was ignored.
- Journal entry of a control link exposes only the control label and risk title; both already ride risks:read.
- MEDIUM debt: PATCH /risks/:id asset link changes are never named in the trail (Risk.AuditSnapshot has no assets). Unlinking the last critical asset lowers the score with no recorded cause.
- LOW: timeline `kind` filter runs on the stored action in SQL, then on the derived kind in memory, so derived kinds (link_control) match under no filter.

**Why:** score-lowering edits need a cause an auditor can read.
**How to apply:** on any new derived timeline kind or risk association write, check the filter and the snapshot. Related: [[risk-timeline-actor-posture]], [[recurring-defect-areas]]
