// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The name of a topology zone in the reader's language (#1989). The server
// sends a key ("server:production", "interne", "unknown") and a French label.
// The keys it derives itself are named here; a zone, a cloud region or a type
// the organisation wrote is shown as written.

import type { useI18n } from '../../hooks/useI18n';
import { ASSET_CATEGORIES } from './schemaTypes';

const ENVIRONMENTS = ['production', 'pre-production', 'recette', 'developpement', 'test'];
const NETWORK_ZONES = ['dmz', 'perimetre', 'interne', 'administration', 'industriel', 'invite'];

export function zoneText(
  zone: { key?: string; label?: string },
  t: ReturnType<typeof useI18n>['t'],
): string {
  const key = zone.key ?? '';
  if (key === 'unknown') return t('topology.unclassified');
  if (NETWORK_ZONES.includes(key)) return t(`assetAnalysis.zones.${key}`);
  const [category, environment] = key.split(/:(.*)/s);
  if ((ASSET_CATEGORIES as readonly string[]).includes(category)) {
    const name = t(`assetSchemas.category.${category}`);
    if (!environment) return name;
    return `${name} · ${ENVIRONMENTS.includes(environment) ? t(`topology.env.${environment}`) : environment}`;
  }
  return zone.label ?? key;
}
