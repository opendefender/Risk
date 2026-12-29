// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1917 — the /setup screen: status gate, form, every error code, success.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router';

const get = vi.fn();
const post = vi.fn();
vi.mock('../../../lib/api', () => ({
  api: {
    get: (...a: unknown[]) => get(...a),
    post: (...a: unknown[]) => post(...a),
    defaults: { baseURL: '' },
  },
}));

// The meter talks to the server and loads zxcvbn; here it reports a verdict and
// shows the server assessment it was handed, so the mapping can be asserted.
vi.mock('../../auth/PasswordStrength', async () => {
  const { useEffect } = await import('react');
  return {
    PasswordStrength: ({
      onVerdict,
      override,
    }: {
      onVerdict?: (ok: boolean) => void;
      override?: { blocking?: { en: string }[] } | null;
    }) => {
      useEffect(() => onVerdict?.(true), [onVerdict]);
      return override ? (
        <ul data-testid="assessment">
          {(override.blocking ?? []).map((r) => (
            <li key={r.en}>{r.en}</li>
          ))}
        </ul>
      ) : null;
    },
  };
});

const toastInfo = vi.fn();
vi.mock('sonner', () => ({
  toast: { info: (...a: unknown[]) => toastInfo(...a), success: vi.fn(), error: vi.fn() },
}));

import { SetupScreen } from '../SetupScreen';
import { useUIStore } from '../../../store/uiStore';

function axiosError(status: number, data: unknown, headers: Record<string, string> = {}) {
  return Object.assign(new Error('request failed'), {
    isAxiosError: true,
    response: { status, data, headers },
  });
}

function renderSetup() {
  return render(
    <MemoryRouter initialEntries={['/setup']}>
      <Routes>
        <Route path="/setup" element={<SetupScreen />} />
        <Route path="/login" element={<div data-testid="login-page" />} />
      </Routes>
    </MemoryRouter>,
  );
}

async function fillAndSubmit(over: Partial<Record<string, string>> = {}) {
  const v = {
    token: 'tok-123',
    name: 'Fatou Ndiaye',
    email: 'fatou@acme.test',
    password: 'Violet-Kilimanjaro-Anchor-2026!',
    org: 'Acme',
    ...over,
  };
  const user = userEvent.setup();
  await screen.findByTestId('setup-submit');
  for (const [id, value] of [
    ['setup-token', v.token],
    ['setup-full-name', v.name],
    ['setup-email', v.email],
    ['setup-password', v.password],
    ['setup-organization', v.org],
  ] as const) {
    if (value) await user.type(screen.getByTestId(id), value);
  }
  await user.click(screen.getByTestId('setup-submit'));
}

beforeEach(() => {
  get.mockReset();
  post.mockReset();
  toastInfo.mockReset();
  get.mockResolvedValue({ data: { needs_setup: true } });
  useUIStore.getState().setLang('en');
});

describe('SetupScreen status gate', () => {
  it('shows a skeleton while asking, then the form when setup is needed', async () => {
    renderSetup();
    expect(screen.getByTestId('setup-skeleton')).toBeTruthy();
    expect(await screen.findByTestId('setup-submit')).toBeTruthy();
    expect(get).toHaveBeenCalledWith('/setup/status');
    expect(screen.getByLabelText('Setup token')).toBeTruthy();
    expect(screen.getByLabelText('Full name')).toBeTruthy();
    expect(screen.getByLabelText('Email address')).toBeTruthy();
    expect(screen.getByLabelText('Password')).toBeTruthy();
    expect(screen.getByLabelText('Organisation name')).toBeTruthy();
    // The help text says where the token is, and is tied to the field.
    expect(screen.getByLabelText('Setup token').getAttribute('aria-describedby')).toBeTruthy();
    expect(screen.getByText(/secrets\/setup_token/)).toBeTruthy();
    expect(screen.getByText(/\/app\/uploads\/\.setup\/setup_token/)).toBeTruthy();
  });

  it('sets the autocomplete attributes', async () => {
    renderSetup();
    await screen.findByTestId('setup-submit');
    expect(screen.getByTestId('setup-full-name').getAttribute('autocomplete')).toBe('name');
    expect(screen.getByTestId('setup-email').getAttribute('autocomplete')).toBe('email');
    expect(screen.getByTestId('setup-password').getAttribute('autocomplete')).toBe('new-password');
    expect(screen.getByTestId('setup-organization').getAttribute('autocomplete')).toBe(
      'organization',
    );
  });

  it('redirects to /login when setup is not needed', async () => {
    get.mockResolvedValue({ data: { needs_setup: false } });
    renderSetup();
    expect(await screen.findByTestId('login-page')).toBeTruthy();
  });

  it('shows an error with a retry when the status call fails', async () => {
    get.mockRejectedValueOnce(axiosError(500, { error: 'x', code: 'internal_error' }));
    renderSetup();
    expect(await screen.findByText('Setup status unavailable')).toBeTruthy();
    get.mockResolvedValue({ data: { needs_setup: true } });
    await userEvent.click(screen.getByTestId('setup-retry'));
    expect(await screen.findByTestId('setup-submit')).toBeTruthy();
    expect(get).toHaveBeenCalledTimes(2);
  });
});

