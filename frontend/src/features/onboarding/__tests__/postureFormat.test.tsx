// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1849 — the posture reveal printed "1 critical · 1 medium · 2 low" on a French
// screen, "1 contrôles" in the singular, and "2.2% de couverture" next to a big
// "2". Each figure now reads in the reader's language, and the coverage is the
// same string as on every other screen.

import { describe, it, expect, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';

import { PosturePage } from '../PosturePage';
import type { PostureSummary } from '../../../services/activationService';

let posture: PostureSummary;

vi.mock('../useActivation', () => ({
  usePosture: () => ({ data: posture, isLoading: false, isError: false }),
  useOnboardingState: () => ({ data: undefined }),
  useCountUp: (v: number) => v,
  usePrefersReducedMotion: () => true,
}));

const plain = (s: string | null) => (s ?? '').replace(/[\u00a0\u202f]/g, ' ');

function renderPosture(over: Partial<PostureSummary> = {}) {
  posture = {
    risks: { total: 4, by_level: { critical: 1, medium: 1, low: 2 } },
    controls: { frameworks: 1, total: 47, implemented: 1, not_applicable: 1, in_progress: 0 },
    coverage_percent: 2.2,
    top_risks: [],
    residual_formula_version: 'v1',
    generated_at: '2026-12-28T00:00:00Z',
    first_reveal: false,
    ...over,
  };
  return render(
    <MemoryRouter>
      <PosturePage />
    </MemoryRouter>,
  );
}

describe('PosturePage figures (#1849)', () => {
  it('names the levels in French, with their plural', () => {
    renderPosture();
    const risks = screen.getByTestId('posture-risk-count');
    expect(risks).toHaveTextContent('1 critique · 1 modéré · 2 faibles');
    expect(risks).not.toHaveTextContent('critical');
  });

  it('agrees the controls count with its number', () => {
    renderPosture();
    expect(screen.getByTestId('posture-coverage')).toHaveTextContent(
      '1 contrôle mis en œuvre sur 46 applicables',
    );
  });

  it('prints the coverage once, the same way in the figure and the label', () => {
    renderPosture();
    const text = plain(screen.getByTestId('posture-coverage').textContent);
    expect(text).toContain('2,2 %2,2 % de couverture');
    expect(text).not.toContain('2.2%');
  });

  it('agrees the risk count with its number', () => {
    renderPosture({ risks: { total: 1, by_level: { high: 1 } } });
    const risks = screen.getByTestId('posture-risk-count');
    expect(risks).toHaveTextContent('1 risque dans votre registre');
    expect(risks).toHaveTextContent('1 élevé');
  });
});
