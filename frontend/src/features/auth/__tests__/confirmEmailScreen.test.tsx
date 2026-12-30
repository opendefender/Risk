// #1916 — the page behind the link mailed to the new address.

import { StrictMode } from 'react';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router';

import { ConfirmEmailScreen } from '../ConfirmEmailScreen';
import { useUIStore } from '../../../store/uiStore';

const confirmEmailChange = vi.fn();
vi.mock('../authService', async () => {
  const actual = await vi.importActual<typeof import('../authService')>('../authService');
  return { ...actual, confirmEmailChange: (...a: unknown[]) => confirmEmailChange(...a) };
});

const logout = vi.fn();
vi.mock('../../../hooks/useAuthStore', () => ({
  useAuthStore: (sel: (s: { logout: () => void }) => unknown) => sel({ logout }),
}));

function axiosError(status: number, data: unknown) {
  return Object.assign(new Error('request failed'), {
    isAxiosError: true,
    response: { status, data },
  });
}

function mount(url: string, strict = false) {
  const tree = (
    <MemoryRouter initialEntries={[url]}>
      <Routes>
        <Route path="/confirm-email" element={<ConfirmEmailScreen />} />
        <Route path="/login" element={<div>login page</div>} />
      </Routes>
    </MemoryRouter>
  );
  return render(strict ? <StrictMode>{tree}</StrictMode> : tree);
}

beforeEach(() => {
  confirmEmailChange.mockReset();
  logout.mockReset();
  useUIStore.getState().setLang('en');
});

describe('ConfirmEmailScreen', () => {
  it('shows a skeleton while confirming, then the new address and a sign-in button', async () => {
    confirmEmailChange.mockResolvedValue({ email: 'new@example.org', sessions_revoked: true });
    mount('/confirm-email?token=abc');
    expect(screen.getByTestId('confirm-email-loading')).toBeInTheDocument();
    expect(await screen.findByTestId('confirm-email-title')).toHaveTextContent(
      'Email address changed',
    );
    expect(screen.getByText(/new@example\.org/)).toBeInTheDocument();
    expect(confirmEmailChange).toHaveBeenCalledWith('abc', 'en');
    expect(logout).toHaveBeenCalledTimes(1);
    expect(screen.getByTestId('confirm-email-cta')).toHaveTextContent('Sign in');
  });

  it('says the other sessions could not be ended when sessions_revoked is false', async () => {
    confirmEmailChange.mockResolvedValue({ email: 'a$&b@example.org', sessions_revoked: false });
    mount('/confirm-email?token=abc');
    expect(await screen.findByText(/could not be ended/)).toHaveTextContent('a$&b@example.org');
    expect(logout).toHaveBeenCalledTimes(1);
    expect(screen.getByTestId('confirm-email-cta')).toHaveTextContent('Sign in');
  });

  it('shows the invalid / expired / used state', async () => {
    confirmEmailChange.mockRejectedValue(axiosError(400, { code: 'invalid_token' }));
    mount('/confirm-email?token=abc');
    expect(await screen.findByText('This link is not valid')).toBeInTheDocument();
    expect(logout).not.toHaveBeenCalled();
  });

  it('shows the taken-in-the-meantime state', async () => {
    confirmEmailChange.mockRejectedValue(axiosError(409, { code: 'email_taken' }));
    mount('/confirm-email?token=abc');
    expect(await screen.findByText('Address no longer available')).toBeInTheDocument();
  });

  it('shows a retryable error on an unexpected failure', async () => {
    confirmEmailChange.mockRejectedValue(axiosError(500, {}));
    mount('/confirm-email?token=abc');
    expect(await screen.findByText('Could not confirm')).toBeInTheDocument();
  });

  it('explains a missing token and never calls the server', () => {
    mount('/confirm-email');
    expect(screen.getByText('Link incomplete')).toBeInTheDocument();
    expect(confirmEmailChange).not.toHaveBeenCalled();
  });

  it('posts the token exactly once under strict mode', async () => {
    confirmEmailChange.mockResolvedValue({ email: 'new@example.org', sessions_revoked: true });
    mount('/confirm-email?token=abc', true);
    expect(await screen.findByText('Email address changed')).toBeInTheDocument();
    expect(confirmEmailChange).toHaveBeenCalledTimes(1);
  });
});