describe('SetupScreen validation', () => {
  it('names every empty required field and focuses the first', async () => {
    renderSetup();
    const user = userEvent.setup();
    await user.click(await screen.findByTestId('setup-submit'));
    expect(screen.getByText('Enter the setup token.')).toBeTruthy();
    expect(screen.getByText('Enter your full name.')).toBeTruthy();
    expect(screen.getByText('Enter your email address.')).toBeTruthy();
    expect(screen.getByText('Choose a password.')).toBeTruthy();
    expect(screen.getByText('Enter the organisation name.')).toBeTruthy();
    expect(document.activeElement).toBe(screen.getByTestId('setup-token'));
    expect(screen.getByTestId('setup-token').getAttribute('aria-invalid')).toBe('true');
    expect(post).not.toHaveBeenCalled();
  });

  it('refuses a malformed address and a name over 200 characters', async () => {
    renderSetup();
    await fillAndSubmit({ email: 'not-an-address', name: 'x'.repeat(201) });
    expect(screen.getByText('Enter a valid email address.')).toBeTruthy();
    expect(screen.getByText('The full name must be 200 characters or fewer.')).toBeTruthy();
    expect(post).not.toHaveBeenCalled();
  });
});

describe('SetupScreen success', () => {
  it('posts the trimmed body and shows the created address with a way to sign in', async () => {
    post.mockResolvedValue({ data: { email: 'fatou@acme.test' } });
    renderSetup();
    await fillAndSubmit({ token: '  tok-123  ', org: ' Acme ' });
    expect(await screen.findByTestId('setup-done')).toBeTruthy();
    expect(post).toHaveBeenCalledWith('/setup/admin', {
      token: 'tok-123',
      full_name: 'Fatou Ndiaye',
      email: 'fatou@acme.test',
      password: 'Violet-Kilimanjaro-Anchor-2026!',
      organization_name: 'Acme',
      locale: 'en',
    });
    expect(screen.getByText('You can now sign in as fatou@acme.test.')).toBeTruthy();
    expect(document.activeElement).toBe(
      screen.getByRole('heading', { name: 'Administrator account created' }),
    );
    await userEvent.click(screen.getByTestId('setup-to-login'));
    expect(await screen.findByTestId('login-page')).toBeTruthy();
  });

  it('sends the French locale when the interface is French', async () => {
    useUIStore.getState().setLang('fr');
    post.mockResolvedValue({ data: { email: 'a@b.test' } });
    renderSetup();
    await screen.findByTestId('setup-submit');
    const user = userEvent.setup();
    await user.type(screen.getByTestId('setup-token'), 't');
    await user.type(screen.getByTestId('setup-full-name'), 'A B');
    await user.type(screen.getByTestId('setup-email'), 'a@b.test');
    await user.type(screen.getByTestId('setup-password'), 'Violet-Kilimanjaro-Anchor-2026!');
    await user.type(screen.getByTestId('setup-organization'), 'Org');
    await user.click(screen.getByTestId('setup-submit'));
    await screen.findByTestId('setup-done');
    expect(post.mock.calls[0][1]).toMatchObject({ locale: 'fr' });
  });
});

