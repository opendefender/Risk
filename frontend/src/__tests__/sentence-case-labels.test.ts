// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1333 — labels are written in sentence case. Small spaced capitals on section
// titles, table heads and badges were removed, and this keeps them out of every
// screen.

import { describe, it, expect } from 'vitest';
import { readdirSync, readFileSync } from 'node:fs';
import { dirname, join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';

const SRC = join(dirname(fileURLToPath(import.meta.url)), '..');

const SCANNED_DIRS = ['components', 'features', 'pages', 'shared'];

/** Comments blanked, so explaining the removed style does not trip the guard. */
const blank = (source: string) =>
  source
    .replace(/\/\*[\s\S]*?\*\//g, (m) => m.replace(/[^\n]/g, ' '))
    .replace(/(^|[^:])\/\/[^\n]*/g, '$1');

function sources(dir: string): string[] {
  return readdirSync(join(SRC, dir), { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) return entry.name === '__tests__' ? [] : sources(path);
    return /\.tsx?$/.test(entry.name) && !/\.test\./.test(entry.name) ? [path] : [];
  });
}

// Any variant prefix (`sm:`, `hover:`, `[&_th]:`) still applies the style.
const UPPERCASE_CLASS = /(?<![\w-])uppercase(?![\w-])/;
// Positive tracking only: `tracking-tight`, `-normal` and negative values are fine.
const SPACED_CLASS =
  /(?<![\w-])tracking-(?:wide|wider|widest|caps|eyebrow|\[(?!-|0(?:\.0+)?(?:em|px|rem)?\])[^\]]+\])/;

const hasBoth = (chunk: string) => UPPERCASE_CLASS.test(chunk) && SPACED_CLASS.test(chunk);

/** The text from `open` to its matching closer. */
function balanced(source: string, open: number): string {
  const opener = source[open];
  const closer = opener === '{' ? '}' : ')';
  let depth = 0;
  for (let i = open; i < source.length; i += 1) {
    if (source[i] === opener) depth += 1;
    else if (source[i] === closer && (depth -= 1) === 0) return source.slice(open, i + 1);
  }
  return source.slice(open);
}

/** The innermost `{ … }` around `index`. */
function enclosingObject(source: string, index: number): string {
  let depth = 0;
  for (let i = index; i >= 0; i -= 1) {
    if (source[i] === '}') depth += 1;
    else if (source[i] === '{') {
      if (depth === 0) return balanced(source, i);
      depth -= 1;
    }
  }
  return source;
}

const isPositive = (value: string) => {
  const v = value.trim().replace(/^['"`]|['"`]$/g, '');
  if (/^var\(--tracking-(caps|eyebrow)\)/.test(v)) return true;
  return parseFloat(v) > 0;
};

function findsSpacedCapitals(source: string): boolean {
  const code = blank(source);

  // One class string: a single line, or a whole className / cn() / template.
  if (code.split('\n').some(hasBoth)) return true;
  if ([...code.matchAll(/`[^`]*`/g)].some((m) => hasBoth(m[0]))) return true;
  for (const m of code.matchAll(/className=\{|\bcn\(/g)) {
    if (hasBoth(balanced(code, m.index + m[0].length - 1))) return true;
  }

  // Inline style object.
  for (const m of code.matchAll(/textTransform:\s*['"`]uppercase/g)) {
    const spacing = /letterSpacing:\s*([^,}\n]+)/.exec(enclosingObject(code, m.index));
    if (spacing?.[1] && isPositive(spacing[1])) return true;
  }

  // CSS rule.
  return [...code.matchAll(/\{[^{}]*\}/g)].some(([rule]) => {
    if (!/text-transform:\s*uppercase/.test(rule)) return false;
    const spacing = /letter-spacing:\s*([^;}]+)/.exec(rule);
    return Boolean(spacing?.[1] && isPositive(spacing[1]));
  });
}

describe('the spaced-capitals detector', () => {
  it.each([
    ['a class string', `<div className="text-xs uppercase tracking-wide" />`],
    ['an arbitrary value', `const label = 'uppercase tracking-[.04em]';`],
    ['a token', `<p className="tracking-caps font-medium uppercase" />`],
    ['a variant', `<p className="sm:uppercase md:tracking-wider" />`],
    ['a template literal', 'const c = `uppercase ${x}\n  tracking-widest`;'],
    ['a split cn() call', `cn('uppercase',\n  active && 'tracking-wide')`],
    ['an inline style', `style={{ textTransform: 'uppercase',\n letterSpacing: '0.06em' }}`],
    ['a CSS rule', `.x th {\n  text-transform: uppercase;\n  letter-spacing: 0.05em;\n}`],
  ])('catches %s', (_, source) => {
    expect(findsSpacedCapitals(source)).toBe(true);
  });

  it.each([
    ['capitals without tracking', `<span className="uppercase" />`],
    ['tracking without capitals', `<h1 className="tracking-wide" />`],
    ['negative tracking', `<h1 className="uppercase tracking-[-0.01em]" />`],
    ['two separate elements', `<a className="uppercase" />\n<b className="tracking-wide" />`],
    ['a comment', `// was uppercase tracking-wide\n/* uppercase tracking-caps */`],
    ['a word that contains it', `const toUppercase = 'tracking-wide';`],
  ])('leaves %s alone', (_, source) => {
    expect(findsSpacedCapitals(source)).toBe(false);
  });
});

describe('labels are in sentence case', () => {
  const files = [...SCANNED_DIRS.flatMap(sources), 'index.css'];

  it('scans every listed directory', () => {
    for (const dir of SCANNED_DIRS) {
      expect(files.filter((f) => f.startsWith(dir)).length, dir).toBeGreaterThan(0);
    }
  });

  it('has no spaced capitals', () => {
    const offenders = files
      .filter((f) => findsSpacedCapitals(readFileSync(join(SRC, f), 'utf8')))
      .map((f) => relative(SRC, join(SRC, f)));
    expect(offenders).toEqual([]);
  });
});

describe('hierarchy comes from size and colour, not from weight', () => {
  // The two marks that keep a heavier weight: the wordmark and an organisation's
  // initials. Neither is a heading or a button.
  const ALLOWED = ['shared/Logo.tsx', 'features/organization/OrgLogo.tsx'];

  it('uses no weight above 500 in a screen or shared component', () => {
    const heavy = SCANNED_DIRS.flatMap(sources).filter((f) =>
      /(?<![\w-])font-(?:semibold|bold|extrabold|black)(?![\w-])|fontWeight:\s*['"`]?[6-9]00/.test(
        blank(readFileSync(join(SRC, f), 'utf8')),
      ),
    );
    expect(heavy.sort()).toEqual([...ALLOWED].sort());
  });

  it('keeps the bold of titles on the titles of pages and dialogs', () => {
    const stray = SCANNED_DIRS.flatMap(sources).filter((f) =>
      blank(readFileSync(join(SRC, f), 'utf8'))
        .replace(/<h[12][^>]*>/g, '')
        .includes('font-title'),
    );
    expect(stray).toEqual([]);
  });

  it('draws no Sparkles icon in onboarding', () => {
    const files = sources('features/onboarding');
    expect(files.length).toBeGreaterThan(0);
    expect(files.filter((f) => readFileSync(join(SRC, f), 'utf8').includes('Sparkles'))).toEqual(
      [],
    );
  });
});
