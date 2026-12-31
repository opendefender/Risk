// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest';
import { auditSentence } from '../auditLabels';

const ID = '6f1c2b9a-1c1d-4e5f-8a9b-0c1d2e3f4a5b';

describe('auditSentence', () => {
  it('writes a raw row in words and drops the identifier', () => {
    const row = {
      summary: `create organization_member ${ID}`,
      action: 'create',
      entityType: 'organization_member',
    };
    expect(auditSentence(row, 'fr')).toBe('Création · Membre');
    expect(auditSentence(row, 'en')).toBe('Created · Member');
  });

  it('keeps the name of the record and the number of rows', () => {
    const row = { summary: 'update risk Phishing (3 records affected)', action: 'update' };
    expect(auditSentence(row, 'fr')).toBe('Modification · Risque : Phishing (3 éléments)');
    expect(auditSentence(row, 'en')).toBe('Updated · Risk: Phishing (3 records)');
  });

  it('translates the sentences the server writes', () => {
    const row = {
      summary: 'risk lifecycle moved from assessed to in_treatment: Panne du SI',
      action: 'update',
      entityType: 'risk',
    };
    expect(auditSentence(row, 'fr')).toBe('Étape du risque : évalué → en traitement (Panne du SI)');
    expect(auditSentence(row, 'en')).toBe(row.summary);
    expect(
      auditSentence({ summary: 'submitted risk for approval: Bail', action: 'submit' }, 'fr'),
    ).toBe('Soumis pour approbation (Risque) : Bail');
  });

  it('leaves a sentence it does not know as written', () => {
    const row = { summary: 'Plan validé par le comité', action: 'update', entityType: 'risk' };
    expect(auditSentence(row, 'fr')).toBe('Plan validé par le comité');
  });

  it('says what happened when the row has no sentence', () => {
    expect(auditSentence({ summary: '', action: 'delete', entityType: 'asset' }, 'fr')).toBe(
      'Suppression · Actif',
    );
  });
});
