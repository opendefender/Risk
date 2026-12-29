// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// True below Tailwind's `sm` breakpoint (640px), where a table wider than the
// screen would hide its columns behind a horizontal scroll (#1846). False where
// matchMedia does not exist (jsdom, SSR), so tests and the server render the table.

import { useEffect, useState } from 'react';

const NARROW_QUERY = '(max-width: 639.98px)';

function matches(): boolean {
  return typeof window !== 'undefined' && !!window.matchMedia?.(NARROW_QUERY)?.matches;
}

export function useNarrowViewport(): boolean {
  const [narrow, setNarrow] = useState(matches);
  useEffect(() => {
    if (typeof window === 'undefined' || !window.matchMedia) return;
    const query = window.matchMedia(NARROW_QUERY);
    if (!query) return;
    const onChange = () => setNarrow(query.matches);
    onChange();
    query.addEventListener?.('change', onChange);
    return () => query.removeEventListener?.('change', onChange);
  }, []);
  return narrow;
}
