// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Confirmation of the address given at sign-up (#1869). The server enforces it;
// this only reads the state and asks for links.

import { useQuery } from '@tanstack/react-query';

import { api } from '../../lib/api';
import type { Lang } from '../../store/uiStore';

export const EMAIL_VERIFIED_KEY = ['auth', 'email-verified'] as const;

/** False when the address must still be confirmed; null when the server did not say. */
export async function fetchEmailVerified(): Promise<boolean | null> {
  const { data } = await api.get<{ email_verified?: boolean }>('/auth/me');
  return typeof data?.email_verified === 'boolean' ? data.email_verified : null;
}

export function useEmailVerified(enabled = true) {
  return useQuery({
    queryKey: EMAIL_VERIFIED_KEY,
    queryFn: fetchEmailVerified,
    enabled,
    staleTime: 5 * 60_000,
    // The link is opened in another tab: look again on the way back, but only
    // while there is something to confirm.
    refetchOnWindowFocus: (query) => (query.state.data === false ? 'always' : false),
  });
}

/** Confirms the emailed link. Single use: call it exactly once per token. */
export async function verifyEmail(token: string, locale: Lang): Promise<void> {
  await api.post('/auth/email/verify', { token, locale });
}

/** Asks for a new link. `confirmed` means there was nothing left to confirm. */
export async function resendVerification(locale: Lang): Promise<'sent' | 'confirmed'> {
  const { data } = await api.post<{ status: 'sent' | 'confirmed' }>('/auth/email/verify/resend', {
    locale,
  });
  return data.status;
}
