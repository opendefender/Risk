// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Where each regulatory catalogue applies, for the filter of the import dialog.
// The catalogue itself carries no such field. One that is not listed here is
// shown as international and stays reachable under "All".

export const CATALOG_REGIONS = ['africa', 'europe', 'northAmerica', 'international'] as const;
export type CatalogRegion = (typeof CATALOG_REGIONS)[number];

const REGION: Record<string, CatalogRegion> = {
  'antic-cm': 'africa',
  bceao: 'africa',
  cobac: 'africa',
  'umoa-cyber-2026': 'africa',
  'cm-loi-2024-017': 'africa',
  'dora-2022-2554': 'europe',
  'gdpr-2016-679': 'europe',
  'nis2-2022-2555': 'europe',
  'hipaa-security': 'northAmerica',
  'nist-csf-2.0': 'northAmerica',
  'nist-800-53-r5': 'northAmerica',
  'soc2-tsc': 'northAmerica',
  'sox-2002': 'northAmerica',
};

export const regionOf = (catalogKey: string): CatalogRegion =>
  REGION[catalogKey] ?? 'international';
