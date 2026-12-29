// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Which social sign-in buttons the login screen shows (#1863). The screen used
// to show Google, GitHub and Microsoft on every deployment, and each failed with
// "not configured" where the operator had set none of them. The backend now says
// which ones it can use; the screen shows those and no other.

import { useEffect, useState } from 'react';

import { api } from '../../lib/api';

export type OAuthProviderId = 'google' | 'github' | 'azure';

export const OAUTH_PROVIDER_LABELS: Record<OAuthProviderId, string> = {
  google: 'Google',
  github: 'GitHub',
  azure: 'Microsoft',
};

function isProviderId(v: unknown): v is OAuthProviderId {
  return v === 'google' || v === 'github' || v === 'azure';
}

/** Reads the configured providers. Any failure means no buttons, never a dead one. */
export async function fetchOAuthProviders(): Promise<OAuthProviderId[]> {
  try {
    const res = await api.get<{ providers?: unknown }>('/auth/oauth2/providers');
    const list = res.data?.providers;
    return Array.isArray(list) ? list.filter(isProviderId) : [];
  } catch {
    return [];
  }
}

/** The configured providers; empty until the answer arrives, and on failure. */
export function useOAuthProviders(): OAuthProviderId[] {
  const [providers, setProviders] = useState<OAuthProviderId[]>([]);
  useEffect(() => {
    let live = true;
    void fetchOAuthProviders().then((p) => {
      if (live) setProviders(p);
    });
    return () => {
      live = false;
    };
  }, []);
  return providers;
}
