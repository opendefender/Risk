// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The theme change, drawn the way opendefender.app draws it (#1333): the new
// theme opens as a circle from the control that asked for it. The motion itself
// is in index.css, under `html.vt-theme`.

import { flushSync } from 'react-dom';

let current: ViewTransition | null = null;

/**
 * Runs a theme change inside a View Transition.
 *
 * `origin` is the pressed control; without one (keyboard shortcut, command
 * palette) the circle opens from the top right corner, where the theme button
 * is. The change is applied plainly when the browser has no View Transitions
 * and under reduced motion.
 */
export function changeTheme(update: () => void, origin?: Element | null): void {
  const supported =
    typeof document.startViewTransition === 'function' &&
    !window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  if (!supported) {
    update();
    return;
  }

  const root = document.documentElement;
  const box = origin?.getBoundingClientRect();
  const x = box ? box.left + box.width / 2 : window.innerWidth;
  const y = box ? box.top + box.height / 2 : 0;
  // Far enough to reach the farthest corner of the window.
  const radius = Math.hypot(
    Math.max(x, window.innerWidth - x),
    Math.max(y, window.innerHeight - y),
  );
  root.style.setProperty('--vt-x', `${x}px`);
  root.style.setProperty('--vt-y', `${y}px`);
  root.style.setProperty('--vt-r', `${radius}px`);
  root.classList.add('vt-theme');

  const transition = document.startViewTransition(() => flushSync(update));
  current = transition;
  // A second press skips the first transition. Its `ready` then rejects, which
  // is expected, and it must not take the class away from the one now running.
  transition.ready.catch(() => undefined);
  void transition.finished.finally(() => {
    if (current !== transition) return;
    current = null;
    root.classList.remove('vt-theme');
  });
}
