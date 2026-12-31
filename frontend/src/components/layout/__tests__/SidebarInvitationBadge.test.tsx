// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1333 — the count of waiting invitations sits on Settings, which everyone can
// open, while the invitations themselves are for administrators. The counts
// endpoint answers every member, so the shell must not repeat the figure to
// someone who cannot act on it. The real auth store is seeded, not stubbed.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { useAuthStore } from '../../../hooks/useAuthStore';
import { useUIStore } from '../../../store/uiStore';

const get = vi.hoisted(() => vi.fn());
vi.mock('../../../lib/api', () => ({
  api: { get, interceptors: { request: { use: () => 0 }, response: { use: () => 0 } } },
  onMFARequired: () => () => undefined,
}));

import { Sidebar } from '../Sidebar';

type StoreUser = NonNullable<ReturnType<typeof useAuthStore.getState>['user']>;

function renderAs(permissions: string[]) {
  useAuthStore.setState({
    user: { id: 'u-1', full_name: 'A', role: '', tenant_id: 'org-1', permissions } as StoreUser,
  });
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <MemoryRouter>
        <Sidebar />
      </MemoryRouter>
    </QueryClientProvider>,
  );
  return client;
}

describe('waiting invitations in the main menu', () => {
  beforeEach(() => {
    useUIStore.setState({ lang: 'en', sidebarCollapsed: false });
    get.mockImplementation((url: string) =>
      Promise.resolve({ data: url === '/organization/counts' ? { pending_invitations: 3 } : {} }),
    );
  });

  it('shows an administrator how many are waiting', async () => {
    renderAs(['*']);
    expect(await screen.findByTestId('nav-badge-settings')).toHaveTextContent('3');
  });

  it('says nothing to a member, even once the count is in', async () => {
    const client = renderAs(['risks:read']);
    await waitFor(() =>
      expect(
        JSON.stringify(
          client
            .getQueryCache()
            .getAll()
            .map((q) => q.state.data),
        ),
      ).toContain('"pending_invitations":3'),
    );
    expect(screen.queryByTestId('nav-badge-settings')).not.toBeInTheDocument();
  });
});
