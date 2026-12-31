// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Keeps the signed-in person's server-side preferences and the interface in step
// (#719, #1853, #1980).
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
// this, a theme saved once on the profile page won over every later toggle. A
// language picked with a language switch is saved the same way, so e-mails and
// notifications follow it; loading and syncing never save.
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
  const { mutateAsync: updateProfile } = useUpdateMyProfile();
  const { t } = useI18n();
  // Read through a ref: `t` changes with the language, and re-subscribing on
  // that would cancel a save still waiting out its delay.
  const tRef = useRef(t);
  useEffect(() => {
    tRef.current = t;
  }, [t]);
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
  /** The same for the language. */
  const confirmedLang = useRef(useUIStore.getState().lang);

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
      confirmedLang.current = locale;
      setLang(locale);
    }
    applied.current.locale = locale;
  }, [data, setDatePreferences, setThemeMode, setLang]);

  useEffect(() => {
    let timer: ReturnType<typeof setTimeout> | undefined;
    const unsubscribe = useUIStore.subscribe((state, prev) => {
      if (state.themeMode === prev.themeMode) return;
      // The tab that made the change saves it; the others only show it, and
      // take it as the confirmed value so a later switch back is still saved.
      if (isSyncingFromOtherTab()) {
        confirmedTheme.current = state.themeMode;
        return;
      }
      clearTimeout(timer);
      timer = setTimeout(() => {
        const mode = useUIStore.getState().themeMode;
        // Captured before the request: the optimistic cache update re-runs the
        // effect above, which moves confirmedTheme to the new mode at once.
        const previous = confirmedTheme.current;
        if (mode === previous) return;
        updateProfile({ theme_mode: mode }).then(
          () => {
            confirmedTheme.current = mode;
          },
          () => {
            // Optimistic update put back on refusal, and said so: leaving the
            // new theme on screen would claim a choice the profile does not
            // hold, and the next sign-in would undo it unannounced.
            confirmedTheme.current = previous;
            if (useUIStore.getState().themeMode === mode) {
              useUIStore.getState().setThemeMode(previous);
            }
            toast.error(
              tRef.current(
                'common.themeNotSaved',
                'Your theme could not be saved to your profile, so the previous one is back.',
              ),
            );
          },
        );
      }, THEME_SAVE_DELAY_MS);
    });
    return () => {
      unsubscribe();
      clearTimeout(timer);
    };
  }, [updateProfile]);

  useEffect(() => {
    let timer: ReturnType<typeof setTimeout> | undefined;
    const unsubscribe = useUIStore.subscribe((state, prev) => {
      const picked = state.pickedLang;
      if (!picked || picked === prev.pickedLang) return;
      clearTimeout(timer);
      timer = setTimeout(() => {
        const { lang } = picked;
        const previous = confirmedLang.current;
        if (lang === previous) return;
        updateProfile({ locale: lang }).then(
          () => {
            confirmedLang.current = lang;
          },
          () => {
            if (useUIStore.getState().lang === lang) useUIStore.getState().setLang(previous);
            toast.error(
              tRef.current(
                'common.languageNotSaved',
                'Your language could not be saved to your profile, so the previous one is back.',
              ),
            );
          },
        );
      }, THEME_SAVE_DELAY_MS);
    });
    return () => {
      unsubscribe();
      clearTimeout(timer);
    };
  }, [updateProfile]);

  return null;
}
