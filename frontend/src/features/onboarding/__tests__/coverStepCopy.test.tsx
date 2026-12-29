// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1863: the cover step announced that the framework "already covers part of
// this risk", then showed "no control mapped" and 1,9 → 1,9. The copy now
// follows the data: a coverage claim only when a control is mapped, and the
// next action when none is.

import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import type { OnboardingState, PostureRiskView } from '../../../services/activationService';
import { useUIStore } from '../../../store/uiStore';

const getPosture = vi.fn();

vi.mock('../../../services/activationService', async () => {
  const actual = await vi.importActual<typeof import('../../../services/activationService')>(
    '../../../services/activationService',
  );
  return {
    ...actual,
    activationService: {
      getState: vi.fn(),
      markCelebrated: vi.fn(),
      getOnboardingState: () =>
        Promise.resolve({
          current_step: 'cover',
          steps: ['organization', 'goal', 'framework', 'score', 'cover'],
          skipped_steps: [],
          step_index: 4,
          completed: false,
          percent: 80,
          answers: {},
          landing: '/dashboard',
        } as unknown as OnboardingState),
      saveStep: vi.fn(),
      complete: vi.fn(),
      getSuggestions: vi.fn(),
      getPosture: (...a: unknown[]) => getPosture(...a),
    },
  };
});

import { CoverStep } from '../wizard/valueSteps';

function risk(measured: boolean): PostureRiskView {
  return {
    id: 'r1',
    title: 'Panne du lien télécom',
    inherent: 1.9,
    level: 'low',
    residual: {
      inherent: 1.9,
      value: measured ? 1.2 : 1.9,
      level: 'low',
      reduction: measured ? 0.7 : 0,
      coverage: {
        measured,
        ratio: measured ? 0.5 : 0,
        effectiveness: 0,
        applicable: measured ? 2 : 0,
        total: 4,
      },
      formula_version: 'v1',
    },
  } as PostureRiskView;
}

function renderStep() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter>
        <CoverStep />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

describe('cover step copy (issue 1863)', () => {
  beforeEach(() => {
    useUIStore.getState().setLang('fr');
    getPosture.mockReset();
  });

  it('claims no coverage and names the next action when no control is mapped', async () => {
    getPosture.mockResolvedValue({ top_risks: [risk(false)] });
    renderStep();

    expect(await screen.findByTestId('cover-next-action')).toHaveTextContent('Rattacher');
    expect(screen.queryByText(/couvre(nt)? déjà/)).toBeNull();
    expect(screen.getByText('Ce qui fera baisser ce risque')).toBeInTheDocument();
    // One figure, not the same number twice.
    expect(screen.getByTestId('cover-inherent-value')).toHaveTextContent('1.9');
    expect(screen.queryByTestId('cover-residual-value')).toBeNull();
  });

  it('shows the coverage claim and both figures when controls are mapped', async () => {
    getPosture.mockResolvedValue({ top_risks: [risk(true)] });
    renderStep();

    expect(await screen.findByTestId('cover-residual-value')).toHaveTextContent('1.2');
    expect(screen.getByText('Ce que vos contrôles couvrent déjà')).toBeInTheDocument();
    expect(screen.getByText(/2 contrôle\(s\) rattaché\(s\)/)).toBeInTheDocument();
    expect(screen.queryByTestId('cover-next-action')).toBeNull();
  });
});
