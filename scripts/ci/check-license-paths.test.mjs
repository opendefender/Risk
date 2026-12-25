// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdtempSync, mkdirSync, symlinkSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { disagreements, licenceOf, listedPaths, trackedLicences } from './check-license-paths.mjs';

const EE = 'LicenseRef-OpenRisk-Commercial';
const AGPL = 'AGPL-3.0-only';

const doc = (paths, exceptions = []) => [
  '<!-- BEGIN ee-paths -->', ...paths.map((p) => `- \`${p}\``), '<!-- END ee-paths -->',
  '<!-- BEGIN ee-exceptions -->', ...exceptions.map((p) => `- \`${p}\` (test, AGPL)`), '<!-- END ee-exceptions -->',
].join('\n');

const tree = (extra = {}) => new Map(Object.entries({
  'backend/ai/a.go': EE, 'backend/one.go': EE, 'backend/core.go': AGPL, 'README.md': null, ...extra,
}));

test('agreement on both sides passes', () => {
  assert.deepEqual(disagreements(doc(['backend/ai/', 'backend/one.go']), tree()), []);
});

test('an Enterprise file missing from the list fails', () => {
  const out = disagreements(doc(['backend/ai/']), tree());
  assert.equal(out.length, 1);
  assert.match(out[0], /backend\/one\.go: Enterprise header, but not listed/);
});

test('a listed file or folder member without the header fails', () => {
  const out = disagreements(doc(['backend/ai/', 'backend/one.go', 'backend/core.go']),
    tree({ 'backend/ai/b.go': AGPL, 'backend/ai/notes.md': null }));
  assert.equal(out.length, 3);
  assert.match(out.join('\n'), /core\.go: listed as Enterprise, but its header says AGPL-3\.0-only/);
  assert.match(out.join('\n'), /notes\.md: listed as Enterprise, but its header says nothing/);
});

test('a listed path that is gone fails', () => {
  const out = disagreements(doc(['backend/ai/', 'backend/one.go', 'backend/old/', 'backend/old.go']), tree());
  assert.deepEqual(out, ['backend/old/: listed, but no such folder', 'backend/old.go: listed, but no such file']);
});

test('a named exception passes, a stale or wrong one fails', () => {
  const t = tree({ 'backend/ai/a_test.go': AGPL });
  const paths = ['backend/ai/', 'backend/one.go'];
  assert.deepEqual(disagreements(doc(paths, ['backend/ai/a_test.go']), t), []);
  const out = disagreements(doc(paths, ['backend/ai/a_test.go', 'backend/ai/a.go', 'backend/core.go', 'gone.go']), t);
  assert.equal(out.length, 3);
  assert.match(out[0], /carries the Enterprise header/);
  assert.match(out[1], /not in a listed folder/);
  assert.match(out[2], /no such file/);
});

test('missing markers, an unreadable bullet and an empty list never pass', () => {
  assert.throws(() => listedPaths('- `backend/ai/`', 'ee-paths'), /markers/);
  assert.throws(() => listedPaths('<!-- BEGIN ee-paths -->\n- backend/ai/\n<!-- END ee-paths -->', 'ee-paths'), /no path/);
  assert.equal(disagreements(doc([]), tree()).length, 1);
});

test('the identifier is read from any comment style', () => {
  assert.equal(licenceOf(`// x\n// SPDX-License-Identifier: ${EE}\n`), EE);
  assert.equal(licenceOf(`/* SPDX-License-Identifier: ${AGPL} */`), AGPL);
  assert.equal(licenceOf('package x'), null);
  for (const line of ['/// X', '//! X', '## X', '; X', '-- X', '{/* X */}', '<!-- X -->', '/*\n  X\n*/', '\uFEFF// X']) {
    for (const tag of ['SPDX-License-Identifier', 'SPDX-license-identifier']) {
      assert.equal(licenceOf(line.replace('X', `${tag}: ${EE}`)), EE, line);
    }
  }
});

test('a quoted identifier is not a header, a late one is', () => {
  assert.equal(licenceOf(`Files carry \`SPDX-License-Identifier: ${EE}\` in their header.`), null);
  assert.equal(licenceOf(`// ${'x'.repeat(2000)}\r\n// SPDX-License-Identifier: ${EE}\r\n`), EE);
});

test('a misspelt, compound or double Enterprise header fails, listed or not', () => {
  const both = licenceOf(`// SPDX-License-Identifier: ${AGPL}\n// SPDX-License-Identifier: ${EE}\n`);
  for (const bad of ['LicenseRef-OpenRisk-Commerical', 'LicenceRef-OpenRisk-Commercial', 'OpenRisk-Commercial',
    `${AGPL} AND ${EE}`, `(${EE} OR MIT)`, both]) {
    for (const path of ['backend/x.go', 'backend/ai/x.go']) {
      const out = disagreements(doc(['backend/ai/', 'backend/one.go']), tree({ [path]: bad }));
      assert.equal(out.length, 1, bad);
      assert.match(out[0], /unknown licence/);
    }
  }
});

test('the walk reads tracked files and skips links and untracked files', () => {
  const root = mkdtempSync(join(tmpdir(), 'license-paths-'));
  const git = (...args) => execFileSync('git', args, { cwd: root });
  mkdirSync(join(root, 'backend'));
  writeFileSync(join(root, 'backend/é one.go'), `// SPDX-License-Identifier: ${EE}\n`);
  writeFileSync(join(root, 'plain.md'), '# x\n');
  symlinkSync('backend/é one.go', join(root, 'link.go'));
  git('init', '-q');
  git('add', '.');
  writeFileSync(join(root, 'untracked.go'), `// SPDX-License-Identifier: ${EE}\n`);
  assert.deepEqual([...trackedLicences(root)], [['backend/é one.go', EE], ['plain.md', null]]);
});

test('a hostile header does not slow the check down', () => {
  const start = Date.now();
  licenceOf(`// SPDX-License-Identifier: ${'*/'.repeat(500_000)}\u2028`);
  licenceOf(' \t'.repeat(1_000_000));
  assert.ok(Date.now() - start < 2000);
});
