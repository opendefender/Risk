// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';

/** Icons that decorate instead of saying what the feature does (#1947). */
const DECORATIVE = ['Atom', 'Bot', 'BrainCircuit', 'Brain', 'Rocket', 'Sparkles', 'Wand2', 'Zap'];

const SRC = join(process.cwd(), 'src');

function sources(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) return entry.name === '__tests__' ? [] : sources(path);
    return /\.tsx?$/.test(entry.name) ? [path] : [];
  });
}

describe('#1947: an icon says what it stands for', () => {
  it('uses no decorative icon and no emoji', () => {
    const wrong = sources(SRC).flatMap((path) => {
      const text = readFileSync(path, 'utf8');
      const names = [...text.matchAll(/import \{([^}]*)\} from 'lucide-react'/g)]
        .flatMap((m) => m[1].split(','))
        .map((n) => n.trim().split(' as ')[0]);
      const found = names.filter((n) => DECORATIVE.includes(n));
      if (/\p{Extended_Pictographic}/u.test(text.replace(/[©®™↔-⇿✓✔✕✖▶◀⚠ℹ]/gu, '')))
        found.push('emoji');
      return found.map((n) => `${path.slice(SRC.length + 1)}: ${n}`);
    });
    expect(wrong).toEqual([]);
  });

  it('gives every sidebar entry its own icon', () => {
    const nav = readFileSync(join(SRC, 'shared/navModel.ts'), 'utf8');
    const icons = [...nav.matchAll(/icon: ([A-Z]\w+)/g)].map((m) => m[1]);
    expect(icons.length).toBeGreaterThan(15);
    expect(icons).toHaveLength(new Set(icons).size);
  });
});
