// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// One French word for one thing (#1976): what the API calls a mitigation is a
// « plan de traitement ». « Mitigation » and « plan d'atténuation » were used for
// it too, on neighbouring screens.
//
// « Atténuer » and « Atténué » stay: they name one of the four treatment choices
// and the status it leads to, not the plan.

import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join, relative } from 'node:path';
import { describe, expect, it } from 'vitest';
import fr from '../locales/fr.json';
import { translate } from '../i18n/translate';

const SRC = join(process.cwd(), 'src');
const OLD = /mitigations?\b|atténuation|\bmitigée?s?\b/i;

function values(node: unknown, path = ''): [string, string][] {
  if (typeof node === 'string') return [[path, node]];
  if (typeof node !== 'object' || node === null) return [];
  return Object.entries(node).flatMap(([k, v]) => values(v, path ? `${path}.${k}` : k));
}

function files(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) return name === '__tests__' ? [] : files(path);
    return /\.tsx?$/.test(name) && !name.includes('.generated.') ? [path] : [];
  });
}

/** The French half of `tr('…', '…')` and `lang === 'fr' ? '…' : '…'`. */
const FRENCH = [
  /\btr\(\s*(?:'((?:[^'\\]|\\.)*)'|"((?:[^"\\]|\\.)*)"|`((?:[^`\\]|\\.)*)`)/g,
  /lang === 'fr'\s*\?\s*(?:'((?:[^'\\]|\\.)*)'|"((?:[^"\\]|\\.)*)"|`((?:[^`\\]|\\.)*)`)/g,
  /\bfr:\s*(?:'((?:[^'\\]|\\.)*)'|"((?:[^"\\]|\\.)*)"|`((?:[^`\\]|\\.)*)`)/g,
];
// `${res.mitigations_created}` is code, not words.
const words = (s: string) => s.replace(/\$\{[^}]*\}/g, '');

describe('French says « plan de traitement »', () => {
  it('in the catalogue', () => {
    expect(values(fr).filter(([, v]) => OLD.test(v))).toEqual([]);
  });

  it('in the text still written in components', () => {
    const found = files(SRC).flatMap((file) => {
      const source = readFileSync(file, 'utf8');
      return FRENCH.flatMap((re) => [...source.matchAll(re)])
        .map((m) => words(m[1] ?? m[2] ?? m[3] ?? ''))
        .filter((s) => OLD.test(s))
        .map((s) => `${relative(SRC, file)}: ${s}`);
    });
    expect(found).toEqual([]);
  });

  it('in the shared strings', () => {
    const source = readFileSync(join(SRC, 'shared/uiStrings.ts'), 'utf8');
    const french = [
      ...source
        .slice(0, source.indexOf('const en: typeof fr'))
        .matchAll(/:\s*'((?:[^'\\]|\\.)*)'/g),
    ].map((m) => m[1]);
    expect(french.length).toBeGreaterThan(50);
    expect(french.filter((s) => OLD.test(s))).toEqual([]);
  });

  it('keeps the treatment choice « Atténué »', () => {
    expect(translate({ fr }, 'fr', 'riskRegister.status.mitigated')).toBe('Atténué');
  });
});