describe('SetupScreen error codes', () => {
  it('invalid_setup_token lands on the token field, and keeps what was typed', async () => {
    post.mockRejectedValue(axiosError(403, { error: 'no', code: 'invalid_setup_token' }));
    renderSetup();
    await fillAndSubmit();
    expect(await screen.findByText(/This setup token is not valid/)).toBeTruthy();
    await waitFor(() => expect(document.activeElement).toBe(screen.getByTestId('setup-token')));
    expect((screen.getByTestId('setup-email') as HTMLInputElement).value).toBe('fatou@acme.test');
  });

  it('invalid_email lands on the email field', async () => {
    post.mockRejectedValue(axiosError(400, { error: 'no', code: 'invalid_email' }));
    renderSetup();
    await fillAndSubmit();
    expect(await screen.findByText('Enter a valid email address.')).toBeTruthy();
    await waitFor(() => expect(document.activeElement).toBe(screen.getByTestId('setup-email')));
  });

  it('invalid_fields and invalid_request show a banner', async () => {
    post.mockRejectedValueOnce(axiosError(400, { error: 'no', code: 'invalid_fields' }));
    renderSetup();
    await fillAndSubmit();
    expect((await screen.findByTestId('auth-error')).textContent).toMatch(
      /full name and the organisation name are required/,
    );
    post.mockRejectedValueOnce(axiosError(400, { error: 'no', code: 'invalid_request' }));
    await userEvent.click(screen.getByTestId('setup-submit'));
    await waitFor(() =>
      expect(screen.getByTestId('auth-error').textContent).toMatch(/could not read the form/),
    );
  });

  it('weak_password shows the server assessment on the password field', async () => {
    post.mockRejectedValue(
      axiosError(400, {
        error: 'weak',
        code: 'weak_password',
        assessment: {
          ok: false,
          blocking: [{ code: 'breached', fr: 'Compromis', en: 'Seen in a breach' }],
        },
      }),
    );
    renderSetup();
    await fillAndSubmit();
    expect(await screen.findByText(/does not meet the password policy/)).toBeTruthy();
    expect(screen.getByTestId('assessment').textContent).toContain('Seen in a breach');
    await waitFor(() => expect(document.activeElement).toBe(screen.getByTestId('setup-password')));
  });

  it('setup_already_done and setup_not_available send to /login with a message', async () => {
    post.mockRejectedValueOnce(axiosError(409, { error: 'no', code: 'setup_already_done' }));
    const first = renderSetup();
    await fillAndSubmit();
    expect(await screen.findByTestId('login-page')).toBeTruthy();
    expect(toastInfo).toHaveBeenCalledWith(
      'An administrator account already exists. Sign in instead.',
    );
    first.unmount();

    toastInfo.mockReset();
    post.mockRejectedValueOnce(axiosError(404, { error: 'no', code: 'setup_not_available' }));
    renderSetup();
    await fillAndSubmit();
    expect(await screen.findByTestId('login-page')).toBeTruthy();
    expect(toastInfo).toHaveBeenCalledWith('Setup is closed on this install. Sign in instead.');
  });

  it('RATE_LIMITED shows the wait, rounded up to whole minutes', async () => {
    post.mockRejectedValue(
      axiosError(
        429,
        { error: true, code: 'RATE_LIMITED', retry_after: 90 },
        { 'retry-after': '90' },
      ),
    );
    renderSetup();
    await fillAndSubmit();
    expect((await screen.findByTestId('auth-error')).textContent).toMatch(/Try again in 2 min/);
  });

  it('an unknown failure shows the generic banner and stays on the form', async () => {
    post.mockRejectedValue(new Error('network down'));
    renderSetup();
    await fillAndSubmit();
    expect((await screen.findByTestId('auth-error')).textContent).toMatch(/could not be created/);
    expect(screen.getByTestId('setup-submit')).toBeTruthy();
  });
});
