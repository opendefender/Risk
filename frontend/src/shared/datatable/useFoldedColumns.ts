// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Which columns to leave out when the table is wider than its card (#1333).
// A table used to scroll sideways inside a box that scrolled down inside a page
// that scrolled too. It now keeps the columns that fit: the least important fold
// first, the caller is told which, and the reader can ask for all of them.

import { useCallback, useLayoutEffect, useState } from 'react';

/** Order in which columns fold: from the right, sparing those the caller marked. */
export function foldOrder<C extends { key: string; frozen?: boolean; hideable?: boolean }>(
  columns: C[],
  essential: readonly string[],
): string[] {
  const kept = (c: C, i: number) => i === 0 || c.frozen || c.hideable === false;
  const free = columns.filter((c, i) => !kept(c, i)).map((c) => c.key);
  return [
    ...free.filter((k) => !essential.includes(k)).reverse(),
    ...free.filter((k) => essential.includes(k)).reverse(),
  ];
}

interface Folding {
  /** What the count below was measured for; anything else starts over at 0. */
  key: string;
  count: number;
}

/**
 * Measures, then folds one more column until the table fits. The passes run
 * before paint, so no intermediate state shows. A new width, column set or page
 * of rows starts over, which is how folded columns come back.
 *
 * `contentKey` names the rows on screen. It is a string so that a caller cannot
 * hand over the rows themselves: an array of objects reads "[object Object]" and
 * two pages would look the same, leaving the second one cut off.
 */
export function useFoldedColumns(order: string[], contentKey: string, enabled: boolean) {
  const [box, setBox] = useState<HTMLDivElement | null>(null);
  const [width, setWidth] = useState(0);
  const [contentWidth, setContentWidth] = useState(0);
  const [folding, setFolding] = useState<Folding>({ key: '', count: 0 });

  const key = `${width}|${order.join()}|${contentKey}`;
  const count = enabled && folding.key === key ? folding.count : 0;

  useLayoutEffect(() => {
    if (!box || typeof ResizeObserver === 'undefined') return;
    const observer = new ResizeObserver(() => {
      setWidth(box.clientWidth);
      setContentWidth(box.scrollWidth);
    });
    observer.observe(box);
    // The content too: a late font or a cell that loads can widen the same rows.
    // It only ever folds more, so it cannot flip back and forth.
    if (box.firstElementChild) observer.observe(box.firstElementChild);
    return () => observer.disconnect();
  }, [box]);

  useLayoutEffect(() => {
    if (!enabled || !box || count >= order.length) return;
    // Reading the laid-out width is the point: nothing else knows whether it fits.
    // eslint-disable-next-line react-hooks/set-state-in-effect
    if (box.scrollWidth > box.clientWidth + 1) setFolding({ key, count: count + 1 });
  }, [enabled, box, count, order.length, key, contentWidth]);

  return {
    boxRef: useCallback((n: HTMLDivElement | null) => setBox(n), []),
    folded: order.slice(0, count),
  };
}
