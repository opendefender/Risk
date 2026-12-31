// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Where a deep link lands in the risk drawer (#913, #1967).
//
// `/risks?focus=<id>&tab=<name>` has been in links, exports and bookmarks since
// before the redesign, when every section was a tab of its own. The drawer now
// has five tabs, each made of sections, so an old name resolves to the tab that
// holds its content and to the section to bring into view. An unknown name lands
// on the overview.

export const DRAWER_TABS = ['overview', 'treatment', 'score', 'context', 'history'] as const;
export type DrawerTab = (typeof DRAWER_TABS)[number];

export type DrawerSection =
  | 'lifecycle'
  | 'miti'
  | 'ai'
  | 'score'
  | 'smart'
  | 'financial'
  | 'ownership'
  | 'assets'
  | 'controls'
  | 'incidents'
  | 'cti';

/** The element id of a section, for the scroll that brings it into view. */
export const drawerSectionId = (riskId: string, section: DrawerSection) =>
  `risk-drawer-${riskId}-section-${section}`;

export interface DrawerTarget {
  tab: DrawerTab;
  /** The section to bring into view; absent when the link names a whole tab. */
  section?: DrawerSection;
}

export function resolveDrawerTarget(raw: string | null | undefined): DrawerTarget {
  const name = (raw ?? '').trim().toLowerCase();
  switch (name) {
    case 'treatment':
    case 'context':
      return { tab: name };
    case 'timeline':
    case 'history':
      return { tab: 'history' };
    case 'mitigations':
    case 'miti':
      return { tab: 'treatment', section: 'miti' };
    case 'lifecycle':
    case 'ai':
      return { tab: 'treatment', section: name };
    case 'score':
    case 'smart':
    case 'financial':
      return { tab: 'score', section: name };
    case 'ownership':
    case 'cti':
      return { tab: 'context', section: name };
    case 'details':
    case 'overview':
    default:
      return { tab: 'overview' };
  }
}
