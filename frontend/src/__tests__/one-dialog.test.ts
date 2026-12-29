// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { readFileSync, readdirSync } from 'node:fs';
import { join, relative } from 'node:path';
import { describe, expect, it } from 'vitest';

/*
 * #1948: dialogs had four radii, four title sizes and two backgrounds, and ten
 * of them ignored Escape, because each file built its own. The shared Modal,
 * AlertDialog and Drawer carry all of that. This test keeps it so.
 */

const SRC = join(process.cwd(), 'src');

/** Full-screen layers that are not a create, edit or delete dialog. */
const ALLOWED = new Set([
  'shared/ds/Modal.tsx',
  'shared/ds/Drawer.tsx',
  // Shell: the mobile menu's scrim, the notification panel, search, shortcuts, the tour.
  'components/layout/Sidebar.tsx',
  'components/layout/NotifPanel.tsx',
  'components/layout/CommandPalette.tsx',
  'shared/ShortcutsOverlay.tsx',
  'features/onboarding/ProductTour.tsx',
  // Its header holds tabs and actions; it uses the shared layer (focus, Escape, exit).
  'features/risks/RiskDrawer.tsx',
  // An invisible click-away layer under a small menu.
  'features/mitigations/MitigationsBoard.tsx',
]);

function files(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((e) => {
    if (e.name === '__tests__') return [];
    const path = join(dir, e.name);
    if (e.isDirectory()) return files(path);
    return /\.tsx?$/.test(e.name) ? [path] : [];
  });
}

const sources = files(SRC).map((path) => ({
  name: relative(SRC, path),
  text: readFileSync(path, 'utf8'),
}));

describe('one dialog for the whole product', () => {
  it('builds no full-screen dialog outside the shared components', () => {
    const handmade = sources
      .filter((s) => /fixed inset-0/.test(s.text) && !ALLOWED.has(s.name))
      .map((s) => s.name);
    expect(handmade).toEqual([]);
  });

  it("never asks through the browser's own box", () => {
    const native = sources
      .filter((s) => /\bwindow\.(confirm|prompt|alert)\(|\bif \(!confirm\(/.test(s.text))
      .map((s) => s.name);
    expect(native).toEqual([]);
  });
});
