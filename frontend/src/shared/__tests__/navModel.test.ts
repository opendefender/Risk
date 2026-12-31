// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #270 / UX-16 — the sidebar is grouped by intention, at most seven top-level
// entries, and no entry lives in two groups.
//
// The merge 91df861 left a second `g_pilot` group carrying risks,
// vulnerabilities, mitigations, incidents and automation, which were already in
// Évaluer, Identifier and Traiter: seven groups, five entries rendered twice,
// and nothing failed. These tests are what fails now.

import { describe, it, expect } from 'vitest';

import {
  NAV_GROUPS,
  activeNavKey,
  ALL_NAV_ITEMS,
  pinnedItems,
  sidebarGroups,
  visibleNavGroups,
} from '../navModel';

const target = (i: { href?: string; path: string }) => i.href ?? i.path;

describe('navigation model (UX-16)', () => {
  it('follows the ratified intentions, in the order of the work', () => {
    expect(NAV_GROUPS.map((g) => g.groupKey)).toEqual([
      'g_pilot',
      'g_identify',
      'g_evaluate',
      'g_treat',
      'g_prove',
      'g_admin',
    ]);
  });

  it('has at most seven top-level entries, pinned entries included', () => {
    expect(pinnedItems(NAV_GROUPS).length + NAV_GROUPS.length).toBeLessThanOrEqual(7);
  });

  it('never puts an entry in two groups', () => {
    const keys = NAV_GROUPS.flatMap((g) => g.items.map((i) => i.key));
    const links = NAV_GROUPS.flatMap((g) => g.items.map(target));
    expect(keys.filter((k, i) => keys.indexOf(k) !== i)).toEqual([]);
    expect(links.filter((l, i) => links.indexOf(l) !== i)).toEqual([]);
  });

  it('keeps each core entry in its ratified intention', () => {
    const groupOf = (key: string) =>
      NAV_GROUPS.find((g) => g.items.some((i) => i.key === key))?.groupKey;
    expect(groupOf('dashboard')).toBe('g_pilot');
    expect(groupOf('vulnerabilities')).toBe('g_identify');
    expect(groupOf('vendors')).toBe('g_identify');
    expect(groupOf('risks')).toBe('g_evaluate');
    expect(groupOf('mitigations')).toBe('g_treat');
    expect(groupOf('incidents')).toBe('g_treat');
    expect(groupOf('automation')).toBe('g_treat');
    expect(groupOf('compliance')).toBe('g_prove');
  });

  // #1333: a second view of a page is reached from the page, not from a second
  // sidebar entry. It stays in the model so search and the breadcrumb know it.
  it('shows one sidebar entry for a page and its other views', () => {
    const shown = sidebarGroups(NAV_GROUPS).flatMap((g) => g.items.map((i) => i.key));
    for (const view of ['analytics', 'universe', 'emerging', 'roles']) {
      expect(shown).not.toContain(view);
    }
    const paths = sidebarGroups(NAV_GROUPS).flatMap((g) => g.items.map((i) => i.path));
    expect(paths.filter((p, i) => paths.indexOf(p) !== i)).toEqual([]);
  });

  it('points every folded view at an entry the sidebar draws', () => {
    const shown = new Set(sidebarGroups(NAV_GROUPS).flatMap((g) => g.items.map((i) => i.key)));
    for (const item of ALL_NAV_ITEMS.filter((i) => i.within)) {
      expect(shown.has(item.within!), item.key).toBe(true);
    }
    expect(activeNavKey(ALL_NAV_ITEMS, '/settings/members', '')).toBe('settings');
    expect(activeNavKey(ALL_NAV_ITEMS, '/ai/emerging-risks', '')).toBe('ai');
  });

  it('never hides a folded view from a role that could open its parent entry', () => {
    // A folded view must not need a page its reader cannot open.
    for (const item of ALL_NAV_ITEMS.filter((i) => i.within)) {
      const parent = ALL_NAV_ITEMS.find((i) => i.key === item.within)!;
      expect(parent.perm === undefined || parent.perm === item.perm, item.key).toBe(true);
      expect(parent.adminOnly ?? false, item.key).toBe(false);
    }
  });

  it('drops a group a restricted role cannot use, without duplicating the rest', () => {
    // An auditor-like role: compliance only. Évaluer and Traiter have nothing
    // left for them and must disappear rather than render as empty headings.
    const can = (perm: string) => perm === 'compliance:read';
    const groups = visibleNavGroups(can, false).map((g) => g.groupKey);
    expect(groups).not.toContain('g_evaluate');
    expect(groups).not.toContain('g_treat');
    expect(groups).toContain('g_prove');
    expect(new Set(groups).size).toBe(groups.length);
  });
});
