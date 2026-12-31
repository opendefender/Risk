// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The em-dash guard (#1920). If it fails on your branch, rewrite the sentence:
// docs/COPY_GUIDE.md says when a dash may stay and how to record it.

import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { ALLOWLIST } from './emDashAllowlist';
import {
  audit,
  mayContainDash,
  scanCatalog,
  scanSource,
  scanTree,
  type AllowEntry,
} from './emDashScanner';

const violationsOf = (code: string, file = 'features/x/X.tsx') =>
  audit(scanSource(file, code), []).violations.map((f) => f.text);

describe('em dashes in visible text', () => {
  const { violations, stale } = audit(scanTree(join(process.cwd(), 'src')), ALLOWLIST);

  it('are all missing-value placeholders or allowlisted', () => {
    expect(
      violations.map((f) => `${f.where}: ${JSON.stringify(f.text)}`),
      'Rewrite these strings, or add them to emDashAllowlist.ts (see docs/COPY_GUIDE.md)',
    ).toEqual([]);
  });

  it('have no allowlist entry that matches nothing', () => {
    expect(
      stale.map((a) => `${a.where}: ${JSON.stringify(a.text)}`),
      'These entries of emDashAllowlist.ts match no string, or fewer than `times`: update them',
    ).toEqual([]);
  });

  it('are allowlisted with a written reason, once each', () => {
    expect(ALLOWLIST.filter((a) => !a.reason.trim())).toEqual([]);
    const ids = ALLOWLIST.map((a) => `${a.where}: ${a.text}`);
    expect(ids.filter((id, i) => ids.indexOf(id) !== i)).toEqual([]);
  });
});

describe('the em-dash scanner', () => {
  it('catches a string literal, escaped or not', () => {
    expect(violationsOf("const a = 'Saved — reload';")).toEqual(['Saved — reload']);
    expect(violationsOf("const a = 'Saved \\u2014 reload';")).toEqual(['Saved — reload']);
    expect(violationsOf('const a = <p title="Saved &mdash; reload" />;')).toEqual([
      'Saved — reload',
    ]);
  });

  it('catches a template literal, with or without substitutions', () => {
    expect(violationsOf('const a = `Saved — reload`;')).toEqual(['Saved — reload']);
    expect(violationsOf('const a = `${n} saved — reload`;')).toEqual(['${n} saved — reload']);
  });

  it('catches JSX text, including a dash that joins two expressions', () => {
    expect(violationsOf('const a = <p>\n  Saved —\n  reload\n</p>;')).toEqual(['Saved — reload']);
    expect(violationsOf('const a = <p>{x} — {y}</p>;')).toEqual([' — ']);
    expect(violationsOf("const a = <p>{x}{' — '}{y}</p>;")).toEqual([' — ']);
    expect(violationsOf('const a = <p>Saved &#8212; reload</p>;')).toEqual(['Saved — reload']);
  });

  it('catches a bare dash that joins two pieces of text', () => {
    const joined = [
      "const a = <p>{x}{' '}—{' '}{y}</p>;",
      'const a = <p>\n  {x}\n  —\n  {y}\n</p>;',
      "const a = <p>{x}{'—'}{y}</p>;",
      "const a = x + ' ' + '—' + ' ' + y;",
      "const a = [x, '—', y].join(' ');",
    ];
    for (const code of joined) expect(violationsOf(code), code).toEqual(['—']);
  });

  it('never skips a file that can show a dash, however it is written', () => {
    for (const dash of [
      '—',
      '\\u2014',
      '\\u{2014}',
      '\\u{002014}',
      '&mdash;',
      '&#8212;',
      '&#x2014;',
    ]) {
      expect(mayContainDash(`const a = 'Saved ${dash} reload';`), dash).toBe(true);
    }
    expect(violationsOf("const a = 'Saved \\u{2014} reload';")).toEqual(['Saved — reload']);
  });

  it('catches a catalogue value, plural forms included, and names its key', () => {
    const found = scanCatalog('locales/en.json', {
      a: { saved: 'Saved — reload', items: { one: 'One item', other: '{count} items — more' } },
    });
    expect(audit(found, []).violations.map((f) => f.where)).toEqual([
      'locales/en.json#a.saved',
      'locales/en.json#a.items.other',
    ]);
  });

  it('ignores comments', () => {
    const code = [
      '// line — comment',
      '/* block — comment */',
      "const url = 'https://example.org'; // trailing — comment",
      'const a = <p>{/* JSX — comment */}ok</p>;',
    ].join('\n');
    expect(scanSource('features/x/X.tsx', code)).toEqual([]);
  });

  it('exempts a bare placeholder only', () => {
    const code = "const a = ['—', x]; const b = <td>—</td>; const c = `${x ?? '—'}`;";
    expect(violationsOf(code)).toEqual([]);
    expect(violationsOf("const a = '— Select —';")).toEqual(['— Select —']);
  });

  it('flags a stale entry and an entry whose text is only close', () => {
    const found = scanSource('features/x/X.tsx', "const a = 'History — {name}';");
    const entry: AllowEntry = { where: 'features/x/X.tsx', text: 'History — {n}', reason: 'why' };
    expect(audit(found, [entry]).stale).toEqual([entry]);
    expect(audit(found, [entry]).violations).toEqual(found);
  });

  it('counts occurrences: a second identical dash fails, a missing one is stale', () => {
    const entry: AllowEntry = { where: 'features/x/X.tsx', text: ' — ', reason: 'why' };
    const once = scanSource(entry.where, 'const a = <p>{x} — {y}</p>;');
    const twice = [...once, ...once];
    expect(audit(twice, [entry]).violations).toEqual(once);
    expect(audit(twice, [{ ...entry, times: 2 }])).toEqual({ violations: [], stale: [] });
    expect(audit(once, [{ ...entry, times: 2 }]).stale).toHaveLength(1);
  });
});
