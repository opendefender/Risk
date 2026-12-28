// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Keeps the signed-in person's server-side preferences and the interface in step
// (#719, #1853).
//
// Server → interface. Theme and language are applied when the SERVER value
// changes — at sign-in, and right after they are edited in the profile — not on
// every refetch, so a quick toggle in the header is not snapped back behind the
// person's back. Date preferences are copied on every change: nothing else
// writes them.
//
// Interface → server. A theme chosen anywhere in the app (the header switch,
// the `t` shortcut, the command palette) is saved to the profile, so the next
// sign-in — or another device — does not bring back an older theme. Without
// this, a theme saved once on the profile page won over every later toggle.
//
// Renders nothing; mounted once inside the authenticated layout.

import { useEffect, useRef } from 'react';
import { toast } from 'sonner';

import { useI18n } from '../../hooks/useI18n';
import { ENABLED_LOCALES, isLocaleCode } from '../../i18n/locales';
import { isSyncingFromOtherTab, useUIStore, type ThemeMode } from '../../store/uiStore';
import { usePreferenceStore, toDatePattern } from '../../shared/preferences/preferenceStore';
import { useMyProfile, useUpdateMyProfile } from './useProfile';

/** Quiet period before a theme change is saved, so a few quick presses on the
 *  switch send one request, and responses cannot land out of order. */
export const THEME_SAVE_DELAY_MS = 600;

export function PreferencesSync() {
  const { data } = useMyProfile();
  const { mutate: updateProfile } = useUpdateMyProfile();
  const { t } = useI18n();
  const setThemeMode = useUIStore((s) => s.setThemeMode);
  const setLang = useUIStore((s) => s.setLang);
  const setDatePreferences = usePreferenceStore((s) => s.setDatePreferences);
  const applied = useRef<{ theme?: string; locale?: string }>({});
  /**
   * The theme mode known to be in place: the server's once it has one, else the
   * mode this tab started with. A change back to it is not saved, and a refused
   * save restores it.
   */
  const confirmedTheme = useRef<ThemeMode>(useUIStore.getState().themeMode);

  useEffect(() => {
    if (!data) return;
    setDatePreferences({
      timeZone: data.effective.timezone || undefined,
      pattern: toDatePattern(data.effective.date_format),
    });

    const theme = data.theme_mode;
    if (theme && theme !== applied.current.theme) {
      // Before applying: the store change this causes must not be saved back.
      confirmedTheme.current = theme;
      setThemeMode(theme);
    }
    applied.current.theme = theme;

    const locale = data.effective.locale;
    if (
      locale &&
      locale !== applied.current.locale &&
      isLocaleCode(locale) &&
      ENABLED_LOCALES.includes(locale)
    ) {
      setLang(locale);
    }
    applied.current.locale = locale;
  }, [data, setDatePreferences, setThemeMode, setLang]);

  useEffect(() => {
    let timer: ReturnType<typeof setTimeout> | undefined;
    const unsubscribe = useUIStore.subscribe((state, prev) => {
      if (state.themeMode === prev.themeMode) return;
      // The tab that made the change saves it; the others only show it.
      if (isSyncingFromOtherTab()) return;
      clearTimeout(timer);
      timer = setTimeout(() => {
        const mode = useUIStore.getState().themeMode;
        if (mode === confirmedTheme.current) return;
        updateProfile(
          { theme_mode: mode },
          {
            onSuccess: () => {
              confirmedTheme.current = mode;
            },
            onError: () => {
              // Optimistic update put back on refusal, and said so: leaving the
              // new theme on screen would claim a choice the profile does not
              // hold, and the next sign-in would undo it unannounced.
              if (useUIStore.getState().themeMode === mode) {
                useUIStore.getState().setThemeMode(confirmedTheme.current);
              }
              toast.error(
                t('messages.themeNotSaved', 'Theme not saved to your profile: it was restored.'),
              );
            },
          },
        );
      }, THEME_SAVE_DELAY_MS);
    });
    return () => {
      unsubscribe();
      clearTimeout(timer);
    };
  }, [updateProfile, t]);

  return null;
}
