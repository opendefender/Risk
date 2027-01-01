// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The CSV formula guard (#2023). The file is comma-separated, but the reader may
// not split it on commas: Excel with a French locale splits on ";", and some
// readers end a line on a bare CR.

import { describe, it, expect } from 'vitest';
import { buildCsv } from '../exportCsv';
import type { Column } from '../types';

type Cells = (string | number)[];

const columns = (n: number): Column<Cells>[] =>
  Array.from({ length: n }, (_, i) => ({
    key: `c${i}`,
    header: `c${i}`,
    render: () => null,
    exportValue: (r: Cells) => r[i],
  }));

/** The data line for `cells`, without the header. */
const line = (...cells: Cells) =>
  buildCsv([cells], columns(cells.length)).slice(
    columns(cells.length)
      .map((c) => c.key)
      .join().length + 1,
  );

/** A reader that splits on `separator`; a quote only counts at the start of a field. */
function read(text: string, separator: string): string[] {
  const fields: string[] = [];
  let i = 0;
  while (i <= text.length) {
    let field = '';
    if (text[i] === '"') {
      i++;
      while (i < text.length && !(text[i] === '"' && text[i + 1] !== '"')) {
        if (text[i] === '"') i++;
        field += text[i++];
      }
      i++;
    }
    while (i < text.length && text[i] !== separator && text[i] !== '\r' && text[i] !== '\n') {
      field += text[i++];
    }
    fields.push(field);
    i++;
  }
  return fields;
}

describe('CSV formula guard', () => {
  it('neutralises a formula after a bare carriage return, and quotes the cell', () => {
    expect(line('x\r=1+1')).toBe('"x\r\'=1+1"');
  });

  it('neutralises a formula after a semicolon', () => {
    expect(line('x;=1+1;y')).toBe('"x;\'=1+1;y"');
  });

  it('neutralises a formula that follows a separator and a quote', () => {
    // Once split on ";", the field `""=1+1` reads as `=1+1`.
    expect(line('a', 'x;"=1+1;y')).toBe('a,"x;\'""=1+1;y"');
  });

  it.each(['=', '+', '-', '@'])('leaves no cell starting with %s, whatever the separator', (c) => {
    const formula = `${c}cmd|' /C calc'!A0`;
    const payloads = [
      '',
      'x;',
      'x\r',
      'x\n',
      'x\r\n',
      'x\t',
      'x;"',
      'x;""',
      '"',
      'x\n"',
      'x;;',
    ].map((prefix) => `${prefix}${formula}`);
    for (const payload of payloads) {
      for (const text of [line(payload, 'z'), line('a', payload), line('a', payload, payload)]) {
        for (const separator of [',', ';', '\t']) {
          const cells = read(text, separator);
          expect(cells.filter((cell) => cell.startsWith(c))).toEqual([]);
        }
      }
    }
  });

  it('guards the header row too', () => {
    const cols: Column<Cells>[] = [{ ...columns(1)[0], header: 'x;=1+1' }];
    expect(buildCsv([], cols)).toBe('"x;\'=1+1"');
  });
});

describe('what the guard leaves alone', () => {
  it.each([
    'Panne du SI - site de Lyon',
    'a = b',
    'contact@example.com',
    '3 + 4',
    "l'accès; puis le reste",
    '2027-01-01',
  ])('keeps the text of %j', (text) => {
    expect(read(line('a', text), ',')).toEqual(['a', text]);
  });

  it('keeps a negative number a number', () => {
    expect(line('a', -5, '-1.5')).toBe('a,-5,-1.5');
    expect(line('a', '-1,5')).toBe('a,"-1,5"');
  });

  it('guards a negative number in the first column', () => {
    // Split on ";", the whole line is one field: `-5,2+cmd|…` would be a formula.
    expect(line(-5, "2+cmd|' /C calc'!A0")).toBe("'-5,2+cmd|' /C calc'!A0");
  });

  it('guards what only looks like a negative number', () => {
    expect(line('a', '-5+1')).toBe("a,'-5+1");
    expect(line('a', '-5\n')).toBe('a,"\'-5\n"');
  });
});
