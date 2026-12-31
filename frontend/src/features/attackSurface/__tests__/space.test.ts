// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Names and links on the topology's sky are drawn on a canvas, where no
// accessibility tool can measure them. This does, in both themes.

import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';

const css = readFileSync(resolve(__dirname, '../space.css'), 'utf8');
const vars = (block: string) =>
  Object.fromEntries([...block.matchAll(/(--[\w-]+):\s*(#[0-9a-f]{6})/g)].map((m) => [m[1], m[2]]));
const [night, day] = css.split(":root[data-theme='light']").map(vars);

const luminance = (hex: string) => {
  const [r, g, b] = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
};
const contrast = (a: string, b: string) => {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
};

describe.each([
  ['night', night],
  ['day', { ...night, ...day }],
])('the %s sky', (_, sky) => {
  const behind = ['--sky-1', '--sky-2', '--sky-3', '--surface-1'];

  it.each(['--fg-primary', '--fg-secondary', '--fg-muted'])('keeps %s readable', (text) => {
    for (const b of behind) expect(contrast(sky[text], sky[b])).toBeGreaterThanOrEqual(4.5);
  });

  it.each([
    '--graph-edge',
    '--graph-edge-active',
    '--graph-edge-needs',
    '--flow',
    '--flow-hit',
    '--flow-needs',
    '--critical',
    '--high',
    '--medium',
    '--low',
  ])('keeps %s visible', (line) => {
    for (const b of behind) expect(contrast(sky[line], sky[b])).toBeGreaterThanOrEqual(3);
  });
});
