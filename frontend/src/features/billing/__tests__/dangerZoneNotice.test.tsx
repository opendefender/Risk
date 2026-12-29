// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1187 — the delete-organisation notice comes from the locale catalogue and
// makes no regulatory claim: D-002 withdrew Cameroon law 2024/017 for lack of a
// sourced text, so no screen may claim compliance with it.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useUIStore } from '../../../store/uiStore';
import { useAuthStore } from '../../../hooks/useAuthStore';
import { DangerZonePanel } from '../DangerZonePanel';

vi.mock('sonner', () => ({ toast: { success: vi.fn(), error: vi.fn(), info: vi.fn() } }));
const deletion = vi.hoisted(() => ({ state: { pending: false } as Record<string, unknown> }));
vi.mock('../../../lib/api', () => ({
  api: {
    get: () => Promise.resolve({ data: deletion.state }),
    post: () => Promise.resolve({ data: {} }),
  },
}));

function renderPanel() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={qc}>
      <DangerZonePanel />
    </QueryClientProvider>,
  );
}

describe('DangerZonePanel notice (#1187)', () => {
  beforeEach(() => {
    deletion.state = { pending: false };
    useAuthStore.setState({
      user: { ...(useAuthStore.getState().user ?? {}), org_name: 'Acme' } as never,
    });
  });

  it('shows the French notice from the catalogue, with no legal claim', async () => {
    useUIStore.setState({ lang: 'fr' });
    const { container } = renderPanel();
    expect(await screen.findByText(/vous disposez de 30 jours pour annuler\./)).toBeInTheDocument();
    expect(container.textContent).not.toMatch(/2024\/017|RGPD|GDPR|camerounaise|[Cc]onforme/);
  });

  it.each([
    [1, 'Il reste 1 jour pour annuler.'],
    [12, 'Il reste 12 jours pour annuler.'],
  ])('says how many days are left to cancel (%i)', async (days, text) => {
    useUIStore.setState({ lang: 'fr' });
    deletion.state = {
      pending: true,
      scheduled_purge_at: '2027-01-10T00:00:00Z',
      days_remaining: days,
    };
    renderPanel();
    expect(await screen.findByText(text)).toBeInTheDocument();
  });

  it('shows the English notice when the interface is in English', async () => {
    useUIStore.setState({ lang: 'en' });
    const { container } = renderPanel();
    expect(await screen.findByText(/you have 30 days to cancel\./)).toBeInTheDocument();
    expect(container.textContent).not.toMatch(/2024\/017|RGPD|GDPR|Cameroon|[Cc]ompliant/);
  });
});
