// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Every label the server can send to the record panel has its French (#1989).
// The list is read from the Go sources, so a label added there fails here.

import { readFileSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { FRENCH, serverLabel } from '../serverLabels';

const DIR = join(process.cwd(), '../backend/internal/application/entity');

const PATTERNS = [
  /Label:\s*"([^"]+)"/g,
  /label, tone = "([^"]+)"/g,
  /\bfield\("[^"]+", "([^"]+)"/g,
  /\bgroup\("[^"]+", "([^"]+)"/g,
  /unavailableScore\("[^"]+", "([^"]+)", "([^"]+)"/g,
  /Basis:\s*"([^"]+)",/g,
  /return "(Yes|No)"/g,
];

function serverTexts(): string[] {
  const out = new Set<string>();
  for (const file of readdirSync(DIR)) {
    if (!/^(chips|registry|resolver_\w+)\.go$/.test(file) || file.endsWith('_test.go')) continue;
    const source = readFileSync(join(DIR, file), 'utf8');
    for (const pattern of PATTERNS) {
      for (const m of source.matchAll(pattern)) m.slice(1).forEach((text) => out.add(text));
    }
  }
  return [...out];
}

describe('record panel labels', () => {
  const texts = serverTexts();

  it('reads the labels from the Go sources', () => {
    expect(texts.length).toBeGreaterThan(100);
    expect(texts).toEqual(expect.arrayContaining(['Edit', 'Owner', 'Open', 'Risks']));
  });

  it('has a French text for each of them', () => {
    expect(texts.filter((text) => !(text in FRENCH))).toEqual([]);
  });

  it('shows the server text in English, and an unknown one as it came', () => {
    expect(serverLabel('Edit', 'en')).toBe('Edit');
    expect(serverLabel('Edit', 'fr')).toBe('Modifier');
    expect(serverLabel('Prolonger', 'fr')).toBe('Prolonger');
    expect(serverLabel('Risk-based prioritisation (P1)', 'fr')).toBe(
      'Priorité selon le risque (P1)',
    );
  });

  it('agrees in gender with the kind of record', () => {
    expect(serverLabel('High', 'fr')).toBe('Élevé');
    expect(serverLabel('High', 'fr', true)).toBe('Élevée');
    expect(serverLabel('Open', 'fr', true)).toBe('Ouverte');
  });
});
