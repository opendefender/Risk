// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: Apache-2.0

/** The control last pressed: its centre and width. A dialog opens from there. */
let press: { x: number; y: number; width: number; at: number } | null = null;

const CONTROL = 'button, a, [role="button"], [role="menuitem"], tr';

if (typeof window !== 'undefined') {
  window.addEventListener(
    'pointerdown',
    (e) => {
      const control = e.target instanceof Element ? e.target.closest(CONTROL) : null;
      const box = control?.getBoundingClientRect();
      press = {
        x: box ? box.left + box.width / 2 : e.clientX,
        y: box ? box.top + box.height / 2 : e.clientY,
        width: box?.width ?? 0,
        at: performance.now(),
      };
    },
    { capture: true, passive: true },
  );
}

/** A dialog that opens later than this was not opened by that press. */
const RECENT_MS = 1500;
/** Never a dot, never so large that the zoom does not read. */
const MIN_SCALE = 0.12;
const MAX_SCALE = 0.6;

export interface PressOrigin {
  x: number;
  y: number;
  scale: number;
}

/** Where a panel this wide, centred in the window, starts from. Null without a press. */
export function pressOrigin(panelWidth: number): PressOrigin | null {
  if (!press || performance.now() - press.at > RECENT_MS) return null;
  const scale = panelWidth > 0 ? press.width / panelWidth : MIN_SCALE;
  return {
    x: press.x - window.innerWidth / 2,
    y: press.y - window.innerHeight / 2,
    scale: Math.max(MIN_SCALE, Math.min(MAX_SCALE, scale)),
  };
}
