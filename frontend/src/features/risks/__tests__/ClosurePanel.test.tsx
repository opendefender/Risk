// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1965: a risk whose treatment is not finished closes with a reason and two
// people. The panel shows what the server says and sends what was typed.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useAuthStore } from '../../../hooks/useAuthStore';
import { useUIStore } from '../../../store/uiStore';
import { LifecycleStepper } from '../LifecycleStepper';
import type { RiskClosure, TransitionsView } from '../useLifecycle';

const get = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
const toast = vi.hoisted(() => ({ success: vi.fn(), error: vi.fn() }));
vi.mock('../../../lib/api', () => ({ api: { get, post } }));
vi.mock('sonner', () => ({ toast }));

const owner = { user_id: 'u1', name: 'Awa Traoré' };
const ciso = { user_id: 'u2', name: 'Bilal Haddad' };

const view = (over: Partial<TransitionsView> = {}): TransitionsView => ({
  current: 'in_treatment',
  current_label: 'En traitement',
  step_index: 4,
  step_count: 7,
  options: [
    {
      to: 'closed',
      label: 'Clôturé',
      allowed: false,
      reason: 'Traitement non terminé.',
      guard: 'closure_agreement',
      is_forward: true,
      conditions: [
        { label: 'Traitement terminé', met: false },
        { label: 'Propriétaire désigné', met: true },
      ],
    },
  ],
  ...over,
});

const closure = (over: Partial<RiskClosure> = {}): RiskClosure => ({
  required: true,
  needs_second_approver: false,
  candidates: [],
  approvers: [],
  can_request: true,
  can_decide: false,
  can_withdraw: false,
  ...over,
});

const pending = {
  id: 'q1',
  status: 'pending' as const,
  reason: 'Doublon de R-12',
  requested_by: owner,
  requested_at: '2026-12-31T10:00:00Z',
};

let transitions: TransitionsView;
let state: RiskClosure;

function mount() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const onChanged = vi.fn();
  render(
    <QueryClientProvider client={qc}>
      <LifecycleStepper riskId="r1" onChanged={onChanged} />
    </QueryClientProvider>,
  );
  return onChanged;
}

beforeEach(() => {
  vi.clearAllMocks();
  transitions = view();
  state = closure();
  useUIStore.setState({ lang: 'fr' });
  useAuthStore.setState({ hasPermission: () => true });
  get.mockImplementation((url: string) =>
    Promise.resolve({ data: url.endsWith('/closure') ? state : transitions }),
  );
  post.mockImplementation(() => Promise.resolve({ data: state }));
});

