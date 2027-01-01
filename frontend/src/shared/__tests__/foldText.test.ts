// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest';
import { foldText, matchesText } from '../foldText';
import { newRiskTitle, openNewRisk, RISK_TITLE_MAX } from '../newRisk';

describe('foldText', () => {
  it('drops accents and case', () => {
    expect(foldText('Paramètres')).toBe('parametres');
    expect(foldText('CONFORMITÉ')).toBe('conformite');
  });
  it('matches every word, in any order', () => {
    expect(matchesText('conseil rapport', ['Rapport au conseil'])).toBe(true);
    expect(matchesText('rapport audit', ['Rapport au conseil'])).toBe(false);
  });
});

describe('openNewRisk', () => {
  it('carries a title the form accepts, or none', () => {
    const titles: string[] = [];
    const on = (e: Event) => titles.push(newRiskTitle(e));
    window.addEventListener('openrisk:new-risk', on);
    openNewRisk(' Panne ');
    openNewRisk();
    openNewRisk('x'.repeat(500));
    window.dispatchEvent(new Event('openrisk:new-risk'));
    window.removeEventListener('openrisk:new-risk', on);
    expect(titles).toEqual(['Panne', '', 'x'.repeat(RISK_TITLE_MAX), '']);
  });
});
