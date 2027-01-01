// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Where unfinished forms are kept (#1966, #2036). Leaving one, on purpose or not,
// keeps what was typed; the next opening offers it back. A form started without
// taking the draft up does not replace it: both are kept, and offered one at a time.
//
// Drafts belong to one person in one organization, in this browser only. They hold
// the organization's data, so their prefix is listed in lib/sessionScope: signing out
// or changing organization erases them. When a session expires they stay until the
// next sign-in, which erases them too.

import { z } from 'zod';
import { useAuthStore } from '../../hooks/useAuthStore';

const PREFIX = 'openrisk.draft.';

export type Draft<T> = T & { id: string; savedAt: string };

// Drafts written before #2036 have no id: the time they were saved stands for it.
const envelope = z
  .object({ id: z.string().optional(), savedAt: z.string() })
  .transform(({ id, savedAt }) => ({ id: id ?? savedAt, savedAt }));

/** Not crypto.randomUUID: it does not exist on an installation served over http. */
export const newDraftId = () => `${Date.now()}-${Math.random().toString(36).slice(2)}`;

/** One list per form, person and organization. */
export function draftKey(form: string): string {
  const user = useAuthStore.getState().user;
  return `${PREFIX}${form}.${user?.tenant_id ?? ''}.${user?.id ?? ''}`;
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

function readList(key: string): unknown[] {
  const raw = localStorage.getItem(key);
  try {
    const stored: unknown = JSON.parse(raw ?? '[]');
    return Array.isArray(stored) ? stored : [];
  } catch {
    return []; // not ours any more: the next write replaces it
  }
}

const isDraft = (entry: unknown, id: string) => {
  const parsed = envelope.safeParse(entry);
  return parsed.success && parsed.data.id === id;
};

/** The drafts of one form, the latest first. */
export function loadDrafts<T extends object>(key: string, schema: z.ZodType<T>): Draft<T>[] {
  try {
    // One at a time: an unreadable draft must not take the others with it.
    return readList(key).flatMap((entry) => {
      const head = envelope.safeParse(entry);
      const content = schema.safeParse(entry);
      return head.success && content.success ? [{ ...content.data, ...head.data }] : [];
    });
  } catch {
    return []; // storage blocked or unreadable: there is no draft to offer
  }
}

/**
 * Writes one draft and leaves the others alone, another tab's included. Returns
 * false when the browser refused: never say "kept" when it was not.
 */
export function putDraft<T extends object>(key: string, draft: Draft<T>): boolean {
  try {
    if (!stillSignedIn()) return false;
    const others = readList(key).filter((entry) => !isDraft(entry, draft.id));
    localStorage.setItem(key, JSON.stringify([draft, ...others]));
    return true;
  } catch {
    return false;
  }
}

export function removeDraft(key: string, id: string): void {
  try {
    const list = readList(key);
    const others = list.filter((entry) => !isDraft(entry, id));
    if (others.length === list.length) return;
    if (others.length === 0) localStorage.removeItem(key);
    else localStorage.setItem(key, JSON.stringify(others));
  } catch {
    // Storage blocked: there is nothing to remove.
  }
}
