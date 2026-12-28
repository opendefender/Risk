// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1850 — the French posture read "1 critical · 1 medium · 2 low",
// "1 contrôles mis en œuvre" and "2.2% de couverture" over a big "2%".

import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';

import { useUIStore } from '../../../store/uiStore';
import type { PostureSummary } from '../../../services/activationService';

const posture = vi.hoisted(() => ({ data: undefined as unknown }));

vi.mock('../useActivation', () => ({
  usePosture: () => ({ data: posture.data, isLoading: false, isError: false }),
  useOnboardingState: () => ({ data: undefined }),
  useCountUp: (v: number) => v,
  usePrefersReducedMotion: () => true,
}));

import { PosturePage } from '../PosturePage';

function summary(over: Partial<PostureSummary> = {}): PostureSummary {
  return {
    risks: { total: 4, by_level: { critical: 1, medium: 1, low: 2 } },
    controls: { frameworks: 1, total: 46, implemented: 1, not_applicable: 1, in_progress: 0 },
    coverage_percent: 2.2222,
    top_risks: [],
    residual_formula_version: 'v1',
    generated_at: '2026-12-28T00:00:00Z',
    first_reveal: false,
    ...over,
  };
}

const flat = (s: string | null | undefined) => (s ?? '').replace(/\s/g, ' ');

function renderPosture() {
  return render(
    <MemoryRouter>
      <PosturePage />
    </MemoryRouter>,
  );
}

beforeEach(() => {
  useUIStore.setState({ lang: 'fr' });
  posture.data = summary();
});

describe('#1850 — posture reveal wording', () => {
  it('names the levels in French, singular and plural', async () => {
    renderPosture();
    const card = await screen.findByTestId('posture-risk-count');
    expect(card).toHaveTextContent('1 critique · 1 moyen · 2 faibles');
    expect(card).not.toHaveTextContent('critical');
  });

  it('agrees "contrôle" with the number implemented', async () => {
    renderPosture();
    const card = await screen.findByTestId('posture-coverage');
    expect(card).toHaveTextContent('1 contrôle mis en œuvre sur 45 applicables');
  });

  it('writes the coverage with a decimal comma, the same in the figure and the label', async () => {
    renderPosture();
    const card = await screen.findByTestId('posture-coverage');
    expect(flat(card.textContent)).toContain('2,2 %2,2 % de couverture');
    expect(flat(card.textContent)).not.toContain('2.2');
  });

  it('keeps the plural above one', async () => {
    posture.data = summary({
      controls: { frameworks: 1, total: 46, implemented: 3, not_applicable: 1, in_progress: 0 },
    });
    renderPosture();
    const card = await screen.findByTestId('posture-coverage');
    expect(card).toHaveTextContent('3 contrôles mis en œuvre sur 45 applicables');
  });

  it('reads in English when the interface is in English', async () => {
    useUIStore.setState({ lang: 'en' });
    renderPosture();
    expect(await screen.findByTestId('posture-risk-count')).toHaveTextContent(
      '1 critical · 1 medium · 2 low',
    );
    expect(flat(screen.getByTestId('posture-coverage').textContent)).toContain('2.2% coverage');
  });
});
