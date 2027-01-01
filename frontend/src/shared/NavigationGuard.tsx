// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { useContext, useLayoutEffect, useMemo, useRef, type ReactNode } from 'react';
import {
  UNSAFE_NavigationContext as NavigationContext,
  useLocation,
  type Navigator,
} from 'react-router';
import { armedGuard } from './unsavedGuards';

/** React Router numbers the history entries it writes. */
const entryIndex = (): number | null =>
  (window.history.state as { idx?: number } | null)?.idx ?? null;

const address = () => window.location.pathname + window.location.search;

/**
 * Holds back a page change while a form has unsaved work, and lets that form ask
 * (#833). Mounted once, just inside BrowserRouter, around the routes.
 *
 * React Router has `useBlocker` for this, but only with its data router, which
 * adds 23 KB to the first load and breaks the 180 KB budget. This does the same
 * with the router we have: links and `navigate` go through the navigator, the
 * browser's back and forward buttons through `popstate`.
 */
export function NavigationGuard({ children }: { children: ReactNode }) {
  const context = useContext(NavigationContext);
  const { navigator } = context;
  const location = useLocation();

  const guarded = useMemo<Navigator>(() => {
    const unlessUnsaved =
      (move: Navigator['push']): Navigator['push'] =>
      (to, state, options) => {
        const go = () => move(to, state, options);
        const target = new URL(navigator.createHref(to), window.location.href);
        const guard = armedGuard();
        if (guard && target.pathname + target.search !== address()) guard.ask(go, () => {});
        else go();
      };
    return {
      createHref: (to) => navigator.createHref(to),
      go: (delta) => navigator.go(delta),
      push: unlessUnsaved((...args) => navigator.push(...args)),
      replace: unlessUnsaved((...args) => navigator.replace(...args)),
    };
  }, [navigator]);

  // Where the reader is, as the browser will have moved on when it tells us.
  const here = useRef({ index: entryIndex(), address: address() });
  useLayoutEffect(() => {
    here.current = { index: entryIndex(), address: address() };
  }, [location]);

  useLayoutEffect(() => {
    // The moves we ask the browser for ourselves: back to the form, then, if the
    // reader agrees, the one they had asked for.
    let backOnForm: (() => void) | null = null;
    let leaving = false;
    const onPop = (e: PopStateEvent) => {
      if (backOnForm) {
        e.stopImmediatePropagation();
        const ask = backOnForm;
        backOnForm = null;
        ask();
        return;
      }
      if (leaving) {
        leaving = false;
        return;
      }
      const from = here.current;
      const to = entryIndex();
      const guard = armedGuard();
      // An entry the router did not write has no number: there is no way back to
      // the form from it, so it goes through.
      if (!guard || from.index === null || to === null) return;
      if (address() === from.address) return;
      const delta = to - from.index;
      if (delta === 0) return;
      e.stopImmediatePropagation();
      const leave = () => {
        leaving = true;
        window.history.go(delta);
      };
      // Asked only once the address is the form's again.
      backOnForm = () => guard.ask(leave, () => {});
      window.history.go(-delta);
    };
    // Registered before the router's own listener: effects run from the inside out.
    window.addEventListener('popstate', onPop);
    return () => window.removeEventListener('popstate', onPop);
  }, []);

  const value = useMemo(() => ({ ...context, navigator: guarded }), [context, guarded]);
  return <NavigationContext.Provider value={value}>{children}</NavigationContext.Provider>;
}
