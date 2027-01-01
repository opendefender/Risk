// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest';
import { searchControls, suggestControls, type ControlOption } from '../controlSearch';

const iso = { id: 'iso', name: 'ISO/IEC 27001:2022' };
const option = (code: string, name: string): ControlOption => ({
  framework: iso,
  control: { id: code, reference_code: code, name, framework_id: 'iso' },
});
const options = [
  option('A.5.1', 'Politiques de sécurité de l’information'),
  option('A.8.13', 'Sauvegarde des informations'),
  option('A.6.3', 'Sensibilisation, enseignement et formation'),
  option('A.8.7', 'Protection contre les programmes malveillants'),
];
const codes = (list: ControlOption[]) => list.map((o) => o.control.reference_code);

describe('#1976 — finding a control', () => {
  it('searches by code and by name, without accents', () => {
    expect(codes(searchControls(options, '8.13'))).toEqual(['A.8.13']);
    expect(codes(searchControls(options, 'securite'))).toEqual(['A.5.1']);
    expect(codes(searchControls(options, 'iso sauvegarde'))).toEqual(['A.8.13']);
    expect(searchControls(options, 'zzz')).toEqual([]);
  });

  it('puts first the codes that start with the query', () => {
    const list = [option('B.1', 'Suite de A.8'), option('A.8', 'Actifs')];
    expect(codes(searchControls(list, 'a.8'))).toEqual(['A.8', 'B.1']);
  });

  it('suggests the controls that share the subject of the risk, plural or not', () => {
    expect(codes(suggestControls(options, 'Perte des sauvegardes du site principal'))).toEqual([
      'A.8.13',
    ]);
  });

  it('suggests nothing when no word is shared', () => {
    expect(suggestControls(options, 'Départ d’un salarié clé')).toEqual([]);
    expect(suggestControls(options, '')).toEqual([]);
  });

  it('ranks a rare shared word above a common one', () => {
    const list = [
      option('1', 'Accès physiques aux locaux'),
      option('2', 'Accès au code source'),
      option('3', 'Accès depuis les locaux distants'),
      option('4', 'Accès à la messagerie'),
    ];
    expect(codes(suggestControls(list, 'Accès à la messagerie d’un tiers'))[0]).toBe('4');
  });

  it('crosses the words of one subject, and the two languages', () => {
    const list = [
      option('A.6.3', 'Information security awareness, education and training'),
      option('A.8.13', 'Information backup'),
      option('A.6.2', 'Terms and conditions of employment'),
      option('EXT-2', 'Localisation des données dans l’État du siège'),
    ];
    expect(codes(suggestControls(list, 'Fuite de données clients par hameçonnage'))).toEqual([
      'A.6.3',
    ]);
    expect(codes(suggestControls(list, 'Perte des sauvegardes'))).toEqual(['A.8.13']);
    expect(codes(suggestControls(list, 'Un employé perd des données'))).toEqual([]);
  });
});
