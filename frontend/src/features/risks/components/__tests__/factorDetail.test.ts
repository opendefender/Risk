// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { factorDetail } from '../factorDetail';

describe('factorDetail', () => {
  it('has a French line for everything the engine writes', () => {
    const go = readFileSync(join(process.cwd(), '../backend/pkg/scoring/smart.go'), 'utf8');
    const body = go.slice(go.indexOf('func factorValue('), go.indexOf('func normaliseWeights('));
    const details = [...body.matchAll(/return [^\n"]+, (?:fmt\.Sprintf\()?"([^"]+)"/g)].map((m) =>
      m[1]
        .replace(/%\.1f/g, '2.5')
        .replace(/%(\.0f|d)/g, '3')
        .replace(/%%/g, '%'),
    );
    expect(details.length).toBeGreaterThanOrEqual(16);
    // EPSS and ALE read the same in both languages, apart from the spacing.
    const words = details.filter((d) => !/^ALE \d+ XAF$/.test(d));
    expect(words.filter((d) => factorDetail(d, 'fr') === d)).toEqual([]);
  });

  it('keeps the figures', () => {
    expect(factorDetail('4 open, worst CVSS 9.8', 'fr')).toBe('4 ouvertes, CVSS maximal 9,8');
    expect(factorDetail('1 past incident(s)', 'fr')).toBe('1 incident passé');
    expect(factorDetail('1 past incident(s)', 'en')).toBe('1 past incident');
    expect(factorDetail('3 past incident(s)', 'en')).toBe('3 past incidents');
  });
});
