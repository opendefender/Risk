// #719 — server preferences reach the interface at sign-in.

import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { PreferencesSync } from '../PreferencesSync';
import { usePreferenceStore } from '../../../shared/preferences/preferenceStore';
import { langChoice, syncFromStorage, useUIStore } from '../../../store/uiStore';
import type { MyProfile } from '../profileService';

const getMe = vi.fn();
const updateMe = vi.fn();
vi.mock('../profileService', () => ({
  profileService: {
    getMe: () => getMe(),
    updateMe: (patch: unknown) => updateMe(patch),
  },
}));

const toastError = vi.fn();
vi.mock('sonner', () => ({ toast: { error: (msg: string) => toastError(msg) } }));

function profile(over: Partial<MyProfile>): MyProfile {
  return {
    id: 'u1',
    email: 'a@a.io',
    username: 'a',
    full_name: 'A',
    job_title: '',
    phone: '',
    bio: '',
    timezone: '',
    locale: '',
    date_format: '',
    theme_mode: '',
    has_avatar: false,
    effective: {},
    updated_at: '2026-09-17T00:00:00Z',
    ...over,
  };
}

function mount() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={qc}>
      <PreferencesSync />
    </QueryClientProvider>,
  );
}

beforeEach(() => {
  getMe.mockReset();
  updateMe.mockReset();
  toastError.mockReset();
  usePreferenceStore.getState().clear();
  localStorage.removeItem('openrisk-lang');
  useUIStore.getState().followBrowserLang();
  useUIStore.getState().setThemeMode('light');
});

describe('PreferencesSync', () => {
  it('applies theme, own language and date preferences from the server', async () => {
    getMe.mockResolvedValue(
      profile({
        theme_mode: 'dark',
        locale: 'en',
        effective: { locale: 'en', timezone: 'Africa/Douala', date_format: 'YYYY-MM-DD' },
      }),
    );
    mount();
    await waitFor(() => expect(useUIStore.getState().themeMode).toBe('dark'));
    expect(useUIStore.getState().lang).toBe('en');
    expect(usePreferenceStore.getState()).toMatchObject({
      timeZone: 'Africa/Douala',
      pattern: 'YYYY-MM-DD',
    });
  });

  it('leaves the device choices alone when the person set nothing', async () => {
    getMe.mockResolvedValue(profile({ effective: {} }));
    mount();
    await waitFor(() => expect(getMe).toHaveBeenCalled());
    expect(useUIStore.getState().themeMode).toBe('light');
    expect(useUIStore.getState().lang).toBe('fr');
  });

  // #1923: the browser decides, not the organization.
  it('does not take the organization language for a person who chose none', async () => {
    getMe.mockResolvedValue(profile({ effective: { locale: 'en', timezone: 'Africa/Dakar' } }));
    mount();
    await waitFor(() => expect(usePreferenceStore.getState().timeZone).toBe('Africa/Dakar'));
    expect(useUIStore.getState().lang).toBe('fr');
  });

  it('never applies a locale that is not enabled', async () => {
    getMe.mockResolvedValue(profile({ locale: 'ar', effective: { locale: 'ar' } }));
    mount();
    await waitFor(() => expect(getMe).toHaveBeenCalled());
    expect(useUIStore.getState().lang).toBe('fr');
  });
});

/** Long enough for THEME_SAVE_DELAY_MS plus the request. */
const SAVE_WAIT = { timeout: 2000 };

describe('PreferencesSync — saving the theme chosen in the app (#1853)', () => {
  it('TestSaveTheme_Success: saves a theme chosen from the header to the profile', async () => {
    getMe.mockResolvedValue(profile({}));
    updateMe.mockImplementation(async (patch: Partial<MyProfile>) => profile(patch));
    mount();
    await waitFor(() => expect(getMe).toHaveBeenCalled());

    useUIStore.getState().setThemeMode('dark');

    await waitFor(() => expect(updateMe).toHaveBeenCalledWith({ theme_mode: 'dark' }), SAVE_WAIT);
    expect(updateMe).toHaveBeenCalledTimes(1);
    expect(useUIStore.getState().themeMode).toBe('dark');
  });

  it('sends one request for several quick presses, with the last choice', async () => {
    getMe.mockResolvedValue(profile({}));
    updateMe.mockImplementation(async (patch: Partial<MyProfile>) => profile(patch));
    mount();
    await waitFor(() => expect(getMe).toHaveBeenCalled());

    useUIStore.getState().setThemeMode('dark');
    useUIStore.getState().setThemeMode('system');

    await waitFor(() => expect(updateMe).toHaveBeenCalledWith({ theme_mode: 'system' }), SAVE_WAIT);
    expect(updateMe).toHaveBeenCalledTimes(1);
  });

  it('TestSaveTheme_NotFound: does not save back a theme that came from the profile', async () => {
    getMe.mockResolvedValue(profile({ theme_mode: 'dark' }));
    mount();
    await waitFor(() => expect(useUIStore.getState().themeMode).toBe('dark'));

    await new Promise((r) => setTimeout(r, 900));
    expect(updateMe).not.toHaveBeenCalled();
  });

  it('TestSaveTheme_Unauthorized: a refused save restores the theme and says so', async () => {
    getMe.mockResolvedValue(
      profile({ theme_mode: 'light', effective: { timezone: 'Africa/Douala' } }),
    );
    updateMe.mockRejectedValue(new Error('403'));
    mount();
    // The profile has landed (and its theme was applied) before the press.
    await waitFor(() => expect(usePreferenceStore.getState().timeZone).toBe('Africa/Douala'));

    useUIStore.getState().setThemeMode('dark');

    await waitFor(() => expect(updateMe).toHaveBeenCalled(), SAVE_WAIT);
    await waitFor(() => expect(toastError).toHaveBeenCalled(), SAVE_WAIT);
    await waitFor(() => expect(useUIStore.getState().themeMode).toBe('light'));
  });

  it('does not save a theme picked up from another tab', async () => {
    getMe.mockResolvedValue(profile({}));
    mount();
    await waitFor(() => expect(getMe).toHaveBeenCalled());

    const stored = JSON.parse(localStorage.getItem('openrisk-ui') ?? '{"state":{},"version":0}');
    stored.state.themeMode = 'dark';
    localStorage.setItem('openrisk-ui', JSON.stringify(stored));
    await syncFromStorage();
    expect(useUIStore.getState().themeMode).toBe('dark');

    await new Promise((r) => setTimeout(r, 900));
    expect(updateMe).not.toHaveBeenCalled();
  });

  it('a language change during the delay does not cancel the save', async () => {
    getMe.mockResolvedValue(profile({}));
    updateMe.mockImplementation(async (patch: Partial<MyProfile>) => profile(patch));
    mount();
    await waitFor(() => expect(getMe).toHaveBeenCalled());

    useUIStore.getState().setThemeMode('dark');
    useUIStore.getState().setLang('en');

    await waitFor(() => expect(updateMe).toHaveBeenCalledWith({ theme_mode: 'dark' }), SAVE_WAIT);
  });

  it("a tab that picked up another tab's theme still saves a switch back", async () => {
    getMe.mockResolvedValue(profile({}));
    updateMe.mockImplementation(async (patch: Partial<MyProfile>) => profile(patch));
    mount();
    await waitFor(() => expect(getMe).toHaveBeenCalled());
    expect(useUIStore.getState().themeMode).toBe('light');

    const stored = JSON.parse(localStorage.getItem('openrisk-ui') ?? '{"state":{},"version":0}');
    stored.state.themeMode = 'dark';
    localStorage.setItem('openrisk-ui', JSON.stringify(stored));
    await syncFromStorage();

    useUIStore.getState().setThemeMode('light');

    await waitFor(() => expect(updateMe).toHaveBeenCalledWith({ theme_mode: 'light' }), SAVE_WAIT);
  });
});

