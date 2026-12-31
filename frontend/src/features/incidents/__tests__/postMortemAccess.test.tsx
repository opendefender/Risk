// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1937 — the post-mortem opened behind the incident drawer, Esc closed both,
// and the War Room's « Clore » ended on a bare « Clôture échouée ». A CRITICAL
// incident therefore could not be closed through the interface at all.
//
// #1941 — the review is now a page of its own; both entry points navigate to
// /incidents/:id/post-mortem instead of opening an overlay.

import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor, fireEvent } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { useUIStore } from '../../../store/uiStore';
import type { Incident, PostMortemView } from '../incidentService';

const toastError = vi.hoisted(() => vi.fn());
vi.mock('sonner', () => ({
  toast: { success: vi.fn(), error: toastError, warning: vi.fn() },
}));

const puts = vi.fn<(url: string, body: unknown) => void>();
let pmView: PostMortemView;
let putIncidentRefusal: string | null = null;

const incident: Incident = {
  id: 42,
  tenant_id: 't1',
  title: 'Rançongiciel sur le SI comptable',
  description: '',
  incident_type: 'ransomware',
  severity: 'critical',
  status: 'open',
  source: 'manual',
  reported_by: 'fatou@example.test',
  origin: 'manual',
  created_at: new Date().toISOString(),
  updated_at: new Date().toISOString(),
};

function view(status: 'draft' | 'published', missing: string[]): PostMortemView {
  return {
    post_mortem: {
      incident_id: 42,
      summary: '',
      root_cause: '',
      impact: '',
      timeline: [],
      corrective_actions: [],
      status,
      created_at: new Date().toISOString(),
    },
    missing,
    required: true,
  };
}

vi.mock('../../../lib/api', () => ({
  api: {
    get: (url: string) => {
      if (url === '/incidents/42') return Promise.resolve({ data: incident });
      if (url === '/incidents/42/post-mortem') return Promise.resolve({ data: pmView });
      if (url === '/incidents/42/timeline') return Promise.resolve({ data: [] });
      if (url === '/incidents/42/actions') return Promise.resolve({ data: [] });
      if (url === '/incidents')
        return Promise.resolve({ data: { incidents: [incident], total: 1 } });
      return Promise.resolve({ data: {} });
    },
    put: (url: string, body: unknown) => {
      puts(url, body);
      if (url === '/incidents/42' && putIncidentRefusal) {
        return Promise.reject(
          Object.assign(new Error('refused'), {
            isAxiosError: true,
            response: { status: 400, data: { error: putIncidentRefusal } },
          }),
        );
      }
      return Promise.resolve({ data: { ...incident, status: 'closed' } });
    },
    post: () => Promise.resolve({ data: {} }),
    delete: () => Promise.resolve({ data: {} }),
    interceptors: { request: { use: () => 0 }, response: { use: () => 0 } },
  },
  onMFARequired: () => () => undefined,
}));

import { IncidentDrawer } from '../IncidentDrawer';
import { WarRoom } from '../WarRoom';

function client() {
  return new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
}

