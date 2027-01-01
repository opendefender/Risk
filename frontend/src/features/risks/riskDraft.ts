// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The unfinished "New risk" form (#1966). Closing it, on purpose or not, keeps
// what was typed; the next opening offers it back. A form started without taking
// the draft up does not replace it: both are kept, and offered one at a time.
//
// Drafts belong to one person in one organization, in this browser only. They hold
// the organization's data, so their prefix is listed in lib/sessionScope: signing out
// or changing organization erases them. When a session
// expires they stay until the next sign-in, which erases them too.

import { z } from 'zod';
import { useAuthStore } from '../../hooks/useAuthStore';

const PREFIX = 'openrisk.draft.';

const draftSchema = z.object({
  savedAt: z.string(),
  values: z.object({
    title: z.string(),
    description: z.string(),
    category_id: z.string(),
    owner_id: z.string(),
    probability: z.number().min(0).max(1),
    impact: z.number().min(0).max(10),
    asset_ids: z.array(z.string()),
    tags: z.array(z.string()),
  }),
  mappings: z.array(
    z.object({
      framework_id: z.string(),
      control_id: z.string().nullish(),
      label: z.string(),
    }),
  ),
});

export type RiskDraft = z.infer<typeof draftSchema>;
export type RiskDraftValues = RiskDraft['values'];

function key(): string {
  const user = useAuthStore.getState().user;
  return `${PREFIX}new-risk.${user?.tenant_id ?? ''}.${user?.id ?? ''}`;
}

/**
 * Whether this tab still speaks for the person signed in to this browser. After
 * a sign-out or a change of organization in another tab, this one keeps its user
 * in memory: writing would bring back the drafts that were just erased.
 */
function stillSignedIn(): boolean {
  const user = useAuthStore.getState().user;
  const stored = z
    .object({ id: z.string(), tenant_id: z.string().nullish() })
    .safeParse(JSON.parse(localStorage.getItem('auth_user') ?? 'null'));
  return (
    stored.success &&
    stored.data.id === user?.id &&
    (stored.data.tenant_id ?? '') === (user?.tenant_id ?? '')
  );
}

/** The drafts of this person in this organization, the latest first. */
export function loadRiskDrafts(): RiskDraft[] {
  try {
    const raw = localStorage.getItem(key());
    if (!raw) return [];
    const stored: unknown = JSON.parse(raw);
    // One at a time: an unreadable draft must not take the others with it.
    return (Array.isArray(stored) ? stored : []).flatMap((d) => {
      const parsed = draftSchema.safeParse(d);
      return parsed.success ? [parsed.data] : [];
    });
  } catch {
    return []; // storage blocked or unreadable: there is no draft to offer
  }
}

/** Returns false when the browser refused: never say "kept" when it was not. */
export function saveRiskDrafts(drafts: readonly RiskDraft[]): boolean {
  try {
    if (!stillSignedIn()) return false;
    if (drafts.length === 0) localStorage.removeItem(key());
    else localStorage.setItem(key(), JSON.stringify(drafts));
    return true;
  } catch {
    return false;
  }
}
