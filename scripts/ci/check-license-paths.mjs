#!/usr/bin/env node
// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Fails when the Enterprise Edition path list in LICENSING.md and the file
// headers disagree (#1716).
//
// LICENSING.md tells a self-hoster which files are not open source. That is only
// true if the list and the `SPDX-License-Identifier` headers name the same files,
// so each side is checked against the other:
//
//   - a file with the Enterprise header must be covered by the list;
//   - a listed file, and every tracked file in a listed folder, must carry the
//     header, unless LICENSING.md names it as an exception;
//   - an exception must exist, sit in a listed folder and not carry the header.
//
// Both lists are markdown bullets starting with one backticked path, between
// `<!-- BEGIN ee-paths -->` / `<!-- END ee-paths -->` and
// `<!-- BEGIN ee-exceptions -->` / `<!-- END ee-exceptions -->`.
// A path ending in `/` is a folder.
//
//   node scripts/ci/check-license-paths.mjs
// Exit 0: both sides agree. Exit 1: each disagreement is printed.

import { execFileSync } from 'node:child_process';
import { readFileSync, lstatSync } from 'node:fs';
import { join } from 'node:path';

const EE = 'LicenseRef-OpenRisk-Commercial';
const KNOWN = new Set(['AGPL-3.0-only', 'Apache-2.0', EE]);
// A header is a line of its own, with or without a comment marker (it may sit inside
// a block comment), wherever it is in the file. A document that quotes the identifier
// inside a sentence is not an Enterprise file.
const SPDX = /^\uFEFF?[ \t]*(?:(?:\/\/+!?|\{?\/\*+|\*|#+|;+|--|<!--)[ \t]*)?SPDX-License-Identifier:[ \t]*([^\r\n]*)/gim;

// The licence expression of a file, or null. Two different headers are joined, so
// that neither of them hides the other.
export function licenceOf(text) {
  const found = [...text.matchAll(SPDX)].map((m) => m[1].split(/\*\/|-->/, 1)[0].trim());
  return [...new Set(found)].join(' + ') || null;
}

// Paths of one marked list. Throws when the markers are missing or the list has
// a bullet it cannot read: a list that silently parses to nothing proves nothing.
export function listedPaths(markdown, name) {
  const begin = `<!-- BEGIN ${name} -->`;
  const end = `<!-- END ${name} -->`;
  const from = markdown.indexOf(begin);
  const to = markdown.indexOf(end);
  if (from < 0 || to < from) throw new Error(`LICENSING.md: markers for "${name}" not found`);
  const paths = [];
  for (const line of markdown.slice(from + begin.length, to).split('\n')) {
    if (!/^\s*[-*] /.test(line)) continue;
    const m = line.match(/^\s*[-*] `([^`\s]+)`/);
    if (!m) throw new Error(`LICENSING.md: "${name}" has a bullet with no path: ${line.trim()}`);
    paths.push(m[1]);
  }
  return paths;
}

// `licences` maps every tracked path to its SPDX identifier, or null.
export function disagreements(markdown, licences) {
  const listed = listedPaths(markdown, 'ee-paths');
  const exceptions = new Set(listedPaths(markdown, 'ee-exceptions'));
  if (!listed.length) return ['LICENSING.md lists no Enterprise Edition path'];
  const folders = listed.filter((p) => p.endsWith('/'));
  const files = new Set(listed.filter((p) => !p.endsWith('/')));
  const inFolder = (p) => folders.some((d) => p.startsWith(d));
  const problems = [];

  for (const d of folders) {
    if (![...licences.keys()].some((p) => p.startsWith(d))) problems.push(`${d}: listed, but no such folder`);
  }
  for (const f of files) {
    if (!licences.has(f)) problems.push(`${f}: listed, but no such file`);
  }
  for (const e of exceptions) {
    if (!licences.has(e)) problems.push(`${e}: named as an exception, but no such file`);
    else if (!inFolder(e)) problems.push(`${e}: named as an exception, but not in a listed folder`);
    else if (licences.get(e) === EE) problems.push(`${e}: named as an exception, but carries the Enterprise header`);
  }
  for (const [p, licence] of licences) {
    // A typo or a compound expression would otherwise read as "not Enterprise".
    if (licence !== null && !KNOWN.has(licence)) {
      problems.push(`${p}: unknown licence "${licence}", expected one of ${[...KNOWN].join(', ')}`);
      continue;
    }
    const covered = files.has(p) || inFolder(p);
    if (licence === EE && !covered) problems.push(`${p}: Enterprise header, but not listed in LICENSING.md`);
    if (licence !== EE && covered && !exceptions.has(p)) {
      problems.push(`${p}: listed as Enterprise, but its header says ${licence ?? 'nothing'}`);
    }
  }
  return problems;
}

// Licence of every tracked regular file under `root`. Symlinks are not followed.
export function trackedLicences(root) {
  const tracked = execFileSync('git', ['ls-files', '-z'], { cwd: root, encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 })
    .split('\0')
    .filter((p) => p && lstatSync(join(root, p), { throwIfNoEntry: false })?.isFile());
  return new Map(tracked.map((p) => [p, licenceOf(readFileSync(join(root, p), 'utf8'))]));
}

if (process.argv[1]?.endsWith('check-license-paths.mjs')) {
  const licences = trackedLicences(process.cwd());
  const problems = disagreements(readFileSync('LICENSING.md', 'utf8'), licences);
  for (const p of problems) console.error(p);
  if (problems.length) process.exit(1);
  const count = [...licences.values()].filter((l) => l === EE).length;
  console.log(`LICENSING.md and the headers agree on ${count} Enterprise Edition files`);
}
