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
import { openSync, readSync, closeSync, readFileSync, lstatSync } from 'node:fs';

const EE = 'LicenseRef-OpenRisk-Commercial';
// The header sits in the first lines; a document quoting it further down is not
// an Enterprise file.
const HEADER_BYTES = 600;
const SPDX = /SPDX-License-Identifier:\s*([A-Za-z0-9.-]+)/;

export function licenceOf(head) {
  return head.match(SPDX)?.[1] ?? null;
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
    const covered = files.has(p) || inFolder(p);
    if (licence === EE && !covered) problems.push(`${p}: Enterprise header, but not listed in LICENSING.md`);
    if (licence !== EE && covered && !exceptions.has(p)) {
      problems.push(`${p}: listed as Enterprise, but its header says ${licence ?? 'nothing'}`);
    }
  }
  return problems;
}

function head(path) {
  const fd = openSync(path, 'r');
  try {
    const buf = Buffer.alloc(HEADER_BYTES);
    return buf.toString('utf8', 0, readSync(fd, buf, 0, HEADER_BYTES, 0));
  } finally {
    closeSync(fd);
  }
}

if (process.argv[1]?.endsWith('check-license-paths.mjs')) {
  const tracked = execFileSync('git', ['ls-files', '-z'], { encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 })
    .split('\0')
    .filter((p) => p && lstatSync(p, { throwIfNoEntry: false })?.isFile());
  const licences = new Map(tracked.map((p) => [p, licenceOf(head(p))]));
  const problems = disagreements(readFileSync('LICENSING.md', 'utf8'), licences);
  for (const p of problems) console.error(p);
  if (problems.length) process.exit(1);
  const count = [...licences.values()].filter((l) => l === EE).length;
  console.log(`LICENSING.md and the headers agree on ${count} Enterprise Edition files`);
}
