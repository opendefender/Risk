// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import {
  DEFAULT_LOCALE,
  ENABLED_LOCALES,
  localeDirection,
  negotiateLocale,
  resolveLocale,
  type LocaleCode,
} from '../i18n/locales';
import { isCatalogLoaded, loadCatalog } from '../i18n/catalog';

export type Theme = 'dark' | 'light';
/**
 * What the user chose. `system` follows the OS setting and keeps following it
 * as that setting changes, which is why the preference and the resolved value
 * have to be stored separately: collapsing them would freeze `system` to
 * whatever the OS happened to be at the moment of the choice.
 */
export type ThemeMode = 'dark' | 'light' | 'system';

/** The OS preference, or 'dark' where it cannot be read (SSR, old browsers). */
export function systemTheme(): Theme {
  if (typeof window === 'undefined' || !window.matchMedia) return 'dark';
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

/** Resolves a mode to the theme actually applied to <html>. */
export function resolveTheme(mode: ThemeMode): Theme {
  return mode === 'system' ? systemTheme() : mode;
}
export type Variant = 'azure' | 'sky' | 'teal' | 'iris' | 'plum' | 'graphite';
/**
 * The active language. Derived from the locale registry rather than written out
 * here: adding a language to `src/i18n/locales.ts` widens this type and every
 * `switch` and comparison in the app keeps compiling. Nothing outside the
 * registry is allowed to enumerate languages.
 */
export type Lang = LocaleCode;
/** UI density (docs/UI_ELEVATION_PROPOSAL §1.2). Confort is the ratified default. */
export type Density = 'comfort' | 'compact' | 'spacious';

interface UIState {
  /** Resolved theme currently on <html>. Read this to render. */
  theme: Theme;
  /** The user's choice, including 'system'. Read this to render the picker. */
  themeMode: ThemeMode;
  variant: Variant;
  /** The organization accent last applied on this device. Kept so that a reload
   *  does not put it back over the colour this person chose since. */
  orgAccent?: string;
  lang: Lang;
  density: Density;
  sidebarCollapsed: boolean;
  /**
   * The get-started checklist is hidden by the user's choice (#438 criterion 15).
   *
   * A UI PREFERENCE, not activation state. Activation lives on the server and
   * always will — that is what fixed the checklist that never ticked. But "I do
   * not want to look at this panel" is about this person on this device, it is
   * not a fact about the tenant, and putting it on the server would make hiding
   * a panel a write to the product's activation record.
   *
   * Deliberately does NOT hide the tunnel, which has no dismiss at all
   * (criterion 1). Different surfaces, opposite rules.
   */
  checklistHidden: boolean;
  /** ⌘K command palette open state (not persisted). */
  cmdkOpen: boolean;

  setTheme: (t: Theme) => void;
  setThemeMode: (m: ThemeMode) => void;
  toggleTheme: () => void;
  setVariant: (v: Variant) => void;
  setOrgAccent: (accent: string | undefined) => void;
  /** A person picks a language with the switch. */
  setLang: (l: Lang) => void;
  /** The signed-in person's profile says this language. */
  setProfileLang: (l: Lang) => void;
  /** Forget the language picked here and follow the browser again. */
  followBrowserLang: () => void;
  toggleLang: () => void;
  setDensity: (d: Density) => void;
  cycleDensity: () => void;
  toggleSidebar: () => void;
  setChecklistHidden: (hidden: boolean) => void;
  setSidebarCollapsed: (v: boolean) => void;
  setCmdkOpen: (v: boolean) => void;
  toggleCmdk: () => void;
}

/** Reflect the theme/accent onto <html> so the CSS-variable token system swaps. */
function applyDom(theme: Theme, variant: Variant, lang: Lang) {
  if (typeof document === 'undefined') return;
  const root = document.documentElement;
  root.setAttribute('data-theme', theme);
  root.setAttribute('data-variant', variant);
  root.setAttribute('lang', lang);
  // Writing direction comes from the registry, never from a list of RTL codes
  // kept somewhere else. This is what makes `dir`-scoped CSS and the browser's
  // own bidi algorithm work the moment an RTL locale is enabled.
  root.setAttribute('dir', localeDirection(lang));
}

/** Reflect density onto <html> (drives --den-* tokens). Comfort clears the attr. */
function applyDensity(density: Density) {
  if (typeof document === 'undefined') return;
  const root = document.documentElement;
  if (density === 'comfort') root.removeAttribute('data-density');
  else root.setAttribute('data-density', density);
}

const DENSITY_CYCLE: Density[] = ['comfort', 'compact', 'spacious'];

/**
 * Where a language someone picked is kept, as `<source>:<language>`. Absent =
 * nobody picked one. A key of its own: older versions wrote the organization's
 * language under `locale`, so what is there says nothing about a choice (D-179).
 */
const LANG_CHOICE_KEY = 'openrisk-lang';

/**
 * `switch`: picked with the header switch, not in the profile yet.
 * `profile`: a copy of what the signed-in person's profile says. It goes when
 * the profile no longer says it, or when that person signs out.
 */
type LangSource = 'switch' | 'profile';
export interface LangChoice {
  source: LangSource;
  lang: Lang;
}

/** A language just picked whose words are still loading. It is recorded with them
 *  (#966), but it is already the choice for anyone who asks meanwhile. */
let pendingChoice: LangChoice | null = null;

/** The language picked for this device, or null when the browser decides. */
export function langChoice(): LangChoice | null {
  if (pendingChoice) return pendingChoice;
  try {
    const [source, stored] = (localStorage.getItem(LANG_CHOICE_KEY) ?? '').split(':');
    if (source !== 'switch' && source !== 'profile') return null;
    // An untrusted string, so it goes through the registry.
    const lang = resolveLocale(stored, null as unknown as Lang) as Lang | null;
    return lang ? { source, lang } : null;
  } catch {
    return null;
  }
}

/** Drop the previous person's language when a session ends. */
export function forgetProfileLang(): void {
  if (langChoice()?.source === 'profile') localStorage.removeItem(LANG_CHOICE_KEY);
}

/** Fired when someone picks a language in this tab, once it shows. */
export const LANG_PICKED_EVENT = 'openrisk:lang-picked';

/** The browser's preferred language among those offered, else the default (#1923). */
export function browserLang(): Lang {
  if (typeof navigator === 'undefined') return DEFAULT_LOCALE;
  return negotiateLocale(navigator.languages ?? navigator.language, DEFAULT_LOCALE);
}

/** What to open in: the choice made here, else the browser's language. */
function initialLang(): Lang {
  return langChoice()?.lang ?? browserLang();
}

/** The language most recently asked for, so a slow catalogue fetch cannot
 *  overwrite a choice made after it. */
let latestLangRequest: Lang | undefined;

/** True while syncFromStorage re-reads another tab's write (#1853). */
let syncingFromOtherTab = false;

/**
 * Whether the store change being notified right now came from another tab.
 * Store subscribers are called synchronously inside the re-read, so they can
 * tell a change this tab made from one it merely picked up — the tab that made
 * it has already acted on it (saved it to the profile, for one).
 */
export function isSyncingFromOtherTab(): boolean {
  return syncingFromOtherTab;
}

/**
 * Show the app in `lang`, and record who decided it: a person (`switch`), their
 * profile, or the `browser`. `keep` shows a language already recorded elsewhere.
 */
function switchLang(lang: Lang, by: LangSource | 'browser' | 'keep') {
  const apply = () => {
    try {
      if (by === 'switch' || by === 'profile')
        localStorage.setItem(LANG_CHOICE_KEY, `${by}:${lang}`);
    } catch {
      // Storage refused (private mode, quota): the language still changes here.
    }
    const { theme, variant } = useUIStore.getState();
    applyDom(theme, variant, lang);
    useUIStore.setState({ lang });
    // Keep any consumer listening on the legacy event in sync.
    window.dispatchEvent(new CustomEvent('locale-change', { detail: { locale: lang } }));
    if (by === 'switch') window.dispatchEvent(new Event(LANG_PICKED_EVENT));
  };
  latestLangRequest = lang;
  pendingChoice = null;
  if (by === 'browser') {
    // At once: were the words never to load, the old choice would reach the
    // next person to sign in here.
    try {
      localStorage.removeItem(LANG_CHOICE_KEY);
    } catch {
      // Storage refused: there is nothing recorded either.
    }
  }
  // A loaded language switches synchronously, as it always has.
  if (isCatalogLoaded(lang)) {
    apply();
    return;
  }
  // A lazy one switches once its words have arrived (#966), so the screen
  // never flips to a language it cannot yet print. If the fetch fails the
  // language stays as it was, and choosing it again retries. A second,
  // later choice wins over a slow first one.
  const pending = by === 'switch' || by === 'profile' ? { source: by, lang } : null;
  pendingChoice = pending;
  loadCatalog(lang).then(
    () => {
      if (pendingChoice === pending) pendingChoice = null;
      if (latestLangRequest === lang) apply();
    },
    () => {
      if (pendingChoice === pending) pendingChoice = null;
    },
  );
}

export const useUIStore = create<UIState>()(
  persist(
    (set, get) => ({
      theme: resolveTheme('system'),
      themeMode: 'system',
      variant: 'azure',
      lang: initialLang(),
      density: 'comfort',
      sidebarCollapsed: false,
      checklistHidden: false,
      cmdkOpen: false,

      // Choosing an explicit theme is also choosing to stop following the OS.
      setTheme: (theme) => get().setThemeMode(theme),

      setThemeMode: (themeMode) => {
        const theme = resolveTheme(themeMode);
        applyDom(theme, get().variant, get().lang);
        set({ theme, themeMode });
      },

      toggleTheme: () => {
        // Flipping the visible switch always shows the opposite theme. When that
        // opposite is what the OS asks for, the user is back where 'system' would
        // put them, so the mode goes back to 'system' instead of freezing an
        // explicit choice (#1853). Without this, one round trip on the switch
        // left the app pinned to a theme that no longer followed the OS, with
        // the profile page as the only way back.
        const theme: Theme = get().theme === 'dark' ? 'light' : 'dark';
        get().setThemeMode(theme === systemTheme() ? 'system' : theme);
      },
      setVariant: (variant) => {
        applyDom(get().theme, variant, get().lang);
        set({ variant });
      },
      setOrgAccent: (orgAccent) => set({ orgAccent }),
      // A registered-but-disabled locale (one with no catalogue yet) must never
      // become the active language, however it arrives — a stale localStorage
      // value, a deep link, or a switcher rendered from a stale build.
      setLang: (requested) => switchLang(resolveLocale(requested, get().lang), 'switch'),
      setProfileLang: (requested) => switchLang(resolveLocale(requested, get().lang), 'profile'),
      followBrowserLang: () => switchLang(browserLang(), 'browser'),
      /** Cycle through the languages actually offered, in registry order. */
      toggleLang: () => {
        const offered = ENABLED_LOCALES;
        const next = offered[(offered.indexOf(get().lang) + 1) % offered.length];
        get().setLang(next);
      },
      setDensity: (density) => {
        applyDensity(density);
        set({ density });
      },
      cycleDensity: () => {
        const next =
          DENSITY_CYCLE[(DENSITY_CYCLE.indexOf(get().density) + 1) % DENSITY_CYCLE.length];
        applyDensity(next);
        set({ density: next });
      },
      toggleSidebar: () => set({ sidebarCollapsed: !get().sidebarCollapsed }),
      setSidebarCollapsed: (sidebarCollapsed) => set({ sidebarCollapsed }),
      setChecklistHidden: (checklistHidden) => set({ checklistHidden }),
      setCmdkOpen: (cmdkOpen) => set({ cmdkOpen }),
      toggleCmdk: () => set({ cmdkOpen: !get().cmdkOpen }),
    }),
    {
      name: 'openrisk-ui',
      partialize: (s) => ({
        themeMode: s.themeMode,
        variant: s.variant,
        orgAccent: s.orgAccent,
        lang: s.lang,
        density: s.density,
        sidebarCollapsed: s.sidebarCollapsed,
        // Persisted, or closing the checklist would last until the next reload
        // and read as a bug rather than as a choice (#438 criterion 15).
        checklistHidden: s.checklistHidden,
      }),
      merge: (persisted, current) => {
        const merged: UIState = { ...current, ...(persisted as Partial<UIState>) };
        // Resolved here, not only in onRehydrateStorage, so subscribers notified
        // by the hydration itself already get the right theme. Re-resolve rather
        // than trust a stored value: under 'system' the OS may have changed.
        merged.theme = resolveTheme(merged.themeMode ?? 'system');
        // Another tab's language goes through setLang (syncFromStorage), which
        // waits for a lazy catalogue (#966). Taking it raw here would flip this
        // tab to a language it cannot print yet.
        if (syncingFromOtherTab) merged.lang = current.lang;
        // Nobody picked a language: the browser's wins over the one stored with
        // the rest of the state, which was only a default (#1923).
        else merged.lang = initialLang();
        return merged;
      },
      onRehydrateStorage: () => (state) => {
        // Once persisted prefs are loaded, reflect them onto <html>.
        if (state) {
          // Re-resolve rather than trusting a stored resolved value: under
          // 'system' the OS may have changed since the last visit.
          state.theme = resolveTheme(state.themeMode ?? 'system');
          applyDom(state.theme, state.variant, state.lang);
          applyDensity(state.density);
        }
      },
    },
  ),
);

// Apply immediately on module load for the very first paint (before rehydrate runs).
applyDom(useUIStore.getState().theme, useUIStore.getState().variant, useUIStore.getState().lang);
applyDensity(useUIStore.getState().density);

// Keep following the OS while the user is on 'system'. Without this the theme
// would only track the OS at load time, so a machine switching to dark at
// sunset would leave the app light until the next reload.
if (typeof window !== 'undefined' && window.matchMedia) {
  window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
    const { themeMode, variant, lang } = useUIStore.getState();
    if (themeMode !== 'system') return;
    const theme = systemTheme();
    applyDom(theme, variant, lang);
    useUIStore.setState({ theme });
  });
}

