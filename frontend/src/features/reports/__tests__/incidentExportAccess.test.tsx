// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The incident CSV reads the register, so the card follows incidents:read.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { useAuthStore } from '../../../hooks/useAuthStore';
import { useUIStore } from '../../../store/uiStore';

vi.mock('../../../lib/api', () => ({
  api: {
    get: () => Promise.resolve({ data: [] }),
    interceptors: { request: { use: () => 0 }, response: { use: () => 0 } },
  },
  onMFARequired: () => () => undefined,
}));

import { ReportsScreen } from '../ReportsScreen';

const open = (permissions: string[]) => {
  useAuthStore.setState({ user: { id: 'u1', email: 'u@acme.io', permissions } as never });
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <MemoryRouter>
        <ReportsScreen />
      </MemoryRouter>
    </QueryClientProvider>,
  );
};

describe('incident export card', () => {
  beforeEach(() => useUIStore.setState({ lang: 'fr' }));

  it('is offered to a role that reads incidents', () => {
    open(['incidents:read']);
    expect(screen.getByText('Registre d’incidents')).toBeInTheDocument();
  });

  it('is not offered without incidents:read', () => {
    open(['compliance:controls:read']);
    expect(screen.queryByText('Registre d’incidents')).toBeNull();
    expect(screen.getByText('Export du registre')).toBeInTheDocument();
  });
});