describe('closing an untreated risk', () => {
  it('lists the conditions, ticked or not, instead of the move button', async () => {
    mount();
    const list = await screen.findByTestId('conditions-closed');
    const [first, second] = within(list).getAllByRole('listitem');
    expect(within(first).getByLabelText('Non remplie')).toBeInTheDocument();
    expect(first).toHaveTextContent('Traitement terminé');
    expect(within(second).getByLabelText('Remplie')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Passer' })).not.toBeInTheDocument();
  });

  it('refuses an empty reason, then sends the request', async () => {
    mount();
    const send = await screen.findByRole('button', { name: 'Demander la clôture' });
    await userEvent.click(send);
    expect(await screen.findByText('Indiquez le motif de clôture.')).toBeInTheDocument();
    expect(post).not.toHaveBeenCalled();

    await userEvent.type(screen.getByLabelText(/Motif de clôture/), '  Doublon de R-12 ');
    await userEvent.click(send);
    await waitFor(() =>
      expect(post).toHaveBeenCalledWith(
        '/risks/r1/closure',
        { reason: 'Doublon de R-12' },
        { params: { locale: 'fr' } },
      ),
    );
  });

  it('asks an owner who is also the CISO to name a second approver', async () => {
    state = closure({ needs_second_approver: true, candidates: [ciso] });
    mount();
    await userEvent.type(await screen.findByLabelText(/Motif de clôture/), 'Doublon');
    await userEvent.click(screen.getByRole('button', { name: 'Demander la clôture' }));
    expect(await screen.findByText('Désignez un second approbateur.')).toBeInTheDocument();
    expect(post).not.toHaveBeenCalled();

    await userEvent.click(screen.getByRole('combobox'));
    await userEvent.click(await screen.findByRole('option', { name: 'Bilal Haddad' }));
    await userEvent.click(screen.getByRole('button', { name: 'Demander la clôture' }));
    await waitFor(() =>
      expect(post.mock.calls[0]?.[1]).toEqual({ reason: 'Doublon', second_approver_id: 'u2' }),
    );
  });

  it('says who to name first, and offers no form', async () => {
    state = closure({ blocker: 'no_ciso', blocker_text: 'Désignez un RSSI.', can_request: false });
    mount();
    expect(await screen.findByTestId('closure-blocker')).toHaveTextContent('Désignez un RSSI.');
    expect(screen.queryByLabelText(/Motif de clôture/)).not.toBeInTheDocument();
  });

  it('tells a third member who can ask', async () => {
    state = closure({ can_request: false });
    mount();
    expect(await screen.findByText(/Seuls le propriétaire du risque et le RSSI/)).toBeVisible();
  });

  it('shows the requester who they wait for, with no approval button', async () => {
    state = closure({
      request: pending,
      approvers: [ciso],
      can_request: false,
      can_withdraw: true,
    });
    mount();
    expect(await screen.findByText(/En attente de l’accord de Bilal Haddad/)).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Approuver et clôturer' })).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Retirer la demande' }));
    await waitFor(() =>
      expect(post.mock.calls[0]?.[1]).toMatchObject({ request_id: 'q1', decision: 'withdraw' }),
    );
  });

  it('lets the approver close the risk, and shows the refusal of the server', async () => {
    state = closure({ request: pending, approvers: [ciso], can_request: false, can_decide: true });
    const onChanged = mount();
    const approve = await screen.findByRole('button', { name: 'Approuver et clôturer' });
    expect(screen.getByText('Doublon de R-12')).toBeVisible();

    post.mockRejectedValueOnce({
      isAxiosError: true,
      response: { status: 409, data: { error: 'Demande plus valable.' } },
    });
    await userEvent.click(approve);
    await waitFor(() => expect(toast.error).toHaveBeenCalledWith('Demande plus valable.'));
    expect(onChanged).not.toHaveBeenCalled();

    await userEvent.click(approve);
    await waitFor(() => expect(onChanged).toHaveBeenCalled());
    expect(post.mock.calls[1]).toEqual([
      '/risks/r1/closure/decide',
      { request_id: 'q1', decision: 'approve', comment: undefined },
      { params: { locale: 'fr' } },
    ]);
  });

  it('keeps reason, people and score visible on the closed risk', async () => {
    transitions = view({ current: 'closed', current_label: 'Clôturé', options: [] });
    state = closure({
      required: false,
      can_request: false,
      request: {
        ...pending,
        status: 'approved',
        decided_by: ciso,
        decided_at: '2026-12-31T11:00:00Z',
        score_at_closure: 18.9,
      },
    });
    mount();
    const summary = await screen.findByTestId('closure-summary');
    for (const text of ['Doublon de R-12', 'Awa Traoré', 'Bilal Haddad', '18,9/30']) {
      expect(summary).toHaveTextContent(text);
    }
  });

  it('says so when the closure cannot be loaded', async () => {
    get.mockImplementation((url: string) =>
      url.endsWith('/closure')
        ? Promise.reject(new Error('x'))
        : Promise.resolve({ data: transitions }),
    );
    mount();
    expect(await screen.findByRole('alert')).toHaveTextContent('n’a pas pu être chargé');
    expect(screen.getByRole('button', { name: 'Réessayer' })).toBeInTheDocument();
  });
});
