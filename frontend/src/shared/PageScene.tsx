// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import {
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type CSSProperties,
  type ReactNode,
} from 'react';
import { activeNavKey, ALL_NAV_ITEMS } from './navModel';

/** Longest arrival: the last delay plus --dur-scene (index.css). */
const ARRIVAL_MS = 1000;
const LEAVE_MS = 320;
/** The iOS sheet curve, --ease-glide. */
const GLIDE = 'cubic-bezier(0.32, 0.72, 0, 1)';

const still = () =>
  typeof window.matchMedia !== 'function' ||
  window.matchMedia('(prefers-reduced-motion: reduce)').matches;

/** Where an address sits in the menu, top to bottom. */
const rank = (path: string) => {
  const key = activeNavKey(ALL_NAV_ITEMS, path, '');
  return ALL_NAV_ITEMS.findIndex((item) => item.key === key);
};

/** The way from one page to the other, in pixels of travel for the new one. */
export function travel(from: string | null, to: string): { x: number; y: number } {
  if (from === null || from === to) return { x: 0, y: 18 };
  const inside = (a: string, b: string) => a !== '/' && b.startsWith(`${a}/`);
  if (inside(from, to)) return { x: 72, y: 0 };
  if (inside(to, from)) return { x: -72, y: 0 };
  return { x: 0, y: rank(to) < rank(from) ? -44 : 44 };
}

let lastPath: string | null = null;

/**
 * One page on stage. Mount it with the path as key: the page that leaves lifts
 * away and fades over the one that arrives in reading order (`.or-scene`).
 *
 * React drops the old page at once, so its node goes back into the same place,
 * inert, for the length of its exit. It never holds up the new page: that one is
 * mounted and can be used from its first frame.
 */
export function PageScene({ path, children }: { path: string; children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null);
  const [move] = useState(() => travel(lastPath, path));

  useEffect(() => {
    const timer = window.setTimeout(
      () => ref.current?.removeAttribute('data-arriving'),
      ARRIVAL_MS,
    );
    return () => window.clearTimeout(timer);
  }, []);

  useLayoutEffect(() => {
    lastPath = path;
    return () => {
      // eslint-disable-next-line react-hooks/exhaustive-deps -- the node as it is when it leaves
      const node = ref.current;
      const stage = node?.parentElement;
      if (!node || !stage || typeof node.animate !== 'function' || still()) return;
      const out = travel(path, window.location.pathname);
      const scrolled = [node, ...node.querySelectorAll<HTMLElement>('*')]
        .filter((el) => el.scrollTop > 0)
        .map((el) => [el, el.scrollTop] as const);

      queueMicrotask(() => {
        if (node.isConnected || !stage.isConnected) return;
        node.inert = true;
        node.setAttribute('aria-hidden', 'true');
        node.dataset.leaving = '';
        node.classList.add('or-page-leaving');
        stage.append(node);
        scrolled.forEach(([el, top]) => (el.scrollTop = top));
        node
          .animate(
            [
              { opacity: 1, transform: 'none' },
              { opacity: 0, offset: 0.4 },
              {
                opacity: 0,
                transform: `translate3d(${-out.x / 2}px, ${-out.y / 2}px, 0) scale(0.985)`,
              },
            ],
            { duration: LEAVE_MS, easing: GLIDE, fill: 'forwards' },
          )
          .finished.finally(() => node.remove())
          .catch(() => {});
      });
    };
  }, [path]);

  return (
    <div
      ref={ref}
      data-arriving=""
      style={{ '--move-x': `${move.x}px`, '--move-y': `${move.y}px` } as CSSProperties}
      className="or-page flex h-full min-h-0 flex-1 flex-col"
    >
      {children}
    </div>
  );
}
