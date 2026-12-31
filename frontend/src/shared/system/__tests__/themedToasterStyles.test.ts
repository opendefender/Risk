// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The toast rules were written once, then dropped from index.css without any
// test noticing: the class names stayed on the toasts and styled nothing.

import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';

const read = (path: string) => readFileSync(resolve(process.cwd(), path), 'utf8');

describe('toast styles', () => {
  it('defines a rule for every class ThemedToaster puts on a toast', () => {
    const names = [...read('src/shared/system/ThemedToaster.tsx').matchAll(/'(or-toast[a-z-]*)'/g)];
    expect(names.map((m) => m[1])).toContain('or-toast');

    const css = read('src/index.css').replace(/\/\*[\s\S]*?\*\//g, '');
    for (const [, name] of names) {
      expect(css, `.${name} has no rule in index.css`).toMatch(
        new RegExp(`\\.${name}(?![\\w-])[^{}]*\\{`),
      );
    }
  });

  it('paints the toast with the product surface, not the library default', () => {
    const css = read('src/index.css').replace(/\/\*[\s\S]*?\*\//g, '');
    const surface = css.match(/\[data-styled='true'\](?:\.or-toast)+\s*\{([^}]*)\}/);
    expect(surface?.[1]).toContain('background: var(--bg-elevated)');
    expect(surface?.[1]).toContain('font-family: var(--font-sans)');
  });
});
