// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1964: a critical incident was made medium and closed in one save, with no
// post-mortem. The sheet now asks for a downgrade with a reason, and somebody
// else decides.

import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor, fireEvent } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { useAuthStore } from '../../../hooks/useAuthStore';
import { useUIStore } from '../../../store/uiStore';
import type { Incident } from '../incidentService';

const toastError = vi.hoisted(() => vi.fn());
vi.mock('sonner', () => ({ toast: { success: vi.fn(), error: toastError, warning: vi.fn() } }));

const sent = vi.fn<(method: string, url: string, body: unknown) => void>();
let refusal: { code: string; error: string } | null = null;
let detail: Incident;

const base: Incident = {
  id: 7,
  tenant_id: 't1',
  title: 'Rançongiciel',
  description: '',
  incident_type: 'attack',
  severity: 'critical',
  peak_severity: 'critical',
  status: 'open',
  source: 'internal',
  reported_by: '',
  origin: 'manual',
  created_at: '2026-12-31T09:00:00Z',
  updated_at: '2026-12-31T09:00:00Z',
};

vi.mock('../../../lib/api', () => {
  const write = (method: string) => (url: string, body: unknown) => {
    sent(method, url, body);
    return refusal
      ? Promise.reject(
          Object.assign(new Error('refused'), {
            isAxiosError: true,
            response: { status: 400, data: refusal },
          }),
        )
      : Promise.resolve({ data: detail });
  };
  return {
    api: {
      get: (url: string) => {
        if (url === '/incidents/7') return Promise.resolve({ data: detail });
        if (url === '/incidents/7/timeline') return Promise.resolve({ data: [] });
        if (url === '/incidents')
          return Promise.resolve({ data: { incidents: [detail], total: 1 } });
        return Promise.resolve({ data: undefined as unknown });
      },
      put: write('put'),
      post: write('post'),
      delete: () => Promise.resolve({ data: {} }),
      interceptors: { request: { use: () => 0 }, response: { use: () => 0 } },
    },
    onMFARequired: () => () => undefined,
  };
});

import { IncidentDrawer } from '../IncidentDrawer';
import { timelineMessage } from '../incidentMeta';

function open(canWrite = true) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter>
        <IncidentDrawer incident={detail} canWrite={canWrite} onClose={() => undefined} />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

const signIn = (id: string) =>
  useAuthStore.setState({
    user: { id, email: '', username: '', full_name: '', role: 'user' },
  });

const pending: Incident = {
  ...base,
  downgrade_to: 'medium',
  downgrade_reason: 'Compte de test',
  downgrade_requested_by: 'asker',
  downgrade_requested_by_name: 'Awa Diop',
  downgrade_requested_at: '2026-12-31T10:00:00Z',
};

beforeEach(() => {
  sent.mockClear();
  toastError.mockClear();
  refusal = null;
  detail = base;
  signIn('asker');
  useUIStore.setState({ lang: 'fr' });
});

describe('severity downgrade (#1964)', () => {
  it('turns a lower severity into a request with a mandatory reason', async () => {
    open();
    fireEvent.change(screen.getByLabelText('Sévérité'), { target: { value: 'medium' } });
    fireEvent.click(screen.getByRole('button', { name: 'Demander le déclassement' }));
    expect(screen.getByRole('alert')).toHaveTextContent('Expliquez pourquoi');
    expect(sent).not.toHaveBeenCalled();

    fireEvent.change(screen.getByLabelText('Motif du déclassement'), {
      target: { value: ' Compte de test ' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Demander le déclassement' }));
    await waitFor(() =>
      expect(sent).toHaveBeenCalledWith('post', '/incidents/7/severity-downgrade', {
        severity: 'medium',
        reason: 'Compte de test',
      }),
    );
  });

  it('never sends a lower severity with Save, and explains a refused close in French', async () => {
    refusal = { code: 'incident_post_mortem_required', error: 'english text' };
    open();
    fireEvent.change(screen.getByLabelText('Sévérité'), { target: { value: 'medium' } });
    expect(screen.getByRole('button', { name: 'Enregistrer' })).toBeDisabled();
    fireEvent.change(screen.getByLabelText('Statut'), { target: { value: 'closed' } });
    fireEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(sent).toHaveBeenCalledWith('put', '/incidents/7', { status: 'closed' }),
    );
    await waitFor(() =>
      expect(toastError).toHaveBeenCalledWith('L’incident n’a pas pu être mis à jour. Réessayez.', {
        description: expect.stringContaining('publiez son post-mortem') as string,
      }),
    );
  });

  it('still raises a severity with Save', async () => {
    detail = { ...base, severity: 'low', peak_severity: 'low' };
    open();
    fireEvent.change(screen.getByLabelText('Sévérité'), { target: { value: 'high' } });
    fireEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(sent).toHaveBeenCalledWith('put', '/incidents/7', { severity: 'high' }),
    );
  });

  it('lets the requester withdraw and not approve', async () => {
    detail = pending;
    open();
    expect(screen.getByText('Compte de test')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Approuver' })).toBeNull();
    // A second request cannot be started over the pending one.
    expect(screen.getByRole('option', { name: 'Faible' })).toBeDisabled();
    fireEvent.click(screen.getByRole('button', { name: 'Retirer la demande' }));
    await waitFor(() =>
      expect(sent).toHaveBeenCalledWith('post', '/incidents/7/severity-downgrade/decision', {
        decision: 'reject',
        severity: 'medium',
        comment: undefined,
      }),
    );
  });

  it('lets somebody else approve, or refuse with a comment', async () => {
    detail = pending;
    signIn('other');
    open();
    expect(screen.getByText(/Awa Diop/)).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: 'Refuser' }));
    expect(screen.getByRole('alert')).toBeInTheDocument();
    expect(sent).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole('button', { name: 'Approuver' }));
    await waitFor(() =>
      expect(sent).toHaveBeenCalledWith('post', '/incidents/7/severity-downgrade/decision', {
        decision: 'approve',
        severity: 'medium',
        comment: undefined,
      }),
    );
  });

  it('shows a reader the request with no way to decide', () => {
    detail = pending;
    signIn('other');
    open(false);
    expect(screen.getByText('Compte de test')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Approuver' })).toBeNull();
  });

  it('says in English that a lowered incident still needs its post-mortem', () => {
    useUIStore.setState({ lang: 'en' });
    detail = { ...base, severity: 'medium' };
    open();
    expect(screen.getByText('Highest severity reached: Critical')).toBeInTheDocument();
    expect(screen.getByText(/stays mandatory before closing/)).toBeInTheDocument();
  });

  it('keeps what the person typed in the timeline line', () => {
    const t = ((key: string) => key) as Parameters<typeof timelineMessage>[1];
    expect(
      timelineMessage('Severity downgrade refused from critical to low: data: leaked', t),
    ).toBe('incidents.timeline.downgrade.refused (data: leaked)');
  });
});
