// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The 'system' theme is honoured reliably (#1853): the switch never freezes it
// into an explicit choice, and a choice made in one tab is not overwritten by a
// stale copy held by another.

import { describe, it, expect, beforeEach, vi } from 'vitest';

import { syncFromStorage, useUIStore } from '../uiStore';
import { isCatalogLoaded } from '../../i18n/catalog';

/** Make the OS report a dark or light preference. */
function osPrefers(scheme: 'dark' | 'light') {
  vi.mocked(window.matchMedia).mockImplementation((query: string) => ({
    matches: query === '(prefers-color-scheme: dark)' ? scheme === 'dark' : false,
    media: query,
    onchange: null,
    addListener: vi.fn(),
    removeListener: vi.fn(),
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    dispatchEvent: vi.fn(),
  }));
}

const html = () => document.documentElement.getAttribute('data-theme');

/** What another tab would leave in localStorage. */
function writeFromOtherTab(state: Record<string, unknown>) {
  const current = JSON.parse(localStorage.getItem('openrisk-ui') ?? '{"state":{},"version":0}');
  localStorage.setItem(
    'openrisk-ui',
    JSON.stringify({ ...current, state: { ...current.state, ...state } }),
  );
}

beforeEach(() => {
  localStorage.removeItem('openrisk-ui');
  osPrefers('dark');
  useUIStore.getState().setLang('fr');
  useUIStore.getState().setThemeMode('system');
});

describe('theme toggle', () => {
  it('TestToggleTheme_Success: returns to system when the target matches the OS', () => {
    osPrefers('dark');
    useUIStore.getState().setThemeMode('system');
    expect(html()).toBe('dark');

    useUIStore.getState().toggleTheme();
    expect(useUIStore.getState().themeMode).toBe('light');
    expect(html()).toBe('light');

    useUIStore.getState().toggleTheme();
    expect(useUIStore.getState().themeMode).toBe('system');
    expect(html()).toBe('dark');
  });

  it('keeps an explicit choice when it differs from the OS', () => {
    osPrefers('light');
    useUIStore.getState().setThemeMode('system');
    expect(html()).toBe('light');

    useUIStore.getState().toggleTheme();
    expect(useUIStore.getState().themeMode).toBe('dark');
    expect(html()).toBe('dark');
  });

  it('system follows the OS in both directions', () => {
    osPrefers('light');
    useUIStore.getState().setThemeMode('system');
    expect(html()).toBe('light');
    osPrefers('dark');
    useUIStore.getState().setThemeMode('system');
    expect(html()).toBe('dark');
  });
});

describe('cross-tab sync', () => {
  it('applies a theme mode written by another tab', async () => {
    osPrefers('light');
    useUIStore.getState().setThemeMode('dark');
    expect(html()).toBe('dark');

    writeFromOtherTab({ themeMode: 'system' });
    await syncFromStorage();

    expect(useUIStore.getState().themeMode).toBe('system');
    expect(useUIStore.getState().theme).toBe('light');
    expect(html()).toBe('light');
  });

  it('a stale tab no longer overwrites the choice once synced', async () => {
    osPrefers('light');
    useUIStore.getState().setThemeMode('dark');

    // Another tab goes back to system.
    writeFromOtherTab({ themeMode: 'system' });
    window.dispatchEvent(new StorageEvent('storage', { key: 'openrisk-ui' }));
    await vi.waitFor(() => expect(useUIStore.getState().themeMode).toBe('system'));

    // This tab then saves an unrelated preference: the theme choice survives.
    useUIStore.getState().cycleDensity();
    const saved = JSON.parse(localStorage.getItem('openrisk-ui') ?? '{}');
    expect(saved.state.themeMode).toBe('system');
    expect(html()).toBe('light');
    useUIStore.getState().setDensity('comfort');
  });

  it('re-reading another tab writes nothing back, so tabs cannot loop', async () => {
    useUIStore.getState().setThemeMode('dark');
    writeFromOtherTab({ themeMode: 'system', density: 'compact' });
    const before = localStorage.getItem('openrisk-ui');
    const spy = vi.spyOn(localStorage, 'setItem');

    await syncFromStorage();

    expect(spy).not.toHaveBeenCalled();
    expect(localStorage.getItem('openrisk-ui')).toBe(before);
    expect(document.documentElement.getAttribute('data-density')).toBe('compact');
    spy.mockRestore();
    useUIStore.getState().setDensity('comfort');
  });

  it("takes another tab's language only once its catalogue is there", async () => {
    const loaded = isCatalogLoaded('en');
    localStorage.setItem('openrisk-lang', 'switch:en');
    writeFromOtherTab({ lang: 'en' });

    const pending = syncFromStorage();
    // A lazy catalogue must arrive before the tab switches language (#966).
    if (!loaded) expect(useUIStore.getState().lang).toBe('fr');
    await pending;

    await vi.waitFor(() => expect(useUIStore.getState().lang).toBe('en'));
    expect(document.documentElement.getAttribute('lang')).toBe('en');
  });

  it('TestSyncFromStorage_NotFound: missing storage falls back to the current state', async () => {
    osPrefers('dark');
    useUIStore.getState().setThemeMode('system');
    localStorage.removeItem('openrisk-ui');

    await syncFromStorage();

    expect(useUIStore.getState().themeMode).toBe('system');
    expect(html()).toBe('dark');
  });

  it('TestSyncFromStorage_Unauthorized: ignores storage events for other keys', async () => {
    osPrefers('light');
    useUIStore.getState().setThemeMode('dark');
    const spy = vi.spyOn(useUIStore.persist, 'rehydrate');

    window.dispatchEvent(new StorageEvent('storage', { key: 'locale' }));

    expect(spy).not.toHaveBeenCalled();
    expect(html()).toBe('dark');
    spy.mockRestore();
  });
});
