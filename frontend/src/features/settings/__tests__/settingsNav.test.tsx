// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1333 — the settings menu offers no page the server will refuse.

import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { useAuthStore } from '../../../hooks/useAuthStore';
import SettingsNav from '../SettingsNav';

vi.mock('../../billing/useEntitlements', () => ({ useIsSelfHosted: () => true }));

const signIn = (role: string, permissions: string[] = []) =>
  useAuthStore.setState({
    user: { id: 'u1', email: 'u@example.test', role, permissions } as never,
  });
const show = () =>
  render(
    <MemoryRouter initialEntries={['/settings']}>
      <SettingsNav backTo="/" collapsed={false} pendingInvitations={0} />
    </MemoryRouter>,
  );

describe('SettingsNav', () => {
  beforeEach(() => useAuthStore.setState({ user: null } as never));

  it('hides members and deletion from a simple member', () => {
    signIn('user');
    show();
    expect(screen.getByTestId('settings-tab-profile')).toBeInTheDocument();
    expect(screen.queryByTestId('settings-tab-members')).toBeNull();
    expect(screen.queryByTestId('settings-tab-danger')).toBeNull();
  });

  it('shows them to an administrator', () => {
    signIn('admin', ['*']);
    show();
    expect(screen.getByTestId('settings-tab-members')).toBeInTheDocument();
    expect(screen.getByTestId('settings-tab-danger')).toBeInTheDocument();
  });
});
