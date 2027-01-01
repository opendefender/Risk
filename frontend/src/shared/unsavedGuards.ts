// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

/** How a guarded form answers a page change. */
export interface UnsavedGuard {
  armed: () => boolean;
  /** Asks the question, then calls one of the two. */
  ask: (leave: () => void, stay: () => void) => void;
}

/*
 * The forms now on screen, oldest first (#833). A page can hold several: they
 * register here, and NavigationGuard asks the one on top.
 */
const guards: UnsavedGuard[] = [];

export function registerGuard(guard: UnsavedGuard): () => void {
  guards.push(guard);
  return () => {
    guards.splice(guards.indexOf(guard), 1);
  };
}

/** The form on top among those that hold unsaved work. */
export const armedGuard = (): UnsavedGuard | undefined => guards.filter((g) => g.armed()).at(-1);
