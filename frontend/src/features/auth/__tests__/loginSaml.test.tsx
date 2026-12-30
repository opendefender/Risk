// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1045: the SAML button is on the login screen only where the operator set SAML up.

import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { beforeEach, expect, it, vi } from 'vitest';

const configured = vi.fn<() => Promise<string[]>>();
vi.mock('../authService', async (original) => ({
  ...(await original<typeof import('../authService')>()),
  configuredOAuthProviders: () => configured(),
}));

import { useUIStore } from '../../../store/uiStore';
import { AuthScreen } from '../AuthScreen';
import { providerSignInUrl } from '../authService';

const open = () =>
  render(
    <MemoryRouter>
      <AuthScreen />
    </MemoryRouter>,
  );

beforeEach(() => {
  configured.mockReset();
  useUIStore.setState({ lang: 'en' });
});

it('offers SAML when it is configured', async () => {
  configured.mockResolvedValue(['google', 'saml2']);
  open();
  expect(await screen.findByRole('button', { name: 'Company SSO (SAML)' })).toBeInTheDocument();
});

it.each([
  ['is not configured', () => Promise.resolve(['google'])],
  ['cannot be known', () => Promise.reject(new Error('down'))],
])('does not offer SAML when it %s', async (_, answer) => {
  configured.mockImplementation(answer);
  open();
  await waitFor(() => expect(configured).toHaveBeenCalled());
  expect(screen.queryByTestId('oauth-saml2')).toBeNull();
  expect(screen.getByTestId('login-submit')).toBeInTheDocument();
});

it('starts SAML and OAuth2 at their own routes', () => {
  expect(providerSignInUrl('saml2', 'fr')).toMatch(/\/auth\/saml2\/login\?lang=fr$/);
  expect(providerSignInUrl('saml2', 'fr', 't+1')).toMatch(
    /\/auth\/saml2\/login\?lang=fr&invitation=t%2B1$/,
  );
  expect(providerSignInUrl('google', 'en')).toMatch(/\/auth\/oauth2\/login\/google\?lang=en$/);
});
