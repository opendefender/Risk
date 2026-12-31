// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The unfinished "New risk" form (#1966). Closing it, on purpose or not, keeps
// what was typed; the next opening offers it back.
//
// One draft per person and organization, in this browser only. It holds the
// organization's data, so its prefix is listed in lib/sessionScope: signing out
// or changing organization erases it.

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

export function loadRiskDraft(): RiskDraft | null {
  try {
    const raw = localStorage.getItem(key());
    if (!raw) return null;
    const parsed = draftSchema.safeParse(JSON.parse(raw));
    return parsed.success ? parsed.data : null;
  } catch {
    return null; // storage blocked or unreadable: there is no draft to offer
  }
}

/** Returns false when the browser refused: never say "kept" when it was not. */
export function saveRiskDraft(draft: RiskDraft): boolean {
  try {
    localStorage.setItem(key(), JSON.stringify(draft));
    return true;
  } catch {
    return false;
  }
}

export function clearRiskDraft(): void {
  try {
    localStorage.removeItem(key());
  } catch {
    /* storage blocked: nothing was kept either */
  }
}
