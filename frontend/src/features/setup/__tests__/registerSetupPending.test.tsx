// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1917 — sign-up is refused with 403 setup_pending while the first
// administrator has not been created. The register form says so, links to
// /setup, and does not treat the 403 as a session problem.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router';

const get = vi.fn();
const post = vi.fn();
const login = vi.fn();
vi.mock('../../../lib/api', () => ({
  api: {
    get: (...a: unknown[]) => get(...a),
    post: (...a: unknown[]) => post(...a),
    defaults: { baseURL: '' },
  },
}));
vi.mock('../../auth/authService', () => ({
  challengeMFA: vi.fn(),
  setupMFA: vi.fn(),
  verifyMFA: vi.fn(),
  requestPasswordReset: vi.fn(),
  checkPassword: () => new Promise<never>(() => {}),
}));
vi.mock('../../../hooks/useAuthStore', () => {
  const state = { user: undefined, login: (...a: unknown[]) => login(...a), adoptSession: vi.fn() };
  const useAuthStore = (sel?: (s: typeof state) => unknown) => (sel ? sel(state) : state);
  useAuthStore.getState = () => state;
  return { useAuthStore };
});

import { AuthScreen } from '../../auth/AuthScreen';
import { useUIStore } from '../../../store/uiStore';

beforeEach(() => {
  get.mockReset();
  post.mockReset();
  login.mockReset();
  get.mockResolvedValue({ data: { needs_setup: false } });
  useUIStore.getState().setLang('en');
});

describe('register while setup is pending (race)', () => {
  it('shows the message and a link to /setup, and does not sign in', async () => {
    post.mockRejectedValue(
      Object.assign(new Error('refused'), {
        isAxiosError: true,
        response: { status: 403, data: { error: 'setup pending', code: 'setup_pending' } },
      }),
    );
    render(
      <MemoryRouter initialEntries={['/register']}>
        <Routes>
          <Route path="/register" element={<AuthScreen initialView="register" />} />
          <Route path="/setup" element={<div data-testid="setup-page" />} />
        </Routes>
      </MemoryRouter>,
    );
    const user = userEvent.setup();
    await user.type(screen.getByTestId('register-name'), 'Alix Mensah');
    await user.type(screen.getByTestId('register-email'), 'alix@example.com');
    await user.type(screen.getByTestId('register-password'), 'MotDePasse2026!');
    await user.click(screen.getByTestId('register-submit'));

    expect((await screen.findByTestId('auth-error')).textContent).toMatch(
      /no administrator yet: sign-up is closed/,
    );
    const link = screen.getByTestId('register-setup-link');
    expect(link.getAttribute('href')).toBe('/setup');
    expect(login).not.toHaveBeenCalled();
    await user.click(link);
    expect(await screen.findByTestId('setup-page')).toBeTruthy();
  });
});
