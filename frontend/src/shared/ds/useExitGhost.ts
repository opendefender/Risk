// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: Apache-2.0

import { useEffect, useLayoutEffect, useRef, type RefObject } from 'react';

/**
 * Lets an overlay leave with its exit transition when its parent removes it.
 *
 * `useExitTimer` covers `<Modal open={open}>`. Most call sites write
 * `{open && <Modal open />}` instead: React drops the element at once and the
 * exit never plays (#1948). Here the removed node goes back into the page,
 * inert and hidden from assistive technology, plays its closed state, then
 * leaves. The dialog is already closed for the user: focus, scroll lock and
 * Escape are released before this runs.
 *
 * Under reduced motion there is no transition to wait for, so the node leaves
 * at once. A runtime without the Web Animations API (jsdom) skips it.
 */
export function useExitGhost(rootRef: RefObject<HTMLElement | null>, open: boolean) {
  const openRef = useRef(open);
  useEffect(() => {
    openRef.current = open;
  });

  useLayoutEffect(() => {
    return () => {
      // eslint-disable-next-line react-hooks/exhaustive-deps -- the node as it is when it leaves
      const node = rootRef.current;
      if (!node || !openRef.current || typeof node.getAnimations !== 'function') return;
      // Taking a node out of the page resets its scroll; the ghost must not jump.
      const scrolled = [...node.querySelectorAll<HTMLElement>('*')]
        .filter((el) => el.scrollTop > 0)
        .map((el) => [el, el.scrollTop] as const);

      queueMicrotask(() => {
        // Still there: the effect was replayed (StrictMode), nothing is leaving.
        if (node.isConnected) return;
        node.inert = true;
        node.setAttribute('aria-hidden', 'true');
        node.removeAttribute('id');
        node.removeAttribute('data-testid');
        // Keeps entrances from replaying on the node as it comes back (index.css).
        node.dataset.leaving = '';
        document.body.append(node);
        scrolled.forEach(([el, top]) => (el.scrollTop = top));
        // Commit the open state, so the closed one has something to leave from.
        void node.offsetHeight;
        for (const el of [node, ...node.querySelectorAll<HTMLElement>('[data-state="open"]')]) {
          el.dataset.state = 'closed';
        }
        const running = node.getAnimations({ subtree: true }).filter(hasEnd);
        void Promise.allSettled(running.map((a) => a.finished)).then(() => node.remove());
      });
    };
  }, [rootRef]);
}

/** A spinner turns for ever; waiting for it would leave the ghost on screen. */
function hasEnd(animation: Animation): boolean {
  return animation.effect?.getComputedTiming().iterations !== Infinity;
}
