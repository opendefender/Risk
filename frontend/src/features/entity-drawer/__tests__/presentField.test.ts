// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { readFileSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import en from '../../../locales/en.json';
import fr from '../../../locales/fr.json';
import { translate } from '../../../i18n/translate';
import type { AttributeDef } from '../../attackSurface/schemaTypes';
import { CODED, presentField, type FieldContext } from '../presentField';
import type { EntityField, EntityType } from '../types';

const ATTRIBUTES = [
  {
    key: 'environment',
    label: 'Environnement',
    label_en: 'Environment',
    type: 'enum',
    enum: ['recette'],
    enum_labels: { recette: { fr: 'Recette', en: 'Staging' } },
  },
  {
    key: 'internet_exposed',
    label: 'Exposé sur Internet',
    label_en: 'Internet exposed',
    type: 'boolean',
  },
  { key: 'usine', label: 'Usine', type: 'string' },
] as unknown as AttributeDef[];

const show = (
  field: Partial<EntityField>,
  locale: 'fr' | 'en',
  type: EntityType = 'asset',
): [string, string | string[]] => {
  const ctx: FieldContext = {
    type,
    locale,
    attributes: ATTRIBUTES,
    t: ((key: string, fallback?: string) =>
      translate({ fr, en }, locale, key, { fallback })) as FieldContext['t'],
  };
  const out = presentField({ label: '', value: '', kind: 'text', ...field } as EntityField, ctx);
  return [out.label, out.values ?? out.value];
};

describe('presentField', () => {
  it('names an asset attribute and its value from the schema', () => {
    const env = { key: 'attr:environment', label: 'Environment', value: 'recette' };
    expect(show(env, 'fr')).toEqual(['Environnement', 'Recette']);
    expect(show(env, 'en')).toEqual(['Environment', 'Staging']);
    const exposed = { key: 'attr:internet_exposed', label: 'Internet exposed', value: 'Yes' };
    expect(show(exposed, 'fr')).toEqual(['Exposé sur Internet', 'Oui']);
  });

  it('labels each item of a list', () => {
    const list = { key: 'attr:environment', values: ['recette', 'labo'], kind: 'tags' as const };
    expect(show(list, 'en')).toEqual(['Environment', ['Staging', 'labo']]);
  });

  it('keeps the name and the value the organisation wrote', () => {
    const own = { key: 'attr:usine', label: 'Usine', value: 'Yes' };
    expect(show(own, 'en')).toEqual(['Usine', 'Yes']);
    expect(show({ key: 'category', label: 'Category', value: 'Network' }, 'fr', 'risk')).toEqual([
      'Catégorie',
      'Network',
    ]);
  });

  it('reads stored codes', () => {
    const source = { key: 'source', label: 'Source', value: 'MANUAL' };
    expect(show(source, 'fr')).toEqual(['Source', 'Manuel']);
    expect(show(source, 'en')).toEqual(['Source', 'Manual']);
    expect(show({ key: 'category', label: 'Category', value: 'database' }, 'en')[1]).toBe(
      'Database',
    );
    expect(show({ key: 'exploit', label: 'Exploit maturity', value: 'Poc' }, 'fr')[1]).toBe(
      'Preuve de concept',
    );
    expect(show({ key: 'exploit', label: 'Exploit maturity', value: 'High' }, 'fr')[1]).toBe(
      'Élevée',
    );
    expect(show({ key: 'incident_type', label: 'Type', value: 'Other' }, 'fr')[1]).toBe('Autre');
  });

  it('reads the evidence type and the scanner names', () => {
    const type = { key: 'evidence_type', label: 'Artifact type', value: 'Log' };
    expect(show(type, 'fr', 'evidence')[1]).toBe('Journal');
    const source = { key: 'source', label: 'Source' };
    expect(show({ ...source, value: 'Ms defender' }, 'fr', 'vulnerability')[1]).toBe(
      'Microsoft Defender',
    );
    expect(show({ ...source, value: 'DEMO' }, 'fr')[1]).toBe('Données de démonstration');
  });

  // A badge holds a word of ours unless it is listed here. A new one that is
  // neither would reach a French reader in English.
  it('knows every badge the server sends', () => {
    const own = ['category', 'framework', 'tier'];
    const dir = join(process.cwd(), '../backend/internal/application/entity');
    const keys = readdirSync(dir)
      .filter((name) => name.startsWith('resolver_') && !name.endsWith('_test.go'))
      .flatMap((name) => [
        ...readFileSync(join(dir, name), 'utf8').matchAll(/field\("(\w+)",.*FieldBadge\)/g),
      ])
      .map((m) => m[1]);
    expect(keys).toContain('evidence_type');
    expect(keys.filter((key) => !CODED.has(key) && !own.includes(key))).toEqual([]);
  });
});
