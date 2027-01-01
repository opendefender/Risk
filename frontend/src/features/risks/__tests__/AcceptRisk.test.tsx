// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1985: asking for a risk to be accepted takes four fields and no identifier.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useUIStore } from '../../../store/uiStore';
import { AcceptRiskDialog } from '../AcceptRisk';
import type { RiskAcceptance } from '../useAcceptance';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
const toast = vi.hoisted(() => ({ success: vi.fn(), error: vi.fn() }));
vi.mock('../../../lib/api', () => ({ api: { get, post } }));
vi.mock('sonner', () => ({ toast }));

const owner = { user_id: 'u1', name: 'Awa' };
const ciso = { user_id: 'u2', name: 'Karim' };
const deputy = { user_id: 'u3', name: 'Lina' };
let state: RiskAcceptance;

function mount() {
  const onClose = vi.fn();
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <MemoryRouter>
        <AcceptRiskDialog riskId="r1" riskName="Log4Shell" open onClose={onClose} />
      </MemoryRouter>
    </QueryClientProvider>,
  );
  return onClose;
}

beforeEach(() => {
  vi.clearAllMocks();
  useUIStore.setState({ lang: 'fr' });
  state = {
    state: 'in_treatment',
    max_months: 12,
    default_months: 12,
    circuit: [[owner], [ciso, deputy]],
    candidates: [ciso, deputy],
  };
  get.mockImplementation(() => Promise.resolve({ data: state }));
  post.mockResolvedValue({ data: {} });
});

describe('AcceptRiskDialog', () => {
  it('sends the four fields', async () => {
    const onClose = mount();
    await userEvent.type(await screen.findByRole('textbox', { name: /Motif/ }), 'Remplacé en mars');
    await userEvent.type(screen.getByRole('textbox', { name: /Mesures/ }), 'Isolé du réseau');
    await userEvent.click(screen.getByRole('combobox', { name: 'Durée' }));
    expect(screen.getAllByRole('option').map((o) => o.textContent)).toEqual([
      '1 mois',
      '3 mois',
      '6 mois',
      '12 mois',
    ]);
    await userEvent.click(screen.getByRole('option', { name: '6 mois' }));
    expect(screen.getByText(/Se prononce après Awa/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Envoyer la demande' }));
    await waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(post).toHaveBeenCalledWith(
      '/risks/r1/acceptance',
      {
        reason: 'Remplacé en mars',
        months: 6,
        compensating_measures: 'Isolé du réseau',
        proposed_approver_id: 'u2',
      },
      { params: { locale: 'fr' } },
    );
  });

  it('asks for the reason before sending', async () => {
    mount();
    await userEvent.click(await screen.findByRole('button', { name: 'Envoyer la demande' }));
    expect(await screen.findByText('Indiquez le motif.')).toBeInTheDocument();
    expect(post).not.toHaveBeenCalled();
  });

  it('keeps the form and shows why the server refused', async () => {
    post.mockRejectedValueOnce({
      isAxiosError: true,
      response: { status: 409, data: { error: 'Une demande est déjà en attente.' } },
    });
    const onClose = mount();
    await userEvent.type(await screen.findByRole('textbox', { name: /Motif/ }), 'x');
    await userEvent.click(screen.getByRole('button', { name: 'Envoyer la demande' }));
    await waitFor(() =>
      expect(toast.error).toHaveBeenCalledWith('Une demande est déjà en attente.'),
    );
    expect(onClose).not.toHaveBeenCalled();
  });

  it('says who to name when nobody can approve', async () => {
    state = { ...state, blocker: 'no_approver', circuit: [], candidates: [] };
    mount();
    expect(await screen.findByTestId('acceptance-blocker')).toHaveTextContent('rôle RSSI');
    expect(screen.queryByRole('button', { name: 'Envoyer la demande' })).toBeNull();
  });

  it('shows the waiting request instead of the form, and withdraws it', async () => {
    state = {
      ...state,
      pending: {
        id: 'q1',
        requested_by: owner,
        requested_at: '2027-01-01T10:00:00Z',
        reason: 'Remplacé en mars',
        months: 6,
        waiting_for: [ciso],
        can_cancel: true,
      },
    };
    mount();
    const pending = await screen.findByTestId('acceptance-pending');
    expect(pending).toHaveTextContent('En attente de l’accord de Karim.');
    expect(pending).toHaveTextContent('6 mois');
    await userEvent.click(screen.getByRole('button', { name: 'Retirer la demande' }));
    expect(post).toHaveBeenCalledWith('/governance/approvals/q1/cancel', {});
  });

  it('offers to retry when it cannot load', async () => {
    get.mockRejectedValueOnce(new Error('offline'));
    mount();
    await userEvent.click(await screen.findByRole('button', { name: 'Réessayer' }));
    expect(await screen.findByRole('textbox', { name: /Motif/ })).toBeInTheDocument();
  });
});
