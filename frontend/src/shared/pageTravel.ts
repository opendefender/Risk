// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { activeNavKey, ALL_NAV_ITEMS } from './navModel';

/** Where an address sits in the menu, top to bottom. */
const rank = (path: string) => {
  const key = activeNavKey(ALL_NAV_ITEMS, path, '');
  return ALL_NAV_ITEMS.findIndex((item) => item.key === key);
};

/** The way from one page to the other, in pixels of travel for the new one. */
export function travel(from: string | null, to: string): { x: number; y: number } {
  if (from === null || from === to) return { x: 0, y: 18 };
  const inside = (a: string, b: string) => a !== '/' && b.startsWith(`${a}/`);
  if (inside(from, to)) return { x: 72, y: 0 };
  if (inside(to, from)) return { x: -72, y: 0 };
  return { x: 0, y: rank(to) < rank(from) ? -44 : 44 };
}
