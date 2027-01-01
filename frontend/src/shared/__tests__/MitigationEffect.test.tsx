// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #2037: the score said "applied mitigations remove 19.9 points" with no
// mitigation at all. An expected reduction never reads as an achieved one.

import { afterEach, describe, expect, it } from 'vitest';
import { cleanup, render, screen } from '@testing-library/react';

import { MitigationEffect } from '../MitigationEffect';
import { useUIStore } from '../../store/uiStore';
import type { Score, ScoreMitigation } from '../../services/scoreService';

function score(residual: number, mitigation?: Partial<ScoreMitigation>): Score {
  return {
    scope: 'tenant',
    measured: true,
    value: residual,
    band: 'high',
    band_label_i18n_key: 'score.band.high',
    inherent: 68.6,
    inherent_band: 'high',
    residual,
    residual_band: 'high',
    mitigation_effectiveness: 0,
    computed_at: '2027-01-01T12:00:00.000Z',
    formula_version: '2.4',
    inputs: {},
    breakdown: [],
    mitigation: mitigation && {
      finished_plans: 0,
      total_plans: 0,
      planned_effectiveness: 0.29,
      planned_residual: 48.7,
      planned_residual_band: 'medium',
      undeclared_risks: 0,
      assumed_effectiveness: 0.9,
      unplanned_risks: 0,
      ...mitigation,
    },
  };
}

const panel = () => screen.getByTestId('mitigation-effect');

describe('MitigationEffect', () => {
  afterEach(() => {
    cleanup();
    useUIStore.setState({ lang: 'fr' });
  });

  it('no plan: nothing is removed, and the declared figure is only expected', () => {
    render(<MitigationEffect score={score(68.6, {})} />);
    expect(panel()).toHaveTextContent("Aucun plan de traitement : rien n'est retiré du score.");
    expect(screen.queryByTestId('mitigation-achieved')).toBeNull();
    const planned = screen.getByTestId('mitigation-planned');
    expect(planned).toHaveTextContent('Réduction prévue');
    expect(planned).toHaveTextContent('−19,9 pts');
    expect(planned).toHaveTextContent('score à 48,7');
    expect(panel()).not.toHaveTextContent('appliqué');
  });

  it('none finished: says so with the count', () => {
    render(<MitigationEffect score={score(68.6, { total_plans: 3 })} />);
    expect(panel()).toHaveTextContent("Aucun des 3 plans de traitement n'est terminé");
    expect(screen.queryByTestId('mitigation-achieved')).toBeNull();
  });

  it('some finished: achieved and expected side by side', () => {
    render(<MitigationEffect score={score(60, { finished_plans: 1, total_plans: 3 })} />);
    expect(panel()).toHaveTextContent('1 plan de traitement terminé sur 3.');
    expect(screen.getByTestId('mitigation-achieved')).toHaveTextContent('−8,6 pts');
    expect(screen.getByTestId('mitigation-planned')).toHaveTextContent('−19,9 pts');
  });

  it('all finished: no expected line left', () => {
    render(<MitigationEffect score={score(48.7, { finished_plans: 2, total_plans: 2 })} />);
    expect(panel()).toHaveTextContent('Les 2 plans de traitement sont terminés.');
    expect(screen.getByTestId('mitigation-achieved')).toHaveTextContent('−19,9 pts');
    expect(screen.queryByTestId('mitigation-planned')).toBeNull();
  });

  // The live case: the only plan is finished, and other risks declare a
  // reduction nobody planned. "Once every mitigation is finished" would be false.
  it('all finished but reductions left without a plan: names those risks', () => {
    render(
      <MitigationEffect
        score={score(60, { finished_plans: 1, total_plans: 1, unplanned_risks: 2 })}
      />,
    );
    const planned = screen.getByTestId('mitigation-planned');
    expect(planned).toHaveTextContent('Compte 2 risques qui déclarent une réduction sans');
    expect(planned).not.toHaveTextContent('Quand tous les plans');
  });

  it('finished without effect: shows 0, not a minus sign', () => {
    render(
      <MitigationEffect
        score={score(68.6, { finished_plans: 1, total_plans: 1, planned_residual: 68.6 })}
      />,
    );
    expect(screen.getByTestId('mitigation-achieved')).toHaveTextContent(/0,0 pts/);
    expect(screen.getByTestId('mitigation-achieved')).not.toHaveTextContent('−');
  });

  it('unreadable plans: unknown, never "no plan"', () => {
    render(<MitigationEffect score={score(68.6)} />);
    expect(panel()).toHaveTextContent("n'a pas pu être lu");
    expect(panel()).not.toHaveTextContent('Aucun plan');
  });

  it('names the assumption behind an undeclared effectiveness, in English too', () => {
    useUIStore.setState({ lang: 'en' });
    render(<MitigationEffect score={score(68.6, { total_plans: 1, undeclared_risks: 1 })} />);
    expect(panel()).toHaveTextContent('The mitigation is not finished');
    expect(panel()).toHaveTextContent('it is estimated at 90%');
    expect(panel()).toHaveTextContent('Expected reduction');
  });
});
