// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1333 — the shell's "new risk" is a quiet entry: the accent fill is left to the
// screen's primary action. The permission gate, the action and the tour anchor
// are unchanged. The real auth store is seeded, not stubbed.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { useAuthStore } from '../../../hooks/useAuthStore';
import { useUIStore } from '../../../store/uiStore';
import { Sidebar } from '../Sidebar';

type StoreUser = NonNullable<ReturnType<typeof useAuthStore.getState>['user']>;

function signIn(permissions: string[]) {
  useAuthStore.setState({
    user: {
      id: 'u-1',
      email: 'a@example.test',
      username: 'a',
      full_name: 'A',
      role: '',
      tenant_id: 'org-1',
      business_role: '',
      permissions,
    } as unknown as StoreUser,
  });
}

function renderSidebar() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter>
        <Sidebar />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

describe('Sidebar new risk entry (#1333)', () => {
  beforeEach(() => {
    useUIStore.setState({ lang: 'en', sidebarCollapsed: false });
  });

  it.each([false, true])('opens the form without an accent fill (collapsed: %s)', async (rail) => {
    useUIStore.setState({ sidebarCollapsed: rail });
    signIn(['risks:create']);
    const open = vi.fn();
    window.addEventListener('openrisk:new-risk', open);
    renderSidebar();

    const entry = screen.getByRole('button', { name: 'New risk' });
    expect(entry).toHaveAttribute('data-tour', 'new-risk');
    expect(entry.className).not.toContain('accent');
    expect(entry.getAttribute('style') ?? '').not.toContain('accent');

    await userEvent.click(entry);
    expect(open).toHaveBeenCalledTimes(1);
    window.removeEventListener('openrisk:new-risk', open);
  });

  it('is absent for a member who may not create a risk', () => {
    signIn(['risks:read']);
    renderSidebar();
    expect(screen.queryByRole('button', { name: 'New risk' })).not.toBeInTheDocument();
  });
});
