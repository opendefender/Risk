// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

// Contract-first: aliases onto the types generated from docs/openapi.yaml.
import type { components } from '../../types/openapi.generated';

export type AssetTypeSchema = components['schemas']['AssetTypeSchema'];
export type AttributeDef = components['schemas']['AttributeDef'];
export type AttributeType = NonNullable<AttributeDef['type']>;
export type AssetCategory = NonNullable<AssetTypeSchema['category']>;
export type UpdateAssetTypeSchemaInput = components['schemas']['UpdateAssetTypeSchemaInput'];

/** One typed attribute value, as it travels to and from the API. */
export type AttributeValue = string | number | boolean | string[];
export type AttributeBag = Record<string, AttributeValue>;

/** Canonical order — the same one the server returns. */
export const ASSET_CATEGORIES: AssetCategory[] = [
  'server',
  'workstation',
  'application',
  'database',
  'network',
  'cloud',
  'vendor',
  'data_processing',
];

/** Every attribute type the schema editor can offer. */
export const ATTRIBUTE_TYPES: AttributeType[] = [
  'string',
  'text',
  'number',
  'integer',
  'boolean',
  'enum',
  'multi_enum',
  'date',
  'ip',
  'ip_list',
  'hostname',
  'cidr',
  'url',
  'email',
  'string_list',
];

/** Types whose value is a list. Mirrors AttributeType.IsList() on the server. */
export function isListType(t: AttributeType | undefined): boolean {
  return t === 'multi_enum' || t === 'ip_list' || t === 'string_list';
}

/** The English of the server's own attributes in English, else the label as written. */
export function attributeLabel(
  def: Pick<AttributeDef, 'label' | 'label_en'>,
  lang: string,
): string {
  return (lang === 'en' && def.label_en) || def.label;
}

/**
 * The text shown for an enum value. The stored value is an unaccented machine
 * key ("developpement"); the server ships its display labels in `enum_labels`.
 * A value without a label (a tenant-defined one) falls back to the key.
 */
export function enumOptionLabel(def: AttributeDef, value: string, lang: string): string {
  const l = def.enum_labels?.[value];
  return (lang === 'fr' ? l?.fr : l?.en) || value;
}
