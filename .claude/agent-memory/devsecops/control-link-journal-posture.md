---
name: control-link-journal-posture
description: "#1976 review 2026-12-31 (d26a5096) PASS - control link journal, empty asset_ids unlink, asset relinks named in the trail"
metadata:
  type: project
---

#1976 reviewed 2026-12-31 at d26a5096: PASS, no CRITICAL/HIGH.

- Mapping delete now requires the mapping to belong to the path risk and tenant; before, the risk id in the path was ignored.
- Journal entry of a control link exposes only the control label and risk title; both already ride risks:read.
- Fixed on the same branch (round 2, PASS at 21d97cb1): asset relinks are named in the trail through a collector note, and the `kind` filter also asks for the changed field.
- LOW left: `kind=link_control` does not return links journaled before #1976 (stored as `create`, no changed field).

**Why:** score-lowering edits need a cause an auditor can read.
**How to apply:** on any new derived timeline kind or risk association write, check the filter and the snapshot. Related: [[risk-timeline-actor-posture]], [[recurring-defect-areas]]
