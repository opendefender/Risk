// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1165: an invitation can be accepted with an identity provider. The screen
// offers the providers the deployment configured, only to somebody who has no
// account yet, and explains a round trip that failed.

import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter, useLocation } from 'react-router';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const previewInvitation = vi.fn();
const configuredOAuthProviders = vi.fn<() => Promise<string[]>>();

vi.mock('../organizationService', () => ({
  organizationService: {
    previewInvitation: (token: string) => previewInvitation(token),
    acceptInvitation: vi.fn(),
  },
}));
vi.mock('../../auth/authService', async (original) => ({
  ...(await original<typeof import('../../auth/authService')>()),
  configuredOAuthProviders: () => configuredOAuthProviders(),
}));

import { useUIStore } from '../../../store/uiStore';
import { AcceptInvitationPage } from '../AcceptInvitationPage';

const preview = {
  organization_name: 'Acme',
  email: 'ada@acme.com',
  role: 'user',
  expires_at: '2027-01-05T00:00:00Z',
  requires_signup: true,
};

function Search() {
  return <output data-testid="search">{useLocation().search}</output>;
}

function open(search: string) {
  return render(
    <MemoryRouter initialEntries={[`/invitations/accept${search}`]}>
      <AcceptInvitationPage />
      <Search />
    </MemoryRouter>,
  );
}

describe('accepting an invitation with a provider', () => {
  beforeEach(() => {
    previewInvitation.mockReset().mockResolvedValue(preview);
    configuredOAuthProviders.mockReset().mockResolvedValue(['google', 'azure']);
    useUIStore.setState({ lang: 'en' });
  });

  it('offers only the configured providers, next to the password form', async () => {
    open('?token=tok%2B1');

    const google = await screen.findByRole('link', { name: 'Google' });
    expect(google.getAttribute('href')).toMatch(
      /\/auth\/oauth2\/login\/google\?lang=en&invitation=tok%2B1$/,
    );
    expect(screen.getByRole('link', { name: 'Microsoft' })).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'GitHub' })).toBeNull();
    expect(screen.getByLabelText('Choose a password')).toBeInTheDocument();
  });

  it('offers none to an address that already has an account', async () => {
    previewInvitation.mockResolvedValue({ ...preview, requires_signup: false });
    open('?token=t');

    await screen.findByRole('button', { name: 'Join the organization' });
    expect(configuredOAuthProviders).not.toHaveBeenCalled();
  });

  it('keeps the password form when the providers cannot be listed', async () => {
    configuredOAuthProviders.mockRejectedValue(new Error('down'));
    open('?token=t');

    await waitFor(() => expect(configuredOAuthProviders).toHaveBeenCalled());
    expect(screen.getByLabelText('Choose a password')).toBeInTheDocument();
    expect(screen.queryByText('or accept with')).toBeNull();
  });

  it('explains a failed round trip and drops it from the URL, keeping the token', async () => {
    open('?token=t&error=invitation_mismatch&provider=google&lang=en');

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'does not match the invited address',
    );
    expect(screen.getByTestId('search')).toHaveTextContent(/^\?token=t$/);
  });

  it('falls back to a plain sentence for a code it does not know', async () => {
    open('?token=t&error=whatever');
    expect(await screen.findByRole('alert')).toHaveTextContent('Something went wrong');
  });
});
