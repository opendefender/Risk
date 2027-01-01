// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1933: the incident sheet names its links, and someone who can update
// incidents changes them there; the risk and asset sheets list the incidents
// that name them.

import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor, fireEvent, within } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { useUIStore } from '../../../store/uiStore';
import { useAuthStore } from '../../../hooks/useAuthStore';

const RISK = 'bbbbbbbb-0000-4000-8000-000000000002';
const SUGGESTED = 'bbbbbbbb-0000-4000-8000-000000000009';
const ASSET = 'aaaaaaaa-0000-4000-8000-000000000001';
const CONTROL = 'cccccccc-0000-4000-8000-000000000003';

const gets = vi.fn<(url: string, params?: Record<string, unknown>) => void>();
const puts = vi.fn<(url: string, body: unknown) => void>();
let detail: () => Promise<{ data: unknown }>;
let putResult: () => Promise<{ data: unknown }>;
let listResult: () => Promise<{ data: unknown }>;

const baseIncident = {
  id: 7,
  title: 'Rançongiciel',
  severity: 'high',
  status: 'open',
  reported_by: '',
  created_at: '2026-12-29T09:00:00Z',
  updated_at: '2026-12-29T09:00:00Z',
  origin: 'manual',
};

vi.mock('../../../lib/api', () => ({
  api: {
    get: (url: string, config?: { params?: Record<string, unknown> }) => {
      gets(url, config?.params);
      if (url === '/incidents/7') return detail();
      if (url === '/incidents') return listResult();
      if (url === '/assets')
        return Promise.resolve({
          data: [
            {
              id: ASSET,
              name: 'srv-facturation',
              type: 'Server',
              risks: [{ id: SUGGESTED, title: 'Fuite de factures' }],
            },
          ],
        });
      if (url === '/risks')
        return Promise.resolve({ data: { items: [{ id: RISK, title: 'Fraude' }], total: 1 } });
      if (url === '/compliance/internal-controls')
        return Promise.resolve({ data: { data: [{ id: CONTROL, name: 'Revue des accès' }] } });
      return Promise.resolve({ data: {} });
    },
    put: (url: string, body: unknown) => {
      puts(url, body);
      // Like the server: once saved, the next read returns the saved state.
      return putResult().then((r) => {
        detail = () => Promise.resolve(r);
        return r;
      });
    },
    post: () => Promise.resolve({ data: {} }),
    patch: () => Promise.resolve({ data: {} }),
    delete: () => Promise.resolve({ data: {} }),
    interceptors: { request: { use: () => 0 }, response: { use: () => 0 } },
  },
  onMFARequired: () => () => undefined,
}));

import { IncidentLinksSection } from '../IncidentLinksSection';
import { LinkedIncidents } from '../LinkedIncidents';

function wrap(node: React.ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter>{node}</MemoryRouter>
    </QueryClientProvider>,
  );
}

const signIn = (permissions: string[]) =>
  useAuthStore.setState({
    user: { id: 'u1', email: 'u@acme.io', permissions } as never,
  });

beforeEach(() => {
  signIn(['incidents:read']);
  gets.mockClear();
  puts.mockClear();
  useUIStore.setState({ lang: 'fr' });
  detail = () =>
    Promise.resolve({
      data: {
        ...baseIncident,
        risk_ids: [RISK],
        asset_ids: [],
        control_ids: [],
        links: { risks: [{ id: RISK, label: 'Fraude' }], assets: [], controls: [] },
      },
    });
  putResult = () =>
    Promise.resolve({
      data: {
        ...baseIncident,
        risk_ids: [RISK],
        asset_ids: [ASSET],
        control_ids: [CONTROL],
        links: {
          risks: [{ id: RISK, label: 'Fraude' }],
          assets: [{ id: ASSET, label: 'srv-facturation' }],
          controls: [{ id: CONTROL, label: 'Revue des accès' }],
        },
      },
    });
  listResult = () =>
    Promise.resolve({
      data: { incidents: [{ ...baseIncident, id: 12, title: 'Fuite' }], total: 1 },
    });
});

