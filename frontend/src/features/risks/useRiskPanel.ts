// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Which risk the register's panel shows, and on which tab. The address is the
// only source: /risks?focus=<id>&tab=<name> (#1966). So a reload reopens the same
// risk on the same tab, a copied address shows what the sender saw, and Back
// closes the panel and stays on the register.
//
// Opening adds a history entry; changing tab rewrites it. Closing goes back over
// the entry that opening added, so Back does not then have to be pressed twice.
// After a link from elsewhere there is no such entry: the params are removed.

import { useCallback, useEffect, useMemo, useRef } from 'react';
import { useLocation, useNavigate, useSearchParams } from 'react-router';
import { resolveDrawerTarget, type DrawerTab, type DrawerTarget } from './riskDrawerTarget';

const OPENED_HERE = 'riskPanel';

function openedHere(state: unknown): boolean {
  return typeof state === 'object' && state !== null && OPENED_HERE in state;
}

export function useRiskPanel(): {
  openId: string | null;
  /** The tab, and maybe the section, the address names. Stable while it does not change. */
  target: DrawerTarget;
  open: (id: string) => void;
  setTab: (tab: DrawerTab | 'lifecycle') => void;
  close: () => void;
} {
  const [params, setParams] = useSearchParams();
  const navigate = useNavigate();
  const { state, key } = useLocation();
  // Going back takes a moment. A second close before it lands would go back
  // twice and leave the register.
  const goingBack = useRef(false);
  useEffect(() => {
    goingBack.current = false;
  }, [key]);

  const open = useCallback(
    (id: string) =>
      setParams(
        (prev) => {
          const next = new URLSearchParams(prev);
          next.set('focus', id);
          next.delete('tab');
          return next;
        },
        { state: { [OPENED_HERE]: true } },
      ),
    [setParams],
  );

  const setTab = useCallback(
    (tab: DrawerTab | 'lifecycle') =>
      setParams(
        (prev) => {
          const next = new URLSearchParams(prev);
          if (tab === 'overview') next.delete('tab');
          else next.set('tab', tab);
          return next;
        },
        { replace: true, state },
      ),
    [setParams, state],
  );

  const close = useCallback(() => {
    if (goingBack.current) return;
    if (openedHere(state)) {
      goingBack.current = true;
      navigate(-1);
      return;
    }
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev);
        next.delete('focus');
        next.delete('tab');
        return next;
      },
      { replace: true },
    );
  }, [navigate, setParams, state]);

  const named = params.get('tab');
  const target = useMemo(() => resolveDrawerTarget(named), [named]);

  return {
    openId: params.get('focus') || null,
    target,
    open,
    setTab,
    close,
  };
}
