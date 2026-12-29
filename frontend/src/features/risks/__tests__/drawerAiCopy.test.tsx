// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1863: the treatment plan tab called the local rule-based template "AI" and
// showed "set ANTHROPIC_API_KEY" to the user. The copy now says what wrote the
// plan, in the user's terms.

import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen } from '@testing-library/react';

import { useUIStore } from '../../../store/uiStore';
import type { UiRisk } from '../riskMap';

const status = vi.hoisted(() => ({ current: { llm_enabled: false, model: '' } }));
const planResult = vi.hoisted(() => ({ current: undefined as unknown }));

vi.mock('../../ai/useAi', () => ({
  useAIStatus: () => ({ data: status.current }),
  useTreatmentPlan: () => ({
    mutate: vi.fn(),
    isPending: false,
    isError: false,
    data: planResult.current,
  }),
}));

import { DrawerAI } from '../RiskDrawerSections';

const risk = { id: 'r1', name: 'Panne du lien télécom' } as UiRisk;
const plan = {
  plan: {
    summary: 'Résumé',
    recommended_strategy: 'mitigate',
    actions: [
      { title: 'Réduire la probabilité', description: 'Second opérateur', priority: 'high' },
    ],
    rationale: 'Règles',
  },
};

describe('treatment plan tab copy (issue 1863)', () => {
  beforeEach(() => {
    useUIStore.setState({ lang: 'fr' });
    planResult.current = undefined;
  });

  it('does not promise AI when no generative model is configured', () => {
    status.current = { llm_enabled: false, model: '' };
    const { container } = render(<DrawerAI r={risk} />);
    expect(screen.getByText('Plan de traitement suggéré')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Proposer un plan/ })).toBeInTheDocument();
    expect(container.textContent).not.toMatch(/\bIA\b/);
  });

  it('keeps the AI wording when a model answers', () => {
    status.current = { llm_enabled: true, model: 'claude' };
    render(<DrawerAI r={risk} />);
    expect(screen.getByText('Plan de traitement assisté par IA')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Générer avec l’IA/ })).toBeInTheDocument();
  });

  it('names the template in plain words and never an environment variable', () => {
    status.current = { llm_enabled: false, model: '' };
    planResult.current = { ...plan, generated_by: 'template' };
    const { container } = render(<DrawerAI r={risk} />);
    expect(screen.getByTestId('treatment-plan-source')).toHaveTextContent(
      'modèle local à base de règles, sans IA générative',
    );
    expect(container.textContent).not.toContain('ANTHROPIC_API_KEY');
  });
});
