// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { StrictMode } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import axe from 'axe-core';

const get = vi.fn();
const post = vi.fn();
vi.mock('../../../lib/api', () => ({
  api: { get: (...a: unknown[]) => get(...a), post: (...a: unknown[]) => post(...a) },
}));

const session = { isAuthenticated: true, user: { email: 'a$&wa@example.test' } };
vi.mock('../../../hooks/useAuthStore', () => ({
  useAuthStore: (sel: (s: typeof session) => unknown) => sel(session),
}));

import { useUIStore } from '../../../store/uiStore';
import { VerifyEmailBanner } from '../VerifyEmailBanner';
import { VerifyEmailScreen } from '../VerifyEmailScreen';

const refusal = (status: number, data: unknown) =>
  Object.assign(new Error('refused'), { isAxiosError: true, response: { status, data } });

function mount(url: string) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <StrictMode>
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={[url]}>
          <Routes>
            <Route path="/" element={<VerifyEmailBanner />} />
            <Route path="/verify-email" element={<VerifyEmailScreen />} />
            <Route path="/login" element={<div>login page</div>} />
            <Route path="/settings/profile" element={<div>profile page</div>} />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>
    </StrictMode>,
  );
}

beforeEach(() => {
  get.mockReset().mockResolvedValue({ data: { email_verified: false } });
  post.mockReset();
  session.isAuthenticated = true;
  useUIStore.getState().setLang('en');
});

describe('VerifyEmailBanner', () => {
  it('names the address and what waits for it, with no accessibility violation', async () => {
    const { container } = mount('/');
    expect(await screen.findByTestId('verify-email-banner')).toHaveTextContent(
      'Confirm your address a$&wa@example.test to invite colleagues, export your data and create API tokens.',
    );
    const { violations } = await axe.run(container, {
      rules: { 'color-contrast': { enabled: false }, region: { enabled: false } },
    });
    expect(violations).toEqual([]);
  });

  it.each([
    ['confirmed', () => get.mockResolvedValue({ data: { email_verified: true } })],
    ['not reported by an older server', () => get.mockResolvedValue({ data: {} })],
    ['unreadable', () => get.mockRejectedValue(refusal(500, {}))],
  ])('shows nothing when the state is %s', async (_, arrange) => {
    arrange();
    mount('/');
    await waitFor(() => expect(get).toHaveBeenCalled());
    await new Promise((r) => setTimeout(r, 20));
    expect(screen.queryByTestId('verify-email-banner')).toBeNull();
  });

  it('sends another link in the reader’s language', async () => {
    post.mockResolvedValue({ data: { status: 'sent' } });
    useUIStore.getState().setLang('fr');
    mount('/');
    await userEvent.click(await screen.findByTestId('verify-email-resend'));
    expect(await screen.findByText(/valable 24 heures/)).toHaveAttribute('role', 'status');
    expect(post).toHaveBeenCalledWith('/auth/email/verify/resend', { locale: 'fr' });
  });

  it('says when too many links were asked for', async () => {
    post.mockRejectedValue(refusal(429, { code: 'rate_limited' }));
    mount('/');
    await userEvent.click(await screen.findByTestId('verify-email-resend'));
    expect(await screen.findByRole('alert')).toHaveTextContent('Try again in an hour');
  });

  it('goes away when the server answers that the address is confirmed', async () => {
    post.mockResolvedValue({ data: { status: 'confirmed' } });
    mount('/');
    await userEvent.click(await screen.findByTestId('verify-email-resend'));
    await waitFor(() => expect(screen.queryByTestId('verify-email-banner')).toBeNull());
  });

  it('leads to the profile to correct a mistyped address', async () => {
    mount('/');
    await userEvent.click(await screen.findByRole('button', { name: 'Correct the address' }));
    expect(screen.getByText('profile page')).toBeInTheDocument();
  });
});

describe('VerifyEmailScreen', () => {
  it('confirms once, even when effects run twice', async () => {
    post.mockResolvedValue({ data: { status: 'confirmed' } });
    mount('/verify-email?token=abc');
    expect(screen.getByTestId('verify-email-loading')).toBeInTheDocument();
    expect(await screen.findByText('Email address confirmed')).toBeInTheDocument();
    expect(post).toHaveBeenCalledTimes(1);
    expect(post).toHaveBeenCalledWith('/auth/email/verify', { token: 'abc', locale: 'en' });
    expect(screen.getByTestId('verify-email-cta')).toHaveTextContent('Continue');
  });

  it('offers another link when this one is spent', async () => {
    post.mockRejectedValueOnce(refusal(400, { code: 'invalid_token' }));
    mount('/verify-email?token=abc');
    expect(await screen.findByText('This link is no longer valid')).toBeInTheDocument();
    post.mockResolvedValue({ data: { status: 'sent' } });
    await userEvent.click(screen.getByTestId('verify-email-resend'));
    expect(await screen.findByText(/valid for 24 hours/)).toBeInTheDocument();
  });

  it('says the address is confirmed when a used link is opened again', async () => {
    get.mockResolvedValue({ data: { email_verified: true } });
    post.mockRejectedValue(refusal(400, { code: 'invalid_token' }));
    mount('/verify-email?token=abc');
    expect(await screen.findByText('Email address confirmed')).toBeInTheDocument();
    expect(screen.queryByTestId('verify-email-resend')).toBeNull();
  });

  it('sends a signed-out reader to sign in, where the banner waits', async () => {
    session.isAuthenticated = false;
    post.mockRejectedValue(refusal(400, { code: 'invalid_token' }));
    mount('/verify-email?token=abc');
    await userEvent.click(await screen.findByRole('button', { name: 'Sign in' }));
    expect(screen.getByText('login page')).toBeInTheDocument();
    expect(get).not.toHaveBeenCalled();
  });

  it('treats a link without a token as invalid and does not call the server', async () => {
    mount('/verify-email');
    expect(await screen.findByText('This link is no longer valid')).toBeInTheDocument();
    expect(post).not.toHaveBeenCalled();
  });

  it('does not call a server failure an invalid link', async () => {
    post.mockRejectedValue(refusal(500, { code: 'internal' }));
    mount('/verify-email?token=abc');
    expect(await screen.findByText('Confirmation failed')).toBeInTheDocument();
  });
});
