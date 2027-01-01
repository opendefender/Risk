// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Why the vulnerability→risk rule did or did not fire, in the reader's language
// (#1989). The server writes the reason in French (domain.EvaluateVulnRiskRule)
// and stores it on the draft risk, so older rows can only be translated when
// they are shown. A sentence not listed here is shown as it was written.

import type { LocaleCode } from '../../i18n/locales';

const LEVEL: Record<string, string> = {
  LOW: 'low',
  MEDIUM: 'medium',
  HIGH: 'high',
  CRITICAL: 'critical',
  'non définie': 'not set',
};
const level = (raw: string) => LEVEL[raw.trim()] ?? LEVEL[raw.trim().toUpperCase()] ?? raw;

const ENGLISH: [RegExp, (...groups: string[]) => string][] = [
  [
    /^la création automatique de risques est désactivée$/,
    () => 'automatic risk creation is turned off',
  ],
  [/^aucune vulnérabilité à évaluer$/, () => 'no vulnerability to evaluate'],
  [
    /^la vulnérabilité n'est rattachée à aucun actif.*$/,
    () => 'the vulnerability is attached to no asset (see "Unattached vulnerabilities")',
  ],
  [
    /^CVSS ([\d.]+) inférieur au seuil de ([\d.]+)$/,
    (a, b) => `CVSS ${a} is below the threshold of ${b}`,
  ],
  [
    /^la vulnérabilité n'est pas au catalogue CISA KEV$/,
    () => 'the vulnerability is not in the CISA KEV catalogue',
  ],
  [
    /^l'actif concerné n'est pas exposé sur Internet$/,
    () => 'the asset is not exposed to the internet',
  ],
  [
    /^criticité de l'actif (.+), inférieure au seuil (.+)$/,
    (a, b) => `asset criticality ${level(a)}, below the threshold ${level(b)}`,
  ],
  [/^rattachée à un actif$/, () => 'attached to an asset'],
  [/^au catalogue CISA KEV$/, () => 'in the CISA KEV catalogue'],
  [/^actif exposé sur Internet$/, () => 'asset exposed to the internet'],
  [
    /^criticité de l'actif (.+) ≥ (.+)$/,
    (a, b) => `asset criticality ${level(a)}, threshold ${level(b)}`,
  ],
  [
    /^toutes les conditions de la règle sont remplies : (.*)$/,
    (list) =>
      `every condition of the rule is met: ${list
        .split(', ')
        .map((part) => ruleReasonText(part, 'en'))
        .join(', ')}`,
  ],
];

const LEVEL_FR: Record<string, string> = {
  LOW: 'faible',
  MEDIUM: 'moyenne',
  HIGH: 'élevée',
  CRITICAL: 'critique',
};

export function ruleReasonText(reason: string, locale: LocaleCode): string {
  if (locale !== 'en') {
    // The sentence is French, but it quotes the stored level ("HIGH").
    return reason.replace(/\b(LOW|MEDIUM|HIGH|CRITICAL)\b/g, (raw) => LEVEL_FR[raw] ?? raw);
  }
  for (const [pattern, write] of ENGLISH) {
    const m = pattern.exec(reason);
    if (m) return write(...m.slice(1));
  }
  return reason;
}
