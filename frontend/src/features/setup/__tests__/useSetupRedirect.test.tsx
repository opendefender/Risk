// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1917 — sign-in and register send to /setup while no administrator exists,
// and fail open when the question cannot be answered.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router';

// The sign-in screen also asks for the configured OAuth2 providers (#1863).
// Only the setup status call is under test: route the others to an empty answer.
const get = vi.fn();
const statusCalls = () => get.mock.calls.filter(([url]) => url === '/setup/status');
vi.mock('../../../lib/api', () => ({
  api: {
    get: (url: string, ...rest: unknown[]) =>
      url === '/setup/status' ? get(url, ...rest) : Promise.resolve({ data: { providers: [] } }),
    post: vi.fn(),
    defaults: { baseURL: '' },
  },
}));
vi.mock('../../auth/authService', () => ({
  challengeMFA: vi.fn(),
  setupMFA: vi.fn(),
  verifyMFA: vi.fn(),
  requestPasswordReset: vi.fn(),
  checkPassword: () => new Promise<never>(() => {}),
  configuredOAuthProviders: () => Promise.resolve<string[]>([]),
}));
vi.mock('../../../hooks/useAuthStore', () => {
  const state = { user: undefined, login: vi.fn(), adoptSession: vi.fn() };
  const useAuthStore = (sel?: (s: typeof state) => unknown) => (sel ? sel(state) : state);
  useAuthStore.getState = () => state;
  return { useAuthStore };
});

import { AuthScreen } from '../../auth/AuthScreen';

function renderAt(path: '/login' | '/register') {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <Routes>
        <Route path="/login" element={<AuthScreen initialView="login" />} />
        <Route path="/register" element={<AuthScreen initialView="register" />} />
        <Route path="/setup" element={<div data-testid="setup-page" />} />
      </Routes>
    </MemoryRouter>,
  );
}

beforeEach(() => {
  get.mockReset();
});

describe('sign-in and register redirect while setup is open', () => {
  it('goes to /setup from /login when needs_setup is true', async () => {
    get.mockResolvedValue({ data: { needs_setup: true } });
    renderAt('/login');
    expect(await screen.findByTestId('setup-page')).toBeTruthy();
    expect(statusCalls()).toHaveLength(1);
  });

  it('goes to /setup from /register when needs_setup is true', async () => {
    get.mockResolvedValue({ data: { needs_setup: true } });
    renderAt('/register');
    expect(await screen.findByTestId('setup-page')).toBeTruthy();
  });

  it('stays on /login when needs_setup is false', async () => {
    get.mockResolvedValue({ data: { needs_setup: false } });
    renderAt('/login');
    await waitFor(() => expect(statusCalls()).toHaveLength(1));
    expect(screen.getByTestId('login-submit')).toBeTruthy();
    expect(screen.queryByTestId('setup-page')).toBeNull();
  });

  it('fails open: stays on /login when the status call fails', async () => {
    get.mockRejectedValue(new Error('network down'));
    renderAt('/login');
    await waitFor(() => expect(statusCalls()).toHaveLength(1));
    expect(screen.getByTestId('login-submit')).toBeTruthy();
    expect(screen.queryByTestId('setup-page')).toBeNull();
  });

  it('fails open on a malformed answer', async () => {
    get.mockResolvedValue({ data: {} });
    renderAt('/login');
    await waitFor(() => expect(statusCalls()).toHaveLength(1));
    expect(screen.getByTestId('login-submit')).toBeTruthy();
  });
});
