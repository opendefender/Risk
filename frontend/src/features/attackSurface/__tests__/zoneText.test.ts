// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest';
import en from '../../../locales/en.json';
import fr from '../../../locales/fr.json';
import { translate } from '../../../i18n/translate';
import { zoneText } from '../zoneText';

const in_ = (lang: 'fr' | 'en') =>
  ((key: string) => translate({ fr, en }, lang, key)) as Parameters<typeof zoneText>[1];

describe('zoneText', () => {
  it('names the zones the server derives in both languages', () => {
    const zone = { key: 'server:recette', label: 'Serveur · recette' };
    expect(zoneText(zone, in_('fr'))).toBe('Serveur · recette');
    expect(zoneText(zone, in_('en'))).toBe('Server · staging');
    expect(zoneText({ key: 'unknown', label: 'Non classé' }, in_('en'))).toBe('Unclassified');
    expect(zoneText({ key: 'interne', label: 'interne' }, in_('en'))).toBe('internal');
    expect(zoneText({ key: 'database', label: 'Base de données' }, in_('en'))).toBe('Database');
  });

  it('shows what the organisation wrote as written', () => {
    expect(zoneText({ key: 'usine-lyon', label: 'usine-lyon' }, in_('en'))).toBe('usine-lyon');
    expect(zoneText({ key: 'aws/eu-west-3', label: 'aws/eu-west-3' }, in_('en'))).toBe(
      'aws/eu-west-3',
    );
    expect(zoneText({ key: 'server:labo', label: 'Serveur · labo' }, in_('en'))).toBe(
      'Server · labo',
    );
  });
});