function renderDrawer(onClose: () => void) {
  return render(
    <QueryClientProvider client={client()}>
      <MemoryRouter initialEntries={['/incidents']}>
        <Routes>
          <Route
            path="/incidents"
            element={<IncidentDrawer incident={incident} canWrite onClose={onClose} />}
          />
          <Route path="/incidents/:id/post-mortem" element={<p>page post-mortem</p>} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

function renderWarRoom() {
  return render(
    <QueryClientProvider client={client()}>
      <MemoryRouter initialEntries={['/incidents/42/war-room']}>
        <Routes>
          <Route path="/incidents/:id/war-room" element={<WarRoom />} />
          <Route path="/incidents" element={<p>registre</p>} />
          <Route path="/incidents/:id/post-mortem" element={<p>page post-mortem</p>} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

beforeEach(() => {
  puts.mockReset();
  toastError.mockReset();
  putIncidentRefusal = null;
  pmView = view('draft', ['summary', 'root_cause']);
  useUIStore.setState({ lang: 'fr' });
});

// What the API sends: English, with raw field keys. No screen may print it.
const SERVER_TEXT =
  'This incident is CRITICAL, so it cannot be closed until its post-mortem is published. Remaining: summary, root_cause';

describe('IncidentDrawer — post-mortem entry points (#1937, #1941)', () => {
  it('TestPostMortemDrawer_Success — the footer button opens the post-mortem page', async () => {
    const onClose = vi.fn();
    renderDrawer(onClose);
    const buttons = screen.getAllByRole('button', { name: /Post-mortem/ });
    fireEvent.click(buttons[buttons.length - 1]);

    expect(await screen.findByText('page post-mortem')).toBeInTheDocument();
    // No overlay is left behind: the drawer is gone with the route.
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('TestPostMortemDrawer_Banner — the « review required » banner opens the page too', async () => {
    renderDrawer(vi.fn());
    // The banner only exists once the review is known to be required.
    await waitFor(() =>
      expect(screen.getAllByRole('button', { name: /post-mortem/i }).length).toBeGreaterThan(1),
    );
    fireEvent.click(screen.getAllByRole('button', { name: /post-mortem/i })[0]);
    expect(await screen.findByText('page post-mortem')).toBeInTheDocument();
  });

  it.each([
    [
      'fr',
      ['summary', 'root_cause'],
      'Cet incident est ou a été critique : il ne pourra être clos qu’une fois son post-mortem publié. Reste à remplir : Résumé · Cause racine.',
    ],
    [
      'en',
      ['summary', 'root_cause'],
      'This incident is or has been critical: it can only be closed once its post-mortem is published. Still to fill in: Summary · Root cause.',
    ],
    [
      'fr',
      [],
      'Cet incident est ou a été critique : le post-mortem est complet, publiez-le pour pouvoir clore l’incident.',
    ],
    [
      'en',
      [],
      'This incident is or has been critical: the post-mortem is complete, publish it to be able to close the incident.',
    ],
  ] as const)(
    'TestPostMortemDrawer_BannerLanguage — the banner reads in %s, missing %j (#1962)',
    async (lang, missing, text) => {
      useUIStore.setState({ lang });
      pmView = { ...view('draft', []), missing: [...missing], blocks_closure: SERVER_TEXT };
      renderDrawer(vi.fn());
      expect(await screen.findByText(text)).toBeInTheDocument();
      expect(screen.queryByText(/This incident is CRITICAL|root_cause/)).toBeNull();
    },
  );

  it('TestIncidentDrawerSave_Unauthorized — a refused save shows the server reason', async () => {
    putIncidentRefusal = 'a CRITICAL incident cannot be closed without a published post-mortem';
    renderDrawer(vi.fn());
    fireEvent.change(screen.getByDisplayValue(incident.title), { target: { value: 'Autre' } });
    fireEvent.click(screen.getByRole('button', { name: /Enregistrer/ }));

    await waitFor(() =>
      expect(toastError).toHaveBeenCalledWith('L’incident n’a pas pu être mis à jour. Réessayez.', {
        description: putIncidentRefusal,
      }),
    );
  });
});

describe('WarRoom — closing a critical incident (#1937)', () => {
  it('TestWarRoomClose_NotFound — an unpublished review blocks « Clore » with what is missing and a way to finish it', async () => {
    renderWarRoom();
    fireEvent.click(await screen.findByRole('button', { name: /Clore l’incident/ }));

    const dialog = await screen.findByRole('alertdialog');
    await waitFor(() =>
      expect(screen.getByTestId('warroom-review-missing')).toHaveTextContent(
        'Reste à remplir : Résumé · Cause racine',
      ),
    );
    expect(screen.queryByRole('button', { name: /^Clore$/ })).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: /Compléter le post-mortem/ }));

    expect(dialog).not.toBeInTheDocument();
    expect(await screen.findByText('page post-mortem')).toBeInTheDocument();
    // Nothing was sent that the server was bound to refuse.
    expect(puts).not.toHaveBeenCalledWith('/incidents/42', expect.anything());
  });

  it('TestWarRoomClose_CompleteNotPublished — says the review only needs publishing', async () => {
    pmView = view('draft', []);
    renderWarRoom();
    fireEvent.click(await screen.findByRole('button', { name: /Clore l’incident/ }));
    await waitFor(() =>
      expect(screen.getByTestId('warroom-review-missing')).toHaveTextContent(
        'Le post-mortem est complet mais pas encore publié.',
      ),
    );
  });

  it('TestWarRoomClose_Success — a published review lets the incident close', async () => {
    pmView = view('published', []);
    renderWarRoom();
    fireEvent.click(await screen.findByRole('button', { name: /Clore l’incident/ }));
    fireEvent.click(await screen.findByRole('button', { name: /^Clore$/ }));

    await waitFor(() => expect(puts).toHaveBeenCalledWith('/incidents/42', { status: 'closed' }));
    expect(await screen.findByText('registre')).toBeInTheDocument();
  });

  it('TestWarRoomClose_Unauthorized — a refused close shows the server reason', async () => {
    pmView = view('published', []);
    putIncidentRefusal = 'the post-mortem module is not available on this deployment';
    renderWarRoom();
    fireEvent.click(await screen.findByRole('button', { name: /Clore l’incident/ }));
    fireEvent.click(await screen.findByRole('button', { name: /^Clore$/ }));

    await waitFor(() =>
      expect(toastError).toHaveBeenCalledWith('L’incident n’a pas pu être clos. Réessayez.', {
        description: putIncidentRefusal,
      }),
    );
  });
});
