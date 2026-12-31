// #719 — server preferences reach the interface at sign-in.

import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { PreferencesSync } from '../PreferencesSync';
import { usePreferenceStore } from '../../../shared/preferences/preferenceStore';
import { syncFromStorage, useUIStore } from '../../../store/uiStore';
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
  useUIStore.getState().setLang('fr');
  useUIStore.getState().setThemeMode('light');
});

describe('PreferencesSync', () => {
  it('applies theme, effective language and date preferences from the server', async () => {
    getMe.mockResolvedValue(
      profile({
        theme_mode: 'dark',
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

  it('never applies a locale that is not enabled', async () => {
    getMe.mockResolvedValue(profile({ effective: { locale: 'ar' } }));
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

describe('PreferencesSync: saving the language picked in the app (#1980)', () => {
  it('TestSaveLanguage_Success: saves the language picked with the switch', async () => {
    getMe.mockResolvedValue(profile({}));
    updateMe.mockImplementation(async (patch: Partial<MyProfile>) => profile(patch));
    mount();
    await waitFor(() => expect(getMe).toHaveBeenCalled());

    useUIStore.getState().toggleLang();

    await waitFor(() => expect(updateMe).toHaveBeenCalledWith({ locale: 'en' }), SAVE_WAIT);
    expect(updateMe).toHaveBeenCalledTimes(1);
  });

  it('TestSaveLanguage_NotFound: never saves on load or on sync', async () => {
    getMe.mockResolvedValue(profile({ effective: { locale: 'en' } }));
    mount();
    await waitFor(() => expect(useUIStore.getState().lang).toBe('en'));

    const stored = JSON.parse(localStorage.getItem('openrisk-ui') ?? '{"state":{},"version":0}');
    stored.state.lang = 'fr';
    localStorage.setItem('openrisk-ui', JSON.stringify(stored));
    await syncFromStorage();
    expect(useUIStore.getState().lang).toBe('fr');

    await new Promise((r) => setTimeout(r, 900));
    expect(updateMe).not.toHaveBeenCalled();
  });

  it('TestSaveLanguage_Unauthorized: a refused save restores the language and says so', async () => {
    getMe.mockResolvedValue(profile({}));
    updateMe.mockRejectedValue(new Error('403'));
    mount();
    await waitFor(() => expect(getMe).toHaveBeenCalled());

    useUIStore.getState().toggleLang();

    await waitFor(() => expect(toastError).toHaveBeenCalled(), SAVE_WAIT);
    await waitFor(() => expect(useUIStore.getState().lang).toBe('fr'));
  });
});
