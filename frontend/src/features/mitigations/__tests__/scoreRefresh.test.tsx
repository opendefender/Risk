// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #2037: a finished mitigation lowers the score, so the score on screen has to be
// read again. Nothing did it before, and the old figure stayed.

import { beforeEach, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter, Route, Routes } from 'react-router';

import { scoreQueryKey } from '../../../hooks/useScore';
import { useAuthStore } from '../../../hooks/useAuthStore';
import { useUIStore } from '../../../store/uiStore';
import { MitigationDetailPage } from '../MitigationDetailPage';

const api = vi.hoisted(() => ({ get: vi.fn(), patch: vi.fn() }));
vi.mock('../../../lib/api', () => ({ api }));

beforeEach(() => {
  useUIStore.setState({ lang: 'fr' });
  useAuthStore.setState({ hasPermission: () => true });
  api.get.mockReset().mockResolvedValue({
    data: { items: [{ id: 'm1', title: 'Chiffrer', status: 'IN_PROGRESS' }], total: 1 },
  });
  api.patch.mockReset().mockResolvedValue({ data: {} });
});

it('finishing a mitigation makes the displayed score stale', async () => {
  const qc = new QueryClient();
  const key = scoreQueryKey('tenant');
  qc.setQueryData(key, { value: 68.6 });
  render(
    <QueryClientProvider client={qc}>
      <MemoryRouter initialEntries={['/risks/mitigations/m1']}>
        <Routes>
          <Route path="/risks/mitigations/:mitigationId" element={<MitigationDetailPage />} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
  expect(qc.getQueryState(key)?.isInvalidated).toBe(false);
  await userEvent.click(await screen.findByRole('button', { name: /Terminé/ }));
  await waitFor(() => expect(qc.getQueryState(key)?.isInvalidated).toBe(true));
});
