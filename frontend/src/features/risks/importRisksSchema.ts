// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).
//
// The risk import (#755). The contract shared with the asset import lives in
// shared/csvImport; this file keeps the risk template and re-exports the rest
// for the risk page and its tests.

import type { LocaleCode } from '../../i18n/locales';
import { i18n, type StarterRisk } from '../../services/activationService';

export {
  MAX_IMPORT_BYTES,
  importErrorMessage,
  importFileSchema,
  importLimitSchema,
  importRejectedSchema,
  importRowErrorSchema,
  importSuccessSchema,
  type ImportRowError,
} from '../../shared/csvImport/csvImportSchema';

const HEADER = ['title', 'description', 'probability', 'impact', 'tags', 'frameworks', 'assets'];

type TemplateRow = Pick<
  StarterRisk,
  'title_i18n' | 'description_i18n' | 'probability' | 'impact' | 'tags'
>;

/** Used when the model could not be loaded. An empty model means the register has
 * it all: the file then holds the header only, not these near-duplicates. */
const EXAMPLE_ROWS: TemplateRow[] = [
  {
    title_i18n: {
      fr: 'Hameçonnage visant la comptabilité',
      en: 'Phishing campaign against finance staff',
    },
    description_i18n: {
      fr: 'Vol d’identifiants menant à des virements frauduleux',
      en: 'Credential theft leading to fraudulent transfers',
    },
    probability: 0.6,
    impact: 8,
    tags: ['email', 'people'],
  },
  {
    title_i18n: { fr: 'Rançongiciel sur les serveurs', en: 'Ransomware on file servers' },
    description_i18n: {
      fr: 'Chiffrement des partages, aucune restauration testée',
      en: 'Encryption of shared drives, no tested restore',
    },
    probability: 0.3,
    impact: 10,
    tags: ['backup'],
  },
  {
    title_i18n: { fr: 'Panne de l’hébergeur cloud', en: 'Cloud provider outage' },
    description_i18n: {
      fr: 'Perte du CRM hébergé pendant plus de 24 heures',
      en: 'Loss of the hosted CRM for more than 24 hours',
    },
    probability: 0.2,
    impact: 5,
    tags: ['supplier'],
  },
];

/**
 * The CSV template: the risk model for the reader's sector, in their language
 * (#1781), on the product's scales (P in [0,1], I in [0,10]).
 *
 * In French it uses ";" and a decimal comma, which is what a French spreadsheet
 * opens in columns; the server reads both forms. The byte-order mark is what
 * makes Excel read the accents. Several tags are separated by "|", which means
 * the same thing in both forms. Column names stay in English: they are the
 * import contract.
 */
export function buildImportTemplate(risks: TemplateRow[] | undefined, locale: LocaleCode): string {
  const french = locale === 'fr';
  const separator = french ? ';' : ',';
  const text = (v: string) => `"${v.replace(/"/g, '""')}"`;
  const number = (v: number) => (french ? String(v).replace('.', ',') : String(v));

  const rows = (risks ?? EXAMPLE_ROWS).map((r) =>
    [
      text(i18n(r.title_i18n, locale)),
      text(i18n(r.description_i18n, locale)),
      number(r.probability),
      number(r.impact),
      text((r.tags ?? []).join('|')),
      '',
      '',
    ].join(separator),
  );
  return '\uFEFF' + [HEADER.join(separator), ...rows].join('\n');
}
