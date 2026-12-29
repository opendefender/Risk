// #1916 — Settings › change the account's email address.

import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render as rtlRender, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import userEvent from '@testing-library/user-event';

import { AccountEmailRow } from '../AccountEmailRow';
import { useUIStore } from '../../../store/uiStore';
import { useAuthStore } from '../../../hooks/useAuthStore';

const render = (ui: React.ReactElement) =>
  rtlRender(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      {ui}
    </QueryClientProvider>,
  );

const requestEmailChange = vi.fn();
const fetchHasLocalPassword = vi.fn();
vi.mock('../../auth/authService', async () => {
  const actual =
    await vi.importActual<typeof import('../../auth/authService')>('../../auth/authService');
  return {
    ...actual,
    requestEmailChange: (...a: unknown[]) => requestEmailChange(...a),
    fetchHasLocalPassword: (...a: unknown[]) => fetchHasLocalPassword(...a),
  };
});

function axiosError(status: number, data: unknown) {
  return Object.assign(new Error('request failed'), {
    isAxiosError: true,
    response: { status, data },
  });
}

async function openAndFill(email: string, password: string) {
  await userEvent.click(await screen.findByTestId('change-email-open'));
  await userEvent.type(await screen.findByLabelText(/^New email address/), email);
  await userEvent.type(screen.getByLabelText(/^Current password/), password);
  await userEvent.click(screen.getByTestId('change-email-submit'));
}

beforeEach(() => {
  requestEmailChange.mockReset();
  fetchHasLocalPassword.mockReset();
  fetchHasLocalPassword.mockResolvedValue(true);
  useUIStore.getState().setLang('en');
  useAuthStore.setState({
    user: { email: 'old@example.org' } as ReturnType<typeof useAuthStore.getState>['user'],
  });
});

describe('AccountEmailRow', () => {
  it('shows the address and a Change action', async () => {
    render(<AccountEmailRow fallback="Account address" />);
    expect(screen.getByTestId('account-email')).toHaveTextContent('old@example.org');
    expect(await screen.findByTestId('change-email-open')).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Email address' })).toBeInTheDocument();
  });

  it('validates the form before calling the server', async () => {
    render(<AccountEmailRow fallback="x" />);
    await userEvent.click(await screen.findByTestId('change-email-open'));
    await userEvent.click(await screen.findByTestId('change-email-submit'));
    expect(await screen.findByText('Enter the new email address.')).toBeInTheDocument();
    expect(screen.getByText('Enter your current password.')).toBeInTheDocument();

    await userEvent.type(screen.getByLabelText(/^New email address/), 'not-an-email');
    await userEvent.click(screen.getByTestId('change-email-submit'));
    expect(await screen.findByText('Enter a valid email address.')).toBeInTheDocument();
    expect(requestEmailChange).not.toHaveBeenCalled();
  });

  it('refuses the current address, whatever its casing, without a request', async () => {
    render(<AccountEmailRow fallback="x" />);
    await openAndFill('  OLD@example.org ', 'pw');
    expect(await screen.findByText('This is already your email address.')).toBeInTheDocument();
    expect(requestEmailChange).not.toHaveBeenCalled();
  });

  it('sends a normalised address and shows the success state', async () => {
    requestEmailChange.mockResolvedValue(undefined);
    render(<AccountEmailRow fallback="x" />);
    await openAndFill(' New@Example.org ', 'hunter2');
    await waitFor(() =>
      expect(requestEmailChange).toHaveBeenCalledWith('new@example.org', 'hunter2', 'en'),
    );
    const sent = await screen.findByTestId('change-email-sent');
    expect(sent).toHaveTextContent('new@example.org');
    expect(sent).toHaveTextContent('valid for one hour');
    expect(sent).toHaveTextContent('stays unchanged until you confirm');
    expect(sent).toHaveAttribute('aria-live', 'polite');
  });

  it.each([
    ['wrong_current_password', 403, 'The current password is incorrect.'],
    ['invalid_email', 400, 'This email address is not valid.'],
    ['same_email', 400, 'This is already your email address.'],
    ['email_taken', 409, 'This address is already used by another account.'],
  ])('maps %s to a message on the form', async (code, status, message) => {
    requestEmailChange.mockRejectedValue(axiosError(status, { error: 'raw', code }));
    render(<AccountEmailRow fallback="x" />);
    await openAndFill('new@example.org', 'pw');
    expect(await screen.findByText(message)).toBeInTheDocument();
    expect(screen.queryByTestId('change-email-sent')).not.toBeInTheDocument();
  });

  it('says when to retry on a rate limit', async () => {
    requestEmailChange.mockRejectedValue(
      axiosError(429, { error: 'raw', code: 'rate_limited', retry_after: 3600 }),
    );
    render(<AccountEmailRow fallback="x" />);
    await openAndFill('new@example.org', 'pw');
    expect(await screen.findByTestId('change-email-error')).toHaveTextContent(
      'Too many requests. Try again in 60 min.',
    );
  });

  it('falls back to a generic message on an unknown failure', async () => {
    requestEmailChange.mockRejectedValue(axiosError(500, {}));
    render(<AccountEmailRow fallback="x" />);
    await openAndFill('new@example.org', 'pw');
    expect(await screen.findByTestId('change-email-error')).toHaveTextContent(
      'Could not send the link. Try again.',
    );
  });

  it('switches to the identity-provider note on no_local_password', async () => {
    requestEmailChange.mockRejectedValue(axiosError(409, { code: 'no_local_password' }));
    render(<AccountEmailRow fallback="x" />);
    await openAndFill('new@example.org', 'pw');
    expect(await screen.findByTestId('email-managed-by-idp-modal')).toBeInTheDocument();
  });

  it('does not offer the form when the account has no local password', async () => {
    fetchHasLocalPassword.mockResolvedValue(false);
    render(<AccountEmailRow fallback="x" />);
    expect(await screen.findByTestId('email-managed-by-idp')).toBeInTheDocument();
    expect(screen.queryByTestId('change-email-open')).not.toBeInTheDocument();
  });
});
