// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1863: the login screen shows a social sign-in button only for a provider the
// backend lists as configured. It used to show all three everywhere, and each
// failed with "not configured".

import { describe, expect, it, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router';

const get = vi.fn();

vi.mock('../../../lib/api', () => ({
  api: { post: vi.fn(), get: (...a: unknown[]) => get(...a), defaults: { baseURL: '' } },
}));
vi.mock('../authService', () => ({
  challengeMFA: vi.fn(),
  setupMFA: vi.fn(),
  verifyMFA: vi.fn(),
  // SAML (#1045) reads the list on its own; it stays off in these tests.
  configuredOAuthProviders: () => Promise.resolve([]),
  providerSignInUrl: (provider: string, lang: string) =>
    `/auth/oauth2/login/${provider}?lang=${lang}`,
}));
vi.mock('../../../hooks/useAuthStore', () => {
  const state = { user: undefined, login: vi.fn() };
  const useAuthStore = (sel?: (s: typeof state) => unknown) => (sel ? sel(state) : state);
  useAuthStore.getState = () => state;
  return { useAuthStore };
});

import { AuthScreen } from '../AuthScreen';

function renderLogin() {
  return render(
    <MemoryRouter initialEntries={['/login']}>
      <AuthScreen />
    </MemoryRouter>,
  );
}

describe('social sign-in buttons', () => {
  beforeEach(() => vi.clearAllMocks());

  it('shows only the providers the backend lists', async () => {
    get.mockResolvedValue({ data: { providers: ['github'] } });
    renderLogin();
    expect(await screen.findByTestId('oauth-github')).toBeInTheDocument();
    expect(get).toHaveBeenCalledWith('/auth/oauth2/providers');
    expect(screen.queryByTestId('oauth-google')).toBeNull();
    expect(screen.queryByTestId('oauth-azure')).toBeNull();
  });

  it('shows no button and no divider when none is configured', async () => {
    get.mockResolvedValue({ data: { providers: [] } });
    const { container } = renderLogin();
    await waitFor(() => expect(get).toHaveBeenCalled());
    expect(screen.queryByTestId(/^oauth-/)).toBeNull();
    expect(container.textContent).not.toMatch(/continuer avec|continue with/i);
  });

  it('shows no button when the list cannot be read', async () => {
    get.mockRejectedValue(new Error('network'));
    renderLogin();
    await waitFor(() => expect(get).toHaveBeenCalled());
    expect(screen.queryByTestId(/^oauth-/)).toBeNull();
  });

  it('ignores a provider name it does not know', async () => {
    get.mockResolvedValue({ data: { providers: ['google', 'okta'] } });
    renderLogin();
    expect(await screen.findByTestId('oauth-google')).toBeInTheDocument();
    expect(screen.queryByTestId('oauth-okta')).toBeNull();
  });
});
