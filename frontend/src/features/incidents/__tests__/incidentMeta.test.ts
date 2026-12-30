// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1878: a reporter reads as a person, and the server's own timeline entries
// read in the interface language.

import { describe, it, expect } from 'vitest';
import { reporterLabel, timelineMessage, typeLabel } from '../incidentMeta';

import fr from '../../../locales/fr.json';

// A plain lookup in the real French catalogue, so a missing key fails here.
const t = (key: string, d?: string | Record<string, unknown>): string => {
  let node: unknown = fr;
  for (const part of key.split('.')) {
    node = node && typeof node === 'object' ? (node as Record<string, unknown>)[part] : undefined;
  }
  if (typeof node !== 'string') return typeof d === 'string' ? d : key;
  return typeof d === 'object' ? node.replace(/\{(\w+)\}/g, (_, k: string) => String(d[k])) : node;
};

const ID = 'aaaaaaaa-0000-4000-8000-000000000001';

describe('reporterLabel', () => {
  it('shows the resolved name', () => {
    expect(reporterLabel({ reported_by: ID, reported_by_name: 'Amina Diallo' }, t)).toBe(
      'Amina Diallo',
    );
  });
  it('shows "Utilisateur supprimé" for an id nobody holds, never the id', () => {
    expect(reporterLabel({ reported_by: ID, reported_by_deleted: true }, t)).toBe(
      'Utilisateur supprimé',
    );
    expect(reporterLabel({ reported_by: ID }, t)).toBe('Utilisateur supprimé');
  });
  it('keeps a legacy free-text reporter and an empty one as they are', () => {
    expect(reporterLabel({ reported_by: 'demo@opendefender.io' }, t)).toBe('demo@opendefender.io');
    expect(reporterLabel({ reported_by: '' }, t)).toBe('');
  });
});

describe('timelineMessage', () => {
  it('translates the first entry of a declared incident', () => {
    expect(timelineMessage('Incident created', t)).toBe('Incident déclaré');
  });
  it('translates an automatic opening, rule and detail kept', () => {
    expect(
      timelineMessage('Incident opened automatically by rule "KEV" (CVE-2021-44228 on web-01)', t),
    ).toBe('Incident ouvert automatiquement par la règle « KEV » (CVE-2021-44228 on web-01)');
  });
  it('translates a link change', () => {
    expect(timelineMessage('Linked control: Revue des accès', t)).toBe(
      'Contrôle relié : Revue des accès',
    );
    expect(timelineMessage('Unlinked asset: srv-01', t)).toBe('Actif retiré : srv-01');
  });
  it('leaves any other entry as stored', () => {
    expect(timelineMessage('Severity changed from high to critical', t)).toBe(
      'Severity changed from high to critical',
    );
  });
});

describe('typeLabel', () => {
  it('labels a known type and spaces out an unknown one', () => {
    expect(typeLabel(t, 'data_loss')).toBe('Perte de données');
    expect(typeLabel(t, 'other')).toBe('Autre');
    expect(typeLabel(t, 'supply_chain')).toBe('supply chain');
  });
});
