// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import type { Assignee } from '../../services/ownershipService';

/** Someone shown on screen: a member, or a name the record keeps as text. */
export interface Person {
  /** Absent when the record names somebody who is not a member. */
  id?: string;
  name: string;
  email?: string;
  hasAvatar?: boolean;
  /** What they do on this item, already translated ("Responsable"). */
  role?: string;
}

/** What a record says about somebody. Any part may be missing. */
export interface PersonRef {
  id?: string | null;
  email?: string | null;
  name?: string | null;
  role?: string;
}

/** How many profile colours there are: --profile-1 to --profile-8 (tokens.css). */
export const PROFILE_COLORS = 8;

/**
 * The colour of an account that has no picture. It is worked out from the
 * account id, so it is the same on every screen without being stored, and it
 * survives a change of name. Somebody without an account gets none.
 */
export function profileColor(userId: string | undefined): string | undefined {
  if (!userId) return undefined;
  let hash = 0x811c9dc5;
  for (const c of userId.toLowerCase()) hash = Math.imul(hash ^ c.charCodeAt(0), 0x01000193);
  return `var(--profile-${((hash >>> 0) % PROFILE_COLORS) + 1})`;
}

/** "Awa Diop" → AD, "awa.diop@x.io" → AD, "awa" → A. */
export function initialsOf(name: string | undefined, fallback = '?'): string {
  const words = (name ?? '')
    .trim()
    .replace(/@.*$/, '')
    .split(/[\s._-]+/)
    .filter(Boolean);
  return ((words[0]?.[0] ?? '') + (words[1]?.[0] ?? '')).toUpperCase() || fallback;
}

/**
 * The member a record points at, by id then by email. A name alone never
 * matches: two people may share it, and the wrong face is worse than none.
 */
export function resolvePerson(members: readonly Assignee[], ref: PersonRef): Person | null {
  const email = (ref.email || (ref.name?.includes('@') ? ref.name : ''))?.trim().toLowerCase();
  const member = ref.id
    ? members.find((m) => m.user_id === ref.id)
    : members.find((m) => email && m.email.toLowerCase() === email);
  if (member) {
    return {
      id: member.user_id,
      name: member.full_name?.trim() || member.email,
      email: member.email,
      hasAvatar: member.has_avatar,
      role: ref.role,
    };
  }
  const name = ref.name?.trim() || ref.email?.trim();
  if (!name) return null;
  return { id: ref.id ?? undefined, name, email: ref.email ?? undefined, role: ref.role };
}

/** Each person once. Somebody who holds two roles keeps both. */
export function resolvePeople(members: readonly Assignee[], refs: readonly PersonRef[]): Person[] {
  const seen = new Map<string, Person>();
  for (const ref of refs) {
    const person = resolvePerson(members, ref);
    if (!person) continue;
    const key = person.id ?? person.name.toLowerCase();
    const known = seen.get(key);
    if (!known) seen.set(key, person);
    else if (person.role && !known.role?.split(', ').includes(person.role)) {
      seen.set(key, {
        ...known,
        role: known.role ? `${known.role}, ${person.role}` : person.role,
      });
    }
  }
  return [...seen.values()];
}
