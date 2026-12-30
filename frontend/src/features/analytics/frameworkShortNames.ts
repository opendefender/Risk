// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

/**
 * "ISO/IEC 27001:2022" → "ISO 27001", "NIST CSF 2.0" → "NIST CSF",
 * "COBAC R-2016/04" → "COBAC", "BCEAO — Sécurité des SI" → "BCEAO".
 */
function shortName(name: string): string {
  const iso = name.match(/ISO(?:\/IEC)?\s*(\d{4,5})/i);
  if (iso) return `ISO ${iso[1]}`;
  const head = name.split(/\s[—–-]\s|:/)[0].trim();
  // Drop a trailing version or regulation number, never the whole name.
  return head.replace(/\s+\S*\d\S*$/, '').trim() || head;
}

/**
 * One label per framework, in order. When two frameworks shorten to the same
 * label, both keep their own name, without the parenthesis so that the part that
 * differs comes early in a narrow column: "COBAC (CEMAC) — Contrôle interne" and
 * "COBAC (CEMAC) — Risque informatique" are two regulations (#1892).
 */
export function frameworkShortNames(names: string[]): string[] {
  const short = names.map(shortName);
  return short.map((label, i) =>
    short.some((other, j) => j !== i && other === label)
      ? names[i].replace(/\s*\([^)]*\)/g, '').trim() || names[i]
      : label,
  );
}
