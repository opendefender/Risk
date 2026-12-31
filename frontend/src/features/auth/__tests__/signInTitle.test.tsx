// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1333 — sign-in names what it is instead of greeting, and a successful sign-in
// goes to the product without a toast.

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';

import { useUIStore } from '../../../store/uiStore';

const navigate = vi.fn();
const login = vi.fn();
const toast = vi.hoisted(() => Object.assign(vi.fn(), { success: vi.fn(), error: vi.fn() }));

vi.mock('sonner', () => ({ toast }));
vi.mock('react-router', async () => {
  const actual = await vi.importActual<typeof import('react-router')>('react-router');
  return { ...actual, useNavigate: () => navigate };
});
vi.mock('../../../lib/api', () => ({ api: { post: vi.fn(), defaults: { baseURL: '' } } }));
vi.mock('../../../hooks/useAuthStore', () => {
  const state = { user: undefined, login: (...a: unknown[]) => login(...a) };
  const useAuthStore = (sel?: (s: typeof state) => unknown) => (sel ? sel(state) : state);
  useAuthStore.getState = () => state;
  return { useAuthStore };
});

import { AuthScreen } from '../AuthScreen';

const renderSignIn = () =>
  render(
    <MemoryRouter>
      <AuthScreen initialView="login" />
    </MemoryRouter>,
  );

beforeEach(() => {
  vi.clearAllMocks();
});

afterEach(() => {
  useUIStore.getState().setLang('fr');
});

describe('sign-in screen (#1333)', () => {
  it.each([
    ['fr', 'Connexion à OpenDefender Risk'],
    ['en', 'Sign in to OpenDefender Risk'],
  ] as const)('is titled in %s', (lang, title) => {
    useUIStore.getState().setLang(lang);
    renderSignIn();
    expect(screen.getByRole('heading', { level: 1, name: title })).toBeInTheDocument();
  });

  it('lands after a sign-in without a greeting toast', async () => {
    const user = userEvent.setup();
    login.mockResolvedValue({ status: 'authenticated' });
    renderSignIn();
    await user.type(screen.getByTestId('login-email'), 'alix@example.com');
    await user.type(screen.getByTestId('login-password'), 'MotDePasse2026!');
    await user.click(screen.getByTestId('login-submit'));

    await waitFor(() => expect(navigate).toHaveBeenCalled());
    expect(toast.success).not.toHaveBeenCalled();
    expect(toast).not.toHaveBeenCalled();
  });
});
