---
name: pattern-device-pref-vs-profile
description: Defect pattern when a preference lives both in localStorage/Zustand and in the server profile (language, theme)
metadata:
  type: feedback
---

When a diff syncs a device-stored preference with the server profile, trace each of these.

- Sign-out that removes the storage key but leaves the in-memory store value (login page keeps the previous person's setting).
- Routes outside DashboardLayout (onboarding, public pages) where the sync component is not mounted, so a pick is undone at mount.
- A dirty form that submits the whole profile and overwrites a value saved meanwhile by a header switch.
- Optimistic mutations that restore a full profile snapshot, reverting a sibling field saved concurrently.
- A patch built from react-hook-form `dirtyFields` while a `reset(..., { keepValues: true })` path (refused save) empties them: the next save drops typed fields and reports success.
- A store action that waits for a lazy chunk before recording the choice, so a reader sees the old value.

**Why:** these recurred while reviewing the preference sync work; unit tests on the store alone did not show them.

**How to apply:** any diff touching a sync component, `uiStore`, or `sessionScope`.
