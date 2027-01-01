// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

/**
 * Exports wait for a confirmed address (#1869). The server refuses the ones it
 * produces; the CSV and image files built here from rows already on screen never
 * ask it, so they ask this. It keeps the product consistent; it is not a
 * protection for data the account can read.
 *
 * Wired in main.tsx. Unwired (tests), or while the state is unknown, it allows.
 */
interface ExportGate {
  blocked: () => boolean;
  explain: () => void;
}

let gate: ExportGate | null = null;

export function setExportGate(next: ExportGate | null): void {
  gate = next;
}

/** Whether to go on with an export. When not, the reader has been told why. */
export function mayExport(): boolean {
  if (!gate?.blocked()) return true;
  gate.explain();
  return false;
}
