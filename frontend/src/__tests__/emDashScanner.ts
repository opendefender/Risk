// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Finds every em dash the application can show: catalogue values, and string
// literals, template literals and JSX text in `src/`. It reads the syntax tree,
// so comments are never seen. The rule it serves is in docs/COPY_GUIDE.md.

import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join, relative, sep } from 'node:path';
import ts from 'typescript';

const EM_DASH = '\u2014';

export interface Finding {
  /** `features/x/Y.tsx`, or `locales/en.json#some.key` for a catalogue value. */
  where: string;
  text: string;
}

/**
 * Why one exact string keeps its dash: category C, or a sentence saying why.
 * `times` is how often the string occurs in that file, 1 when left out.
 */
export type AllowEntry = { where: string; text: string; times?: number } & (
  { category: 'C'; reason?: never } | { reason: string; category?: never }
);

/** Categories A (empty-value placeholder) and B (`— Select —` option wrapper). */
export function isExempt(text: string): boolean {
  // Exact match on purpose: `' \u2014 '` glues two pieces of a sentence together.
  return text === EM_DASH || /^\u2014\s[^\u2014]+\s\u2014$/.test(text);
}

/** JSX whitespace as React renders it: indentation goes, same-line spaces stay. */
function jsxValue(raw: string): string {
  const lines = raw.split(/\r?\n/);
  return lines
    .map((line, i) => {
      const start = i === 0 ? line : line.trimStart();
      return i === lines.length - 1 ? start : start.trimEnd();
    })
    .filter(Boolean)
    .join(' ');
}

function decodeEntities(text: string): string {
  return text.replace(/&(mdash|#8212|#x2014);/gi, EM_DASH);
}

export function scanSource(where: string, code: string): Finding[] {
  const kind = where.endsWith('.tsx') ? ts.ScriptKind.TSX : ts.ScriptKind.TS;
  const source = ts.createSourceFile(where, code, ts.ScriptTarget.Latest, false, kind);
  const found: Finding[] = [];
  const add = (text: string) => {
    if (text.includes(EM_DASH)) found.push({ where, text });
  };
  const visit = (node: ts.Node) => {
    if (ts.isStringLiteral(node) || ts.isNoSubstitutionTemplateLiteral(node)) {
      add(decodeEntities(node.text));
    } else if (ts.isTemplateExpression(node)) {
      // One finding per template, keeping the substitutions as written so that an
      // allowlist entry cannot cover a different sentence of the same shape. Only
      // the literal parts count: a dash inside a substitution is found on its own.
      const parts = [node.head.text, ...node.templateSpans.map((span) => span.literal.text)];
      if (parts.some((part) => part.includes(EM_DASH))) {
        add(
          parts.reduce((text, part, i) => {
            const expression = node.templateSpans[i - 1].expression.getText(source);
            return `${text}\${${expression.replace(/\s+/g, ' ')}}${part}`;
          }),
        );
      }
    } else if (ts.isJsxText(node)) {
      add(jsxValue(decodeEntities(node.text)));
    }
    ts.forEachChild(node, visit);
  };
  visit(source);
  return found;
}

/** Walks a catalogue down to its strings, plural forms included. */
export function scanCatalog(file: string, node: unknown, path = ''): Finding[] {
  if (typeof node === 'string') {
    return node.includes(EM_DASH) ? [{ where: `${file}#${path}`, text: node }] : [];
  }
  if (typeof node !== 'object' || node === null) return [];
  return Object.entries(node).flatMap(([key, value]) =>
    scanCatalog(file, value, path ? `${path}.${key}` : key),
  );
}

function sourceFiles(dir: string, out: string[] = []): string[] {
  for (const entry of readdirSync(dir)) {
    const path = join(dir, entry);
    if (statSync(path).isDirectory()) {
      if (entry !== '__tests__' && entry !== 'node_modules') sourceFiles(path, out);
    } else if (/\.tsx?$/.test(entry) && !/\.(test|spec)\.tsx?$/.test(entry)) {
      out.push(path);
    }
  }
  return out;
}

/** Every em-dash string under a `src/` directory, exempt ones included. */
export function scanTree(src: string): Finding[] {
  const inline = sourceFiles(src).flatMap((path) => {
    const code = readFileSync(path, 'utf8');
    // Parsing is the slow part, so skip files that cannot contain a dash.
    if (!/\u2014|\\u2014|&mdash;|&#8212;|&#x2014;/i.test(code)) return [];
    return scanSource(relative(src, path).split(sep).join('/'), code);
  });
  const catalogues = ['en', 'fr'].flatMap((locale) => {
    const file = `locales/${locale}.json`;
    return scanCatalog(file, JSON.parse(readFileSync(join(src, file), 'utf8')));
  });
  return [...catalogues, ...inline];
}

/** Occurrences are counted, so an entry never covers a second, new dash. */
export function audit(findings: Finding[], allowlist: readonly AllowEntry[]) {
  const id = (x: { where: string; text: string }) => JSON.stringify([x.where, x.text]);
  const allowed = new Map(allowlist.map((a) => [id(a), a.times ?? 1]));
  const seen = new Map<string, number>();
  const violations = findings.filter((f) => {
    if (isExempt(f.text)) return false;
    const count = (seen.get(id(f)) ?? 0) + 1;
    seen.set(id(f), count);
    return count > (allowed.get(id(f)) ?? 0);
  });
  const stale = allowlist.filter((a) => (seen.get(id(a)) ?? 0) < (a.times ?? 1));
  return { violations, stale };
}
