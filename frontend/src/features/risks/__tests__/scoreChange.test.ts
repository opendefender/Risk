// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest';
import en from '../../../locales/en.json';
import fr from '../../../locales/fr.json';
import { translate } from '../../../i18n/translate';
import { scoreChangeText, type ScoredRisk } from '../scoreChange';

const text = (before: ScoredRisk, after: ScoredRisk | undefined, lang: 'fr' | 'en' = 'fr') =>
  scoreChangeText(before, after, (k, params) => translate({ fr, en }, lang, k, { params }), lang);

describe('#1976 — what a saved risk says about its score', () => {
  it('gives both scores and the reason', () => {
    const after = { score: 24.2, assets: [{ id: 'a', criticality: 'CRITICAL' }] };
    expect(text({ score: 8.1, assets: [] }, after)).toBe('Score 8,1 → 24,2 : actif critique lié');
    expect(text({ score: 8.1, assets: [] }, after, 'en')).toBe(
      'Score 8.1 → 24.2: critical asset linked',
    );
  });

  it('gives every reason', () => {
    expect(
      text(
        { score: 8, probability: 0.8, impact: 5, assets: [{ id: 'a' }] },
        { score: 3, probability: 0.3, impact: 6, assets: [] },
      ),
    ).toBe('Score 8,0 → 3,0 : actif détaché, probabilité abaissée, impact relevé');
  });

  it('says nothing when the score did not visibly move or is unknown', () => {
    expect(text({ score: 8.11 }, { score: 8.12, impact: 3 })).toBeNull();
    expect(text({ score: 8 }, undefined)).toBeNull();
    expect(text({}, { score: 3 })).toBeNull();
  });

  it('invents no reason: assets missing from the answer are not "unlinked"', () => {
    expect(text({ score: 8, assets: [{ id: 'a' }] }, { score: 4 })).toBe('Score 8,0 → 4,0');
  });
});
