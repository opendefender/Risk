// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1923: the browser decides the language until someone picks one, and the
// system decides the theme.

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

function browserSpeaks(...languages: string[]) {
  Object.defineProperty(window.navigator, 'languages', { configurable: true, value: languages });
}

/** The store as a fresh page load builds it. */
async function openApp() {
  vi.resetModules();
  const { loadCatalog } = await import('../../i18n/catalog');
  await Promise.all([loadCatalog('fr'), loadCatalog('en')]);
  return (await import('../uiStore')).useUIStore;
}

beforeEach(() => localStorage.clear());
afterEach(() => {
  localStorage.clear();
  browserSpeaks('fr-FR', 'fr');
});

describe('language on a first visit', () => {
  it('opens in the browser language', async () => {
    browserSpeaks('en-GB', 'fr');
    const store = await openApp();
    expect(store.getState().lang).toBe('en');
    expect(document.documentElement.lang).toBe('en');
  });

  it('takes the first language offered, and French when none is', async () => {
    browserSpeaks('de-DE', 'fr-CM', 'en');
    expect((await openApp()).getState().lang).toBe('fr');
    browserSpeaks('de-DE', 'ar');
    expect((await openApp()).getState().lang).toBe('fr');
  });

  it('follows the browser on the next visit when nobody picked a language', async () => {
    browserSpeaks('fr-FR');
    const first = await openApp();
    // Any other preference writes the whole state, language included.
    first.getState().setDensity('compact');
    browserSpeaks('en-US');
    expect((await openApp()).getState().lang).toBe('en');
  });

  it('keeps a language someone picked, whatever the browser says', async () => {
    browserSpeaks('en-US');
    (await openApp()).getState().setLang('fr');
    expect((await openApp()).getState().lang).toBe('fr');
  });

  it('goes back to the browser once the choice is cleared', async () => {
    browserSpeaks('en-US');
    const store = await openApp();
    store.getState().setLang('fr');
    store.getState().followBrowserLang();
    expect(store.getState().lang).toBe('en');
    expect((await openApp()).getState().lang).toBe('en');
  });
});

describe('what counts as a choice', () => {
  // Older versions wrote the organization's language under `locale`.
  it('ignores the language an older version stored', async () => {
    localStorage.setItem('locale', 'fr');
    browserSpeaks('en-US');
    expect((await openApp()).getState().lang).toBe('en');
  });

  it('follows the browser list as it changes, until someone picks', async () => {
    browserSpeaks('fr-FR');
    const store = await openApp();
    browserSpeaks('en-US');
    window.dispatchEvent(new Event('languagechange'));
    expect(store.getState().lang).toBe('en');

    store.getState().setLang('fr');
    window.dispatchEvent(new Event('languagechange'));
    expect(store.getState().lang).toBe('fr');
  });

  it('drops the copy of a profile at sign-out, and keeps a pick of the device', async () => {
    const store = await openApp();
    const { forgetProfileLang, langChoice } = await import('../uiStore');
    store.getState().setLang('en');
    forgetProfileLang();
    expect(langChoice()).toEqual({ source: 'switch', lang: 'en' });
    store.getState().setProfileLang('en');
    forgetProfileLang();
    expect(langChoice()).toBeNull();
  });
});

describe('another tab', () => {
  it('shows the language picked there, and goes back to the browser with it', async () => {
    browserSpeaks('fr-FR');
    const store = await openApp();
    const { syncFromStorage } = await import('../uiStore');
    // The other tab wrote its state before leaving French.
    localStorage.setItem('openrisk-ui', JSON.stringify({ state: { lang: 'fr' }, version: 0 }));
    localStorage.setItem('openrisk-lang', 'switch:en');
    await syncFromStorage();
    expect(store.getState().lang).toBe('en');

    localStorage.removeItem('openrisk-lang');
    await syncFromStorage();
    expect(store.getState().lang).toBe('fr');
    expect(localStorage.getItem('openrisk-lang')).toBeNull();
  });
});

describe('theme on a first visit', () => {
  it.each([
    [true, 'dark'],
    [false, 'light'],
  ])('system dark = %s opens the %s theme', async (dark, theme) => {
    const original = window.matchMedia;
    window.matchMedia = vi.fn().mockImplementation((media: string) => ({
      matches: dark,
      media,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    }));
    try {
      const store = await openApp();
      expect(store.getState()).toMatchObject({ themeMode: 'system', theme });
    } finally {
      window.matchMedia = original;
    }
  });
});
