// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';

import { SmartRiskFactors, SmartRiskHeadline } from '../components/SmartRiskRadar';
import { FACTOR_KEYS, type SmartRiskScore } from '../smartScoreService';
import { useUIStore } from '../../../store/uiStore';

const score = (over: Partial<SmartRiskScore> = {}): SmartRiskScore => ({
  score: 72,
  criticality: 'high',
  explanation: '',
  formula_version: 'smart-2.0.0',
  factors: FACTOR_KEYS.map((key) => {
    const measured = key !== 'financial_value';
    return {
      key,
      label: key,
      weight: measured ? 1 / 7 : 0,
      value: measured ? 0.72 : 0,
      contribution: measured ? 72 / 7 : 0,
      detail: '',
      measured,
    };
  }),
  ...over,
});

describe('SmartRiskRadar (ADR 0019)', () => {
  it('says the financial factor is not measured instead of drawing it at 0 %', () => {
    useUIStore.setState({ lang: 'fr' });
    render(
      <>
        <SmartRiskHeadline data={score()} lang="fr" />
        <SmartRiskFactors data={score()} lang="fr" />
      </>,
    );
    const row = screen.getByTestId('smart-unmeasured-financial_value');
    expect(row).toHaveTextContent('Valeur financière');
    expect(row).toHaveTextContent('Non mesuré');
    expect(screen.queryByTestId('smart-previous')).not.toBeInTheDocument();
  });

  it('gives the score of the previous method beside the new one', () => {
    useUIStore.setState({ lang: 'fr' });
    render(
      <SmartRiskHeadline
        data={score({ previous: { score: 75, criticality: 'critical' } })}
        lang="fr"
      />,
    );
    expect(screen.getByTestId('smart-previous')).toHaveTextContent(
      'Avant le changement de méthode de calcul, le score était de 75.',
    );
  });
});
