// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { useLayoutEffect, useRef } from 'react';

/**
 * The mark of the page you are on. There is one for the whole menu, and it
 * travels to the next entry instead of going out here and lighting up there
 * (#1948). Written straight to the style: a change of page is all it follows.
 */
export function NavMarker({ activeKey }: { activeKey: string }) {
  const ref = useRef<HTMLDivElement>(null);

  useLayoutEffect(() => {
    const mark = ref.current;
    const nav = mark?.parentElement;
    if (!mark || !nav) return;
    const place = () => {
      const entry = nav.querySelector<HTMLElement>('a[data-nav-entry][aria-current="page"]');
      if (!entry) {
        mark.style.opacity = '0';
        return;
      }
      const first = mark.style.opacity !== '1';
      // Appears in place, then glides from one entry to the next.
      if (first) mark.style.transitionProperty = 'opacity';
      mark.style.transform = `translate3d(0, ${entry.offsetTop}px, 0)`;
      mark.style.left = `${entry.offsetLeft}px`;
      mark.style.width = `${entry.offsetWidth}px`;
      mark.style.height = `${entry.offsetHeight}px`;
      mark.style.opacity = '1';
      if (first) {
        void mark.offsetHeight;
        mark.style.transitionProperty = '';
      }
    };
    place();
    // The menu grows when permissions or counts arrive.
    if (typeof ResizeObserver === 'undefined') return;
    const observer = new ResizeObserver(place);
    for (const child of [nav, ...nav.children]) if (child !== mark) observer.observe(child);
    return () => observer.disconnect();
  }, [activeKey]);

  return (
    <div
      ref={ref}
      aria-hidden="true"
      data-testid="nav-marker"
      className="or-nav-marker pointer-events-none absolute top-0 left-0 rounded-[8px] bg-surface-3 opacity-0"
    >
      <span className="absolute top-[7px] bottom-[7px] -left-2.5 w-[2px] rounded-r-[2px] bg-accent" />
    </div>
  );
}
