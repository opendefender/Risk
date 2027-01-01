// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// One line of the record summary, in the reader's language (#1989). The product
// owns some values (a status, a source, a type) and the organisation owns the
// others (a tag, a risk category, a free text): only the first are translated.

import type { LocaleCode } from '../../i18n/locales';
import type { useI18n } from '../../hooks/useI18n';
import { attributeLabel, enumOptionLabel, type AttributeDef } from '../attackSurface/schemaTypes';
import { serverLabel } from './serverLabels';
import type { EntityField, EntityType } from './types';

const ATTRIBUTE = /^attr:(.+)$/;

/** Fields whose value is a word of ours. `category` depends on the record. */
export const CODED: ReadonlySet<string> = new Set([
  'type',
  'evidence_type',
  'source',
  'review',
  'provenance',
  'incident_type',
  'origin',
  'lifecycle_state',
  'exploit',
]);
const FEMININE = new Set(['review', 'exploit']);

/** Scanner names, once the server has put a capital on their code. */
const PRODUCTS: Record<string, string> = {
  Openvas: 'OpenVAS',
  'Ms defender': 'Microsoft Defender',
  'Aws inspector': 'AWS Inspector',
  'Azure defender': 'Microsoft Defender for Cloud',
  Crowdstrike: 'CrowdStrike',
};

/** Codes stored in capitals ("MANUAL"), and one whose title case says little. */
function readable(field: EntityField): string {
  const { value } = field;
  if (value === 'THEHIVE') return 'TheHive';
  if (field.key === 'source' && value in PRODUCTS) return PRODUCTS[value];
  if (field.key === 'source' && /^[A-Z_]+$/.test(value)) {
    const words = value.replace(/_/g, ' ').toLowerCase();
    return words.charAt(0).toUpperCase() + words.slice(1);
  }
  if (field.key === 'exploit' && value.toLowerCase() === 'poc') return 'Proof of concept';
  return value;
}

export interface FieldContext {
  type: EntityType;
  locale: LocaleCode;
  t: ReturnType<typeof useI18n>['t'];
  /** The schema of the asset's category; empty while it loads. */
  attributes: AttributeDef[];
}

export function presentField(field: EntityField, ctx: FieldContext): EntityField {
  const { locale, t } = ctx;
  const attribute = ATTRIBUTE.exec(field.key);
  if (attribute) {
    const def = ctx.attributes.find((d) => d.key === attribute[1]);
    if (!def) return field;
    const option = (v: string) => enumOptionLabel(def, v, locale);
    return {
      ...field,
      label: attributeLabel(def, locale),
      value: def.type === 'boolean' ? serverLabel(field.value, locale) : option(field.value),
      values: field.values?.map(option),
    };
  }

  const label = serverLabel(field.label, locale);
  if (field.key === 'category' && (ctx.type === 'asset' || ctx.type === 'vendor')) {
    return { ...field, label, value: t(`assetSchemas.category.${field.value}`, field.value) };
  }
  if (field.key === 'source' && field.value === 'DEMO') {
    return { ...field, label, value: t('entityDrawer.demoData', 'Demo data') };
  }
  if (field.kind === 'boolean' || CODED.has(field.key)) {
    return {
      ...field,
      label,
      value: serverLabel(readable(field), locale, FEMININE.has(field.key)),
    };
  }
  return { ...field, label };
}