describe('IncidentLinksSection (#1933)', () => {
  it('names the links, with a link to the risk sheet', async () => {
    wrap(<IncidentLinksSection incidentId={7} canWrite={false} />);
    const link = await screen.findByRole('link', { name: /Fraude/ });
    expect(link).toHaveAttribute('href', `/risks?focus=${RISK}`);
    expect(screen.queryByRole('button', { name: /Modifier les liens/ })).toBeNull();
  });

  it('adds an asset and a control from the sheet, and suggests the asset’s risks', async () => {
    wrap(<IncidentLinksSection incidentId={7} canWrite />);
    fireEvent.click(await screen.findByRole('button', { name: /Modifier les liens/ }));

    fireEvent.click(await screen.findByLabelText(/srv-facturation/));
    expect(await screen.findByLabelText(/Fuite de factures/)).not.toBeChecked();
    fireEvent.click(await screen.findByLabelText('Revue des accès'));
    expect(screen.getByLabelText('Fraude')).toBeChecked();

    fireEvent.click(screen.getByRole('button', { name: /Enregistrer les liens/ }));
    await waitFor(() => expect(puts).toHaveBeenCalledTimes(1));
    expect(puts.mock.calls[0][0]).toBe('/incidents/7/links');
    expect(puts.mock.calls[0][1]).toEqual({
      risk_ids: [RISK],
      asset_ids: [ASSET],
      control_ids: [CONTROL],
    });
    expect(await screen.findByRole('link', { name: /srv-facturation/ })).toBeInTheDocument();
    expect(screen.getByText('Revue des accès')).toBeInTheDocument();
  });

  it('keeps the previous links when the server refuses', async () => {
    putResult = () => Promise.reject(new Error('refused'));
    wrap(<IncidentLinksSection incidentId={7} canWrite />);
    fireEvent.click(await screen.findByRole('button', { name: /Modifier les liens/ }));
    fireEvent.click(await screen.findByLabelText('Fraude'));
    fireEvent.click(screen.getByRole('button', { name: /Enregistrer les liens/ }));
    await waitFor(() => expect(puts).toHaveBeenCalledTimes(1));
    // Still editing, nothing lost.
    expect(await screen.findByRole('button', { name: /Enregistrer les liens/ })).toBeEnabled();
  });

  it('flags a linked record deleted since', async () => {
    detail = () =>
      Promise.resolve({
        data: {
          ...baseIncident,
          control_ids: [CONTROL],
          links: { risks: [], assets: [], controls: [{ id: CONTROL, label: '', deleted: true }] },
        },
      });
    wrap(<IncidentLinksSection incidentId={7} canWrite={false} />);
    expect(await screen.findByText('Élément supprimé')).toBeInTheDocument();
  });

  it('shows an error with a retry when the sheet cannot load', async () => {
    detail = () => Promise.reject(new Error('boom'));
    wrap(<IncidentLinksSection incidentId={7} canWrite />);
    const alert = await screen.findByRole('alert');
    expect(within(alert).getByRole('button', { name: /Réessayer/ })).toBeInTheDocument();
  });
});

describe('LinkedIncidents (#1933)', () => {
  it('lists the incidents of a risk, filtered by the server', async () => {
    wrap(<LinkedIncidents filter={{ risk_id: RISK }} />);
    const link = await screen.findByRole('link', { name: /INC-012/ });
    expect(link).toHaveAttribute('href', '/incidents/12/war-room');
    expect(gets).toHaveBeenCalledWith('/incidents', expect.objectContaining({ risk_id: RISK }));
  });

  it('says when there is none, and offers a retry on failure', async () => {
    listResult = () => Promise.resolve({ data: { incidents: [], total: 0 } });
    const { unmount } = wrap(<LinkedIncidents filter={{ asset_id: ASSET }} />);
    expect(await screen.findByText('Aucun incident relié.')).toBeInTheDocument();
    unmount();

    listResult = () => Promise.reject(new Error('boom'));
    wrap(<LinkedIncidents filter={{ asset_id: ASSET }} />);
    expect(await screen.findByRole('alert')).toHaveTextContent(/Réessayer/);
  });

  it('asks for nothing and says why when the role cannot read incidents', () => {
    signIn(['risks:read']);
    wrap(<LinkedIncidents filter={{ risk_id: RISK }} />);
    expect(screen.getByText('Votre rôle ne donne pas accès aux incidents.')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).toBeNull();
    expect(gets).not.toHaveBeenCalled();
  });
});
