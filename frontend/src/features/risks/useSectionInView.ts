// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Brings a section of a drawer tab to the top of the panel and keeps it there
// while the sections above it finish loading (#1967). Those load on their own, so
// a single scroll on open would aim at a place that moves a moment later. The
// first scroll, key press or click by the reader ends it: from then on the
// position is theirs.

import { useEffect, type RefObject } from 'react';

const READER_EVENTS = ['wheel', 'touchstart', 'pointerdown', 'keydown'] as const;

export function useSectionInView(
  contentRef: RefObject<HTMLElement | null>,
  /** A new object per request, so asking twice for a section scrolls twice. */
  target: { id: string } | null,
) {
  useEffect(() => {
    const content = contentRef.current;
    const scroller = content?.parentElement;
    if (!content || !scroller || !target) return;

    const align = () => {
      const section = document.getElementById(target.id);
      if (!section) return;
      const offset = section.getBoundingClientRect().top - scroller.getBoundingClientRect().top;
      scroller.scrollTo?.({ top: scroller.scrollTop + offset, behavior: 'instant' });
    };
    align();

    const observer = new ResizeObserver(align);
    observer.observe(content);
    const release = () => {
      observer.disconnect();
      READER_EVENTS.forEach((e) => document.removeEventListener(e, release, true));
    };
    READER_EVENTS.forEach((e) =>
      document.addEventListener(e, release, { capture: true, passive: true }),
    );
    return release;
  }, [contentRef, target]);
}
