// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

/** @vitest-environment jsdom */
// #1863: the live score in "Nouveau risque" stayed at 2,5/30 whatever the
// pickers said. This drives the real preview hook against a stubbed endpoint.
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { vi, describe, it, expect, beforeEach } from 'vitest';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useUIStore } from '../../../store/uiStore';

const createRiskMock = vi.fn<(payload: unknown) => Promise<{ id: string; title: string }>>(() =>
  Promise.resolve({ id: 'r1', title: 'Fuite de données API' }),
);
const fetchAssetsMock = vi.fn(() => Promise.resolve());
const assetList = vi.hoisted(() => ({
  current: [] as { id: string; name: string }[],
}));
const suggestions = vi.hoisted(() => ({ current: undefined as unknown }));

vi.mock('../../../hooks/useAssetStore', () => ({
  useAssetStore: () => ({
    assets: assetList.current,
    fetchAssets: fetchAssetsMock,
    isLoading: false,
  }),
}));

vi.mock('../../../services/riskService', async () => {
  const actual = await vi.importActual<typeof import('../../../services/riskService')>(
    '../../../services/riskService',
  );
  return {
    ...actual,
    riskService: {
      ...actual.riskService,
      createRisk: (payload: unknown) => createRiskMock(payload),
    },
  };
});

vi.mock('../useTaxonomy', () => ({
  CATEGORIES_KEY: ['risk-categories'],
  IMPORTED_FRAMEWORKS_KEY: ['compliance', 'frameworks', 'imported'],
  useRiskCategories: () => ({ data: [{ id: 'cat-1', name: 'Cyber' }] }),
  useImportedFrameworks: () => ({ data: [] }),
  useFrameworkControls: () => ({ data: [] }),
}));

vi.mock('../useRiskRegisterData', () => ({
  useRegisterMembers: () => ({
    members: [{ user_id: 'u1', email: 'aicha@acme.test', full_name: 'Aïcha Diallo' }],
    isLoading: false,
    isError: false,
  }),
}));

vi.mock('../../onboarding/useActivation', () => ({
  useOnboardingSuggestions: () => ({ data: suggestions.current }),
  useInvalidateActivation: () => vi.fn(),
}));

const post = vi.hoisted(() =>
  vi.fn((_url: string, body: { probability: number; impact: number }) =>
    Promise.resolve({
      data: {
        risk_score: Math.round(body.probability * body.impact * 100) / 100,
        risk_criticality: 'medium',
      },
    }),
  ),
);
vi.mock('../../../lib/api', async () => {
  const actual = await vi.importActual<typeof import('../../../lib/api')>('../../../lib/api');
  return { ...actual, api: { ...actual.api, post } };
});

vi.mock('sonner', () => ({
  toast: Object.assign(vi.fn(), { success: vi.fn(), error: vi.fn(), warning: vi.fn() }),
}));

import { CreateRiskModal } from '../CreateRiskModal';

function setRange(id: string, value: string) {
  fireEvent.change(document.getElementById(id) as HTMLInputElement, { target: { value } });
}

describe('CreateRiskModal live score', () => {
  beforeEach(() => {
    post.mockClear();
    assetList.current = [];
    suggestions.current = undefined;
    useUIStore.setState({ lang: 'fr' });
  });

  it('follows probability and impact', async () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
      <QueryClientProvider client={queryClient}>
        <CreateRiskModal isOpen onClose={vi.fn()} onCreated={vi.fn()} />
      </QueryClientProvider>,
    );
    const card = screen.getByTestId('create-risk-score');
    await waitFor(() => expect(card).toHaveTextContent('2,5/30'), { timeout: 3000 });

    // Continuous scales since #1868: P 0-1, I 0-10, the Score Engine's ranges.
    setRange('create-risk-probability', '0.9');
    await waitFor(() => expect(card).toHaveTextContent('4,5/30'), { timeout: 3000 });

    setRange('create-risk-impact', '9');
    await waitFor(() => expect(card).toHaveTextContent('8,1/30'), { timeout: 3000 });
    expect(post).toHaveBeenLastCalledWith(
      '/score/preview',
      expect.objectContaining({ probability: 0.9, impact: 9 }),
      expect.anything(),
    );
  });

  it('shows a failed preview as a failure, never as the previous score', async () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
      <QueryClientProvider client={queryClient}>
        <CreateRiskModal isOpen onClose={vi.fn()} onCreated={vi.fn()} />
      </QueryClientProvider>,
    );
    const card = screen.getByTestId('create-risk-score');
    await waitFor(() => expect(card).toHaveTextContent('2,5/30'), { timeout: 3000 });

    post.mockImplementationOnce(() => Promise.reject(new Error('HTTP 500')));
    const user = userEvent.setup();
    setRange('create-risk-probability', '0.9');

    expect(
      await screen.findByTestId('create-risk-score-error', {}, { timeout: 3000 }),
    ).toBeInTheDocument();
    expect(card).not.toHaveTextContent('2,5/30');

    // Retrying reaches the server again and shows the current values.
    await user.click(screen.getByRole('button', { name: 'Réessayer' }));
    await waitFor(() => expect(card).toHaveTextContent('4,5/30'), { timeout: 3000 });
  });
});
