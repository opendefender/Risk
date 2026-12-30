// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1937 — the post-mortem opened behind the incident drawer, Esc closed both,
// and the War Room's « Clore » ended on a bare « Clôture échouée ». A CRITICAL
// incident therefore could not be closed through the interface at all.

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
      <MemoryRouter>
        <IncidentDrawer incident={incident} canWrite onClose={onClose} />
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

describe('IncidentDrawer — post-mortem in front (#1937)', () => {
  it('TestPostMortemDrawer_Success — shows the post-mortem alone, then Esc returns to the drawer with its edits', async () => {
    const onClose = vi.fn();
    renderDrawer(onClose);

    const title = screen.getByDisplayValue(incident.title);
    fireEvent.change(title, { target: { value: 'Titre en cours de saisie' } });

    fireEvent.click(screen.getAllByRole('button', { name: /Post-mortem/ })[0]);

    // Only the review is on screen: no drawer dialog left to sit in front of it.
    const dialogs = await screen.findAllByRole('dialog');
    expect(dialogs).toHaveLength(1);
    expect(dialogs[0]).toHaveAttribute('aria-labelledby', 'post-mortem-title');

    fireEvent.keyDown(document, { key: 'Escape' });

    // Back to the drawer, not out of it — and the unsaved edit survived.
    expect(onClose).not.toHaveBeenCalled();
    await waitFor(() =>
      expect(screen.getByDisplayValue('Titre en cours de saisie')).toBeInTheDocument(),
    );

    fireEvent.keyDown(document, { key: 'Escape' });
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('TestPostMortemDrawer_CloseButton — the review close button returns to the drawer only', async () => {
    const onClose = vi.fn();
    renderDrawer(onClose);
    fireEvent.click(screen.getAllByRole('button', { name: /Post-mortem/ })[0]);
    await screen.findByText(/INC-42/);

    fireEvent.click(screen.getByRole('button', { name: 'Fermer' }));

    expect(onClose).not.toHaveBeenCalled();
    expect(await screen.findByRole('dialog', { name: /Rançongiciel/ })).toBeInTheDocument();
  });

  it('TestPostMortemTyping_Success — a review field keeps its element (and focus) while typing', async () => {
    renderDrawer(vi.fn());
    fireEvent.click(screen.getAllByRole('button', { name: /Post-mortem/ })[0]);
    const summary = await screen.findByRole('textbox', { name: /^Résumé/ });

    fireEvent.change(summary, { target: { value: 'Un rançongiciel' } });

    // A component declared inside render remounted the textarea on every
    // keystroke, so the node typed into was gone after the first character.
    expect(summary.isConnected).toBe(true);
    expect(screen.getByRole('textbox', { name: /^Résumé/ })).toBe(summary);
    expect(summary).toHaveValue('Un rançongiciel');
  });

  it('TestIncidentDrawerSave_Unauthorized — a refused save shows the server reason', async () => {
    putIncidentRefusal = 'a CRITICAL incident cannot be closed without a published post-mortem';
    renderDrawer(vi.fn());
    fireEvent.change(screen.getByDisplayValue(incident.title), { target: { value: 'Autre' } });
    fireEvent.click(screen.getByRole('button', { name: /Enregistrer/ }));

    await waitFor(() =>
      expect(toastError).toHaveBeenCalledWith('Mise à jour échouée', {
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
    expect(await screen.findByRole('dialog', { name: /Post-mortem/ })).toBeInTheDocument();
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
      expect(toastError).toHaveBeenCalledWith('Clôture échouée', {
        description: putIncidentRefusal,
      }),
    );
  });
});
