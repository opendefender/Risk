// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1333 — a figure the member's role cannot read says so. Before, the counters
// showed a dash next to "no critical incident", which reads as good news, and
// the exposure card stayed on its skeleton after the server's refusal.

import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useAuthStore } from '../../../hooks/useAuthStore';
import { useUIStore } from '../../../store/uiStore';

const calls = vi.hoisted(() => [] as string[]);

vi.mock('../../../lib/api', () => ({
  api: {
    get: (url: string) => {
      calls.push(url);
      return Promise.resolve({ data: url === '/stats' ? { critical_live: 9 } : {} });
    },
    post: () => Promise.resolve({ data: {} }),
    interceptors: { request: { use: () => 0 }, response: { use: () => 0 } },
  },
  onMFARequired: () => () => undefined,
}));

import { CounterList } from '../console/CounterList';
import { ExposureCard } from '../console/ExposureCard';

type StoreUser = NonNullable<ReturnType<typeof useAuthStore.getState>['user']>;

const signIn = (permissions: string[]) =>
  useAuthStore.setState({
    user: { id: 'u1', email: 'u@example.test', role: 'user', permissions } as unknown as StoreUser,
  });

const show = () =>
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <MemoryRouter>
        <CounterList variant="rssi" />
        <ExposureCard />
      </MemoryRouter>
    </QueryClientProvider>,
  );

describe('figures and the member role', () => {
  beforeEach(() => {
    calls.length = 0;
    useUIStore.setState({ lang: 'fr' });
  });

  it('says a figure is out of reach, without a value, a claim or a link', async () => {
    signIn(['dashboards:read']);
    show();
    await waitFor(() =>
      expect(screen.getByTestId('dash-counter-critical-risks')).toHaveTextContent('9'),
    );
    for (const key of ['kev', 'incidents', 'coverage']) {
      const row = screen.getByTestId(`dash-counter-${key}`);
      expect(row).toHaveTextContent('Votre rôle n’y a pas accès');
      expect(row.tagName).not.toBe('A');
    }
    expect(screen.queryByText('aucun critique')).not.toBeInTheDocument();
    expect(screen.getAllByText('Votre rôle n’y a pas accès')).toHaveLength(4);
    expect(calls).not.toContain('/analytics/financial');
  });

  it('keeps the linked figures for a role that can read them', () => {
    signIn(['vulnerabilities:read', 'incidents:read', 'compliance:controls:read', 'risks:read']);
    show();
    expect(screen.getByTestId('dash-counter-kev').tagName).toBe('A');
    expect(screen.getByTestId('dash-counter-incidents').tagName).toBe('A');
    expect(screen.getByTestId('dash-counter-coverage').tagName).toBe('A');
    expect(screen.queryByText('Votre rôle n’y a pas accès')).not.toBeInTheDocument();
  });
});
