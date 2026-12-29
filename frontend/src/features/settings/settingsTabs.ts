// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

// A self-hosted instance bills nothing (#612, D-040), so it has no billing tab:
// no plan grid, no trial, no checkout. A link to ?tab=billing lands on General.
export function settingsTabVisible(tab: string, selfHosted: boolean): boolean {
  return !(selfHosted && tab === 'billing');
}

/** Pages the server answers for administrators only: no menu entry leads there otherwise. */
export const settingsTabAdminOnly = (tab: string) => tab === 'members' || tab === 'danger';

export function settingsTabShown<T extends string>(tab: T, selfHosted: boolean, fallback: T): T {
  return settingsTabVisible(tab, selfHosted) ? tab : fallback;
}

/**
 * The settings menu, grouped by whose setting it is (#1333): what changes only
 * my account, what changes the organisation for everybody, and what connects it
 * to other tools. Deleting the organisation stands alone, last.
 */
export const SETTINGS_GROUPS = [
  { key: 'account', tabs: ['profile', 'security', 'notif', 'tokens'] },
  { key: 'organization', tabs: ['general', 'members', 'policies', 'billing'] },
  { key: 'connections', tabs: ['integrations', 'fields'] },
  { key: 'danger', tabs: ['danger'] },
] as const;

export type TabKey = (typeof SETTINGS_GROUPS)[number]['tabs'][number];

export const TAB_KEYS: readonly TabKey[] = SETTINGS_GROUPS.flatMap((g) => [...g.tabs]);

export const isTabKey = (value: string | null): value is TabKey =>
  value !== null && (TAB_KEYS as readonly string[]).includes(value);

/** Where a tab lives. Members and My profile are routes of their own, because
 *  other screens link to them; the rest stay on ?tab=. */
export const settingsTabPath = (tab: TabKey): string =>
  tab === 'members' || tab === 'profile' ? `/settings/${tab}` : `/settings?tab=${tab}`;

/** The tab an address names; General when it names none. */
export function settingsTabFrom(pathname: string, search: string): TabKey {
  const routed = pathname.split('/')[2];
  if (routed === 'members' || routed === 'profile') return routed;
  const param = new URLSearchParams(search).get('tab');
  return isTabKey(param) ? param : 'general';
}
