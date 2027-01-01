// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';

const read = (file: string) => readFileSync(resolve(__dirname, '../..', file), 'utf8');

/** Lists and pickers searched in the browser (#2035). */
const SEARCHES = [
  'features/settings/ApiTokensPanel.tsx',
  'features/mitigations/MitigationsBoard.tsx',
  'features/assets/InventoryPage.tsx',
  'features/tprm/QuestionnaireTemplatesPage.tsx',
  'features/incidents/IncidentsScreen.tsx',
  'features/incidents/DeclareIncidentModal.tsx',
  'features/incidents/IncidentLinksSection.tsx',
  'features/incidents/linkSources.ts',
  'shared/people/PersonInput.tsx',
];

describe('searches ignore accents (#2035)', () => {
  it.each(SEARCHES)('%s matches with the shared helper', (file) => {
    const source = read(file);
    expect(source).toMatch(/matchesText\(/);
    expect(source).not.toMatch(/toLowerCase\(\)\s*\.includes\(/);
  });
});

// jsdom does not lay out: the distance is measured in a browser. What can break
// silently is the mark the style looks for.
describe('messages keep off the pinned buttons (#2035)', () => {
  it.each([
    ['shared/ds/Drawer.tsx', 'edge'],
    ['shared/ds/Modal.tsx', 'window'],
    ['features/risks/RiskDrawer.tsx', 'edge'],
  ])('%s marks its footer', (file, where) => {
    expect(read(file)).toContain(`data-pinned-footer="${where}"`);
  });

  it('the style raises the messages for both marks', () => {
    const css = read('index.css');
    expect(css).toContain(":root:has([data-pinned-footer='edge']) [data-sonner-toaster]");
    expect(css).toContain(':root:has([data-pinned-footer]) [data-sonner-toaster]');
  });
});