/**
 * Re-read the persisted preferences and reflect them onto <html> and the store.
 *
 * Every tab holds its own copy of the preferences in memory, and the persist
 * middleware writes the WHOLE copy back on any change — density, sidebar,
 * language. Without this, a tab left open with an older theme choice rewrote
 * that choice over the one made in another tab the next time it saved anything,
 * and the next page loaded showed whichever tab wrote last: the theme changed
 * from page to page (#1853).
 *
 * The re-read itself writes nothing (persist's hydration uses the raw setter),
 * so two tabs cannot bounce storage events between them. Note that rehydrate()
 * briefly resets persist.hasHydrated(); nothing gates on it today, and a future
 * gate must tolerate this re-run.
 */
export async function syncFromStorage(): Promise<void> {
  syncingFromOtherTab = true;
  try {
    // onRehydrateStorage reflects theme, variant and density onto <html>.
    await useUIStore.persist.rehydrate();
  } finally {
    syncingFromOtherTab = false;
  }
  // The language comes from the recorded choice, not from the other tab's whole
  // state, which may hold one that tab was only about to leave.
  const lang = initialLang();
  // Wins over a slower request made before it, even when it is on screen already;
  // but then nothing is written, or two tabs would answer each other forever.
  latestLangRequest = lang;
  if (lang !== useUIStore.getState().lang) switchLang(lang, 'keep');
}

if (typeof window !== 'undefined') {
  // The browser's language list changed while the app was open.
  window.addEventListener('languagechange', () => {
    if (langChoice() === null) useUIStore.getState().followBrowserLang();
  });
  window.addEventListener('storage', (e) => {
    // key === null is localStorage.clear() in another tab.
    if (e.key !== null && e.key !== 'openrisk-ui' && e.key !== LANG_CHOICE_KEY) return;
    void syncFromStorage();
  });
}