describe('PreferencesSync — the language (#1923)', () => {
  it('saves a language picked with the switch, once', async () => {
    getMe.mockResolvedValue(profile({ locale: 'fr' }));
    updateMe.mockImplementation(async (patch: Partial<MyProfile>) => profile(patch));
    mount();
    await waitFor(() => expect(langChoice()?.source).toBe('profile'));

    useUIStore.getState().setLang('en');

    await waitFor(() => expect(updateMe).toHaveBeenCalledWith({ locale: 'en' }), SAVE_WAIT);
    await waitFor(() => expect(langChoice()).toEqual({ source: 'profile', lang: 'en' }));
    expect(updateMe).toHaveBeenCalledTimes(1);
  });

  it('moves a language picked before signing in to a profile that has none', async () => {
    useUIStore.getState().setLang('en');
    getMe.mockResolvedValue(profile({}));
    updateMe.mockImplementation(async (patch: Partial<MyProfile>) => profile(patch));
    mount();
    await waitFor(() => expect(updateMe).toHaveBeenCalledWith({ locale: 'en' }), SAVE_WAIT);
    expect(useUIStore.getState().lang).toBe('en');
  });

  it('goes back to the browser when the profile no longer names a language', async () => {
    // Cleared on another device, or left by the person who signed in before.
    useUIStore.getState().setProfileLang('en');
    getMe.mockResolvedValue(profile({}));
    mount();
    await waitFor(() => expect(useUIStore.getState().lang).toBe('fr'));
    expect(langChoice()).toBeNull();
    expect(updateMe).not.toHaveBeenCalled();
  });

  it('a refused save puts the profile language back and says so', async () => {
    getMe.mockResolvedValue(profile({ locale: 'fr' }));
    updateMe.mockRejectedValue(new Error('403'));
    mount();
    await waitFor(() => expect(langChoice()?.source).toBe('profile'));
    useUIStore.getState().setLang('en');
    await waitFor(() => expect(toastError).toHaveBeenCalled(), SAVE_WAIT);
    await waitFor(() => expect(useUIStore.getState().lang).toBe('fr'));
  });

  it('keeps the new language when a theme save answers first', async () => {
    getMe.mockResolvedValue(profile({ locale: 'fr' }));
    let langAnswer: (p: MyProfile) => void = () => undefined;
    updateMe.mockImplementation((patch: Partial<MyProfile>) =>
      patch.locale
        ? new Promise((resolve) => (langAnswer = resolve))
        : // Read before the language was written.
          new Promise((r) => setTimeout(() => r(profile({ locale: 'fr', ...patch })), 50)),
    );
    mount();
    await waitFor(() => expect(langChoice()?.source).toBe('profile'));

    useUIStore.getState().setLang('en');
    useUIStore.getState().setThemeMode('dark');
    await waitFor(() => expect(updateMe).toHaveBeenCalledTimes(2), SAVE_WAIT);
    await new Promise((r) => setTimeout(r, 150));
    expect(useUIStore.getState().lang).toBe('en');

    getMe.mockResolvedValue(profile({ locale: 'en', theme_mode: 'dark' }));
    langAnswer(profile({ locale: 'en', theme_mode: 'dark' }));
    await new Promise((r) => setTimeout(r, 50));
    expect(useUIStore.getState()).toMatchObject({ lang: 'en', themeMode: 'dark' });
    // One answer was left out, so the profile is read again.
    await waitFor(() => expect(getMe).toHaveBeenCalledTimes(2));
  });
});
