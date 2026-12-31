// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #612 — billing does not show on a self-hosted instance.

import { describe, it, expect } from 'vitest';
import {
  SETTINGS_GROUPS,
  TAB_KEYS,
  settingsTabFrom,
  settingsTabPath,
  settingsTabShown,
  settingsTabVisible,
} from '../settingsTabs';
import fr from '../../../locales/fr.json';

describe('settings tabs on a self-hosted instance', () => {
  it('hides billing on self-hosted', () => {
    expect(settingsTabVisible('billing', true)).toBe(false);
    expect(settingsTabShown('billing', true, 'general')).toBe('general');
  });

  it('keeps billing on the hosted service', () => {
    expect(settingsTabVisible('billing', false)).toBe(true);
    expect(settingsTabShown('billing', false, 'general')).toBe('billing');
  });

  it('leaves every other tab alone', () => {
    for (const k of ['profile', 'general', 'members', 'security', 'danger']) {
      expect(settingsTabVisible(k, true)).toBe(true);
      expect(settingsTabShown(k, true, 'general')).toBe(k);
    }
  });
});

describe('the settings menu', () => {
  it('names each tab once, with a label and a sentence', () => {
    expect(new Set(TAB_KEYS).size).toBe(TAB_KEYS.length);
    expect(Object.keys(fr.settings.tab).sort()).toEqual([...TAB_KEYS].sort());
    expect(Object.keys(fr.settings.group).sort()).toEqual(SETTINGS_GROUPS.map((g) => g.key).sort());
  });

  it('opens every tab from its own address', () => {
    for (const k of TAB_KEYS) {
      const url = new URL(settingsTabPath(k), 'http://x');
      expect(settingsTabFrom(url.pathname, url.search)).toBe(k);
    }
    expect(settingsTabFrom('/settings', '?tab=nope')).toBe('general');
  });
});
