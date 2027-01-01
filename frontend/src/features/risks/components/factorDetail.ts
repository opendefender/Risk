// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The line under each SmartScore factor, in the reader's language (#1989). The
// engine (pkg/scoring/smart.go) writes it in English; its numbers are kept.
// factorDetail.test.ts reads that file and fails on a sentence missing here.

import type { LocaleCode } from '../../../i18n/locales';

const comma = (n: string) => n.replace('.', ',');

const FRENCH: [RegExp, (...groups: string[]) => string][] = [
  [
    /^asset criticality factor ([\d.]+)\/([\d.]+)$/,
    (value, max) => `facteur de criticité de l'actif : ${comma(value)} sur ${comma(max)}`,
  ],
  [/^(\d+)% exposed$/, (n) => `exposé à ${n} %`],
  [/^no open vulnerabilities$/, () => 'aucune vulnérabilité ouverte'],
  [
    /^(\d+) open, worst CVSS ([\d.]+)$/,
    (n, cvss) => `${n} ${n === '1' ? 'ouverte' : 'ouvertes'}, CVSS maximal ${comma(cvss)}`,
  ],
  [/^no compliance data \(neutral\)$/, () => 'pas de données de conformité (valeur neutre)'],
  [/^(\d+)% controls implemented$/, (n) => `${n} % des contrôles implémentés`],
  [/^no past incidents$/, () => 'aucun incident passé'],
  [/^(\d+) past incident\(s\)$/, (n) => (n === '1' ? '1 incident passé' : `${n} incidents passés`)],
  [/^actively exploited \(CISA-KEV\)$/, () => 'exploitée activement (CISA KEV)'],
  [/^public exploit available$/, () => 'exploit public disponible'],
  [/^EPSS (\d+)%$/, (n) => `EPSS ${n} %`],
  [/^no known exploit$/, () => 'aucun exploit connu'],
  [/^no financial exposure modelled$/, () => 'aucune exposition financière chiffrée'],
  [
    /^not measured: no loss amount and frequency entered$/,
    () => 'non mesuré : ni montant ni fréquence de perte renseignés',
  ],
  [
    /^annual loss at (\d+)% of the model's ceiling$/,
    (n) => `perte annuelle à ${n} % du plafond du modèle`,
  ],
  // Scores stored before the model stopped quoting an amount.
  [/^ALE (\d+) XAF$/, (n) => `ALE ${n} XAF`],
  [/^active threat correlated$/, () => 'menace active liée à ce risque'],
  [/^some threat activity$/, () => 'activité de menace observée'],
  [/^no active threat correlated$/, () => 'aucune menace active liée à ce risque'],
];

export function factorDetail(detail: string, locale: LocaleCode): string {
  if (locale !== 'fr') {
    return detail
      .replace(/^1 past incident\(s\)$/, '1 past incident')
      .replace('incident(s)', 'incidents');
  }
  for (const [pattern, write] of FRENCH) {
    const m = pattern.exec(detail);
    if (m) return write(...m.slice(1));
  }
  return detail;
}
