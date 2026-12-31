// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1941 — the post-mortem is a page of its own: it autosaves (debounced PUT),
// imports the incident's recorded timeline, and links each corrective action
// to one of the incident's risks.

import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor, fireEvent, within } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { useUIStore } from '../../../store/uiStore';
import { useAuthStore } from '../../../hooks/useAuthStore';
import type {
  Incident,
  IncidentTimelineEvent,
  PostMortemInput,
  PostMortemView,
} from '../incidentService';
import {
  firstPostMortemError,
  fromLocalInput,
  importTimelineEvents,
  toLocalInput,
} from '../postMortemForm';

const toastError = vi.hoisted(() => vi.fn());
vi.mock('sonner', () => ({
  toast: { success: vi.fn(), error: toastError, warning: vi.fn() },
}));

const RISK_A = '11111111-1111-4111-8111-111111111111';
const RISK_B = '22222222-2222-4222-8222-222222222222';

const puts = vi.fn<(url: string, body: PostMortemInput) => void>();
let pmView: PostMortemView;
let incidentStatus = 200;
let putRefusal: { status: number; error: string } | null = null;
let events: IncidentTimelineEvent[] = [];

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
  risk_ids: [RISK_A, RISK_B],
  created_at: '2026-12-01T08:00:00Z',
  updated_at: '2026-12-01T08:00:00Z',
};

function view(status: 'draft' | 'published', patch: Partial<PostMortemView['post_mortem']> = {}) {
  return {
    post_mortem: {
      id: 'pm-1',
      incident_id: 42,
      summary: '',
      root_cause: '',
      impact: '',
      timeline: [{ at: '2026-12-01T08:00:00Z', title: 'Incident declared', kind: 'detection' }],
      corrective_actions: [],
      status,
      created_at: '2026-12-01T08:00:00Z',
      ...patch,
    },
    missing: ['summary', 'root_cause'],
    required: true,
  } satisfies PostMortemView;
}

function httpError(status: number, error: string) {
  return Object.assign(new Error(error), {
    isAxiosError: true,
    response: { status, data: { error } },
  });
}

vi.mock('../../../lib/api', () => ({
  api: {
    get: (url: string) => {
      if (url === '/incidents/42')
        return incidentStatus === 200
          ? Promise.resolve({ data: incident })
          : Promise.reject(httpError(incidentStatus, 'incident not found'));
      if (url === '/incidents/42/post-mortem')
        return incidentStatus === 200
          ? Promise.resolve({ data: pmView })
          : Promise.reject(httpError(incidentStatus, 'incident not found'));
      if (url === '/incidents/42/timeline') return Promise.resolve({ data: events });
      // A second incident, to prove the editor is reset when :id changes.
      if (url === '/incidents/43') return Promise.resolve({ data: { ...incident, id: 43 } });
      if (url === '/incidents/43/post-mortem')
        return Promise.resolve({
          data: view('draft', { incident_id: 43, summary: 'Revue de INC-43' }),
        });
      if (url === '/incidents/43/timeline') return Promise.resolve({ data: [] });
      if (url === `/risks/${RISK_A}`)
        return Promise.resolve({ data: { id: RISK_A, title: 'Chiffrement du SI comptable' } });
      if (url === `/risks/${RISK_B}`)
        return Promise.resolve({ data: { id: RISK_B, title: 'Perte des sauvegardes' } });
      return Promise.resolve({ data: {} });
    },
    put: (url: string, body: PostMortemInput) => {
      puts(url, body);
      if (putRefusal) return Promise.reject(httpError(putRefusal.status, putRefusal.error));
      return Promise.resolve({
        data: { ...pmView, post_mortem: { ...pmView.post_mortem, ...body } },
      });
    },
    post: () => Promise.resolve({ data: {} }),
    delete: () => Promise.resolve({ data: {} }),
    interceptors: { request: { use: () => 0 }, response: { use: () => 0 } },
  },
  onMFARequired: () => () => undefined,
}));

import { PostMortemPage } from '../PostMortemPage';
import { useNavigate } from 'react-router';

function GoTo43() {
  const navigate = useNavigate();
  return (
    <button type="button" onClick={() => navigate('/incidents/43/post-mortem')}>
      aller à INC-43
    </button>
  );
}

function renderPage() {
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return render(
    <QueryClientProvider client={qc}>
      <MemoryRouter initialEntries={['/incidents/42/post-mortem']}>
        <Routes>
          <Route
            path="/incidents/:id/post-mortem"
            element={
              <>
                <GoTo43 />
                <PostMortemPage />
              </>
            }
          />
          <Route path="/incidents/:id/war-room" element={<p>war room</p>} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

const summaryField = () =>
  screen.getByText('Résumé').closest('label')!.querySelector('textarea') as HTMLTextAreaElement;

const pmPuts = () => puts.mock.calls.filter(([url]) => url === '/incidents/42/post-mortem');

beforeEach(() => {
  puts.mockReset();
  pmView = view('draft');
  incidentStatus = 200;
  putRefusal = null;
  events = [];
  toastError.mockReset();
  useUIStore.setState({ lang: 'fr' });
  useAuthStore.setState({ hasPermission: () => true });
});

// What the API sends: English, with raw field keys. No screen may print it.
const SERVER_TEXT =
  'This incident is CRITICAL, so it cannot be closed until its post-mortem is published. Remaining: summary, root_cause';

describe('PostMortemPage (#1941)', () => {
  it('TestPostMortemPage_Typing — a review field keeps its element (and focus) while typing (#1937)', async () => {
    renderPage();
    await screen.findByRole('heading', { name: /INC-42/ });
    const summary = summaryField();

    fireEvent.change(summary, { target: { value: 'Un rançongiciel' } });

    // A component declared inside render remounted the textarea on every
    // keystroke, so the node typed into was gone after the first character.
    expect(summary.isConnected).toBe(true);
    expect(summaryField()).toBe(summary);
    expect(summary).toHaveValue('Un rançongiciel');
  });

  it('TestPostMortemPage_Success — autosaves once, debounced, after a burst of edits', async () => {
    renderPage();
    await screen.findByRole('heading', { name: /INC-42/ });

    fireEvent.change(summaryField(), { target: { value: 'L' } });
    fireEvent.change(summaryField(), { target: { value: 'Le SI' } });
    fireEvent.change(summaryField(), { target: { value: 'Le SI comptable a été chiffré.' } });

    // No request per keystroke.
    expect(pmPuts()).toHaveLength(0);

    await waitFor(() => expect(pmPuts()).toHaveLength(1), { timeout: 3000 });
    expect(pmPuts()[0][1].summary).toBe('Le SI comptable a été chiffré.');
    expect(await screen.findByTestId('pm-autosave')).toHaveTextContent(/Enregistré à/);
  });

  it('TestPostMortemPage_ImportTimeline — imports the incident events once', async () => {
    events = [
      {
        id: 1,
        incident_id: 42,
        event_type: 'severity_change',
        message: 'Sévérité relevée à CRITICAL',
        created_by: 'u1',
        created_at: '2026-12-01T08:20:00Z',
      },
      {
        id: 2,
        incident_id: 42,
        event_type: 'status_change',
        message: 'Statut : résolu',
        created_by: 'u1',
        created_at: '2026-12-01T11:00:00Z',
      },
    ];
    renderPage();
    const list = await screen.findByTestId('pm-incident-events');
    expect(within(list).getAllByRole('button', { name: /Importer/ })).toHaveLength(2);

    fireEvent.click(screen.getByRole('button', { name: /Tout importer/ }));

    expect(screen.getByDisplayValue('Sévérité relevée à CRITICAL')).toBeInTheDocument();
    expect(screen.getByDisplayValue('Statut : résolu')).toBeInTheDocument();
    expect(within(list).getAllByText('Importé')).toHaveLength(2);
    expect(screen.queryByRole('button', { name: /Tout importer/ })).toBeNull();

    await waitFor(() => expect(pmPuts()).toHaveLength(1), { timeout: 3000 });
    const titles = pmPuts()[0][1].timeline.map((t) => t.title);
    expect(titles).toEqual(['Incident declared', 'Sévérité relevée à CRITICAL', 'Statut : résolu']);
  });

  it('TestPostMortemPage_RiskLink — a corrective action names one of the incident risks', async () => {
    renderPage();
    await screen.findByRole('heading', { name: /INC-42/ });

    fireEvent.click(screen.getByRole('button', { name: /Ajouter une action/ }));
    fireEvent.change(screen.getByRole('textbox', { name: 'Action corrective' }), {
      target: { value: 'Isoler les sauvegardes du domaine' },
    });
    const riskSelect = screen.getByRole('combobox', { name: 'Risque traité' });
    await waitFor(() =>
      expect(
        within(riskSelect).getByRole('option', { name: 'Perte des sauvegardes' }),
      ).toBeInTheDocument(),
    );
    fireEvent.change(riskSelect, { target: { value: RISK_B } });

    await waitFor(() => expect(pmPuts().length).toBeGreaterThan(0), { timeout: 3000 });
    const last = pmPuts()[pmPuts().length - 1][1];
    expect(last.corrective_actions[0]).toMatchObject({
      title: 'Isoler les sauvegardes du domaine',
      risk_id: RISK_B,
    });
  });

  it('TestPostMortemPage_Published — a published review is read-only and never sent', async () => {
    pmView = {
      ...view('published', {
        summary: 'Chiffrement du SI comptable.',
        corrective_actions: [
          {
            id: 'a1',
            title: 'Isoler les sauvegardes',
            status: 'converted',
            mitigation_id: 'm1',
            risk_id: RISK_B,
          },
        ],
      }),
      missing: [],
    };
    renderPage();
    await screen.findByRole('heading', { name: /INC-42/ });

    expect(summaryField()).toBeDisabled();
    expect(screen.queryByRole('button', { name: /Publier/ })).toBeNull();
    expect(screen.queryByRole('button', { name: /Ajouter/ })).toBeNull();
    expect(screen.queryByTestId('pm-autosave')).toBeNull();
    // The converted action says which risk its plan hangs off.
    expect(
      await screen.findByText(/Suivi comme plan de traitement · Perte des sauvegardes/),
    ).toBeInTheDocument();
    expect(pmPuts()).toHaveLength(0);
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
    'TestPostMortemPage_BannerLanguage — the banner reads in %s, missing %j (#1962)',
    async (lang, missing, text) => {
      useUIStore.setState({ lang });
      pmView = { ...view('draft'), missing: [...missing], blocks_closure: SERVER_TEXT };
      renderPage();
      expect(await screen.findByText(text)).toBeInTheDocument();
      expect(screen.queryByText(/This incident is CRITICAL|root_cause/)).toBeNull();
    },
  );

  it.each([
    ['published', true],
    ['draft', false],
  ] as const)(
    'TestPostMortemPage_NoBanner — nothing blocks closure when %s, required=%s (#1962)',
    async (status, required) => {
      pmView = { ...view(status), required };
      renderPage();
      await screen.findByRole('heading', { name: /INC-42/ });
      expect(screen.queryByText(/est ou a été critique/)).toBeNull();
    },
  );

  it('TestPostMortemPage_NotFound — an unknown incident says so', async () => {
    incidentStatus = 404;
    renderPage();
    expect(await screen.findByText('Introuvable')).toBeInTheDocument();
    expect(pmPuts()).toHaveLength(0);
  });

  it('TestPostMortemPage_Unauthorized — a refused save shows the reason and a retry', async () => {
    putRefusal = { status: 403, error: 'missing permission incidents:update' };
    renderPage();
    await screen.findByRole('heading', { name: /INC-42/ });
    fireEvent.change(summaryField(), { target: { value: 'Brouillon' } });

    const status = await screen.findByText(/Échec de l’enregistrement/, {}, { timeout: 3000 });
    expect(status).toHaveTextContent('missing permission incidents:update');
    expect(pmPuts()).toHaveLength(1);

    putRefusal = null;
    fireEvent.click(screen.getByRole('button', { name: 'Réessayer' }));
    await waitFor(() => expect(pmPuts()).toHaveLength(2));
    expect(await screen.findByTestId('pm-autosave')).toHaveTextContent(/Enregistré à/);
  });

  it('TestPostMortemPage_LeaveFlush — leaving with an unsaved edit sends it', async () => {
    renderPage();
    await screen.findByRole('heading', { name: /INC-42/ });
    fireEvent.change(summaryField(), { target: { value: 'Écrit juste avant de partir' } });

    fireEvent.click(screen.getByTestId('detail-back'));

    expect(await screen.findByText('war room')).toBeInTheDocument();
    await waitFor(() => expect(pmPuts()).toHaveLength(1));
    expect(pmPuts()[0][1].summary).toBe('Écrit juste avant de partir');
  });
});

describe('PostMortemPage — review fixes (#1941)', () => {
  it('TestPostMortemPage_ReadOnlyWithoutUpdate — no incidents:update, no form and no save', async () => {
    useAuthStore.setState({ hasPermission: (p: string) => p !== 'incidents:update' });
    renderPage();
    await screen.findByRole('heading', { name: /INC-42/ });

    expect(screen.getByTestId('pm-readonly')).toBeInTheDocument();
    expect(summaryField()).toBeDisabled();
    expect(screen.queryByRole('button', { name: /Publier/ })).toBeNull();
    expect(screen.queryByTestId('pm-autosave')).toBeNull();
  });

  it('TestPostMortemPage_SwitchIncident — another incident gets its own draft, never the previous one', async () => {
    renderPage();
    await screen.findByRole('heading', { name: /INC-42/ });
    fireEvent.change(summaryField(), { target: { value: 'Brouillon de INC-42' } });

    fireEvent.click(screen.getByRole('button', { name: 'aller à INC-43' }));

    await screen.findByRole('heading', { name: /INC-43/ });
    expect(summaryField().value).toBe('Revue de INC-43');
    // The pending INC-42 edit was flushed to INC-42, and nothing reached INC-43.
    await waitFor(() => expect(pmPuts()).toHaveLength(1));
    expect(puts.mock.calls.some(([url]) => url === '/incidents/43/post-mortem')).toBe(false);
  });

  it('TestPostMortemPage_LeaveFlushFails — a refused flush on leaving is reported', async () => {
    putRefusal = { status: 500, error: 'database unavailable' };
    renderPage();
    await screen.findByRole('heading', { name: /INC-42/ });
    fireEvent.change(summaryField(), { target: { value: 'Perdu ?' } });

    fireEvent.click(screen.getByTestId('detail-back'));

    await screen.findByText('war room');
    await waitFor(() =>
      expect(toastError).toHaveBeenCalledWith('Brouillon non enregistré', expect.anything()),
    );
  });
});

describe('postMortemForm helpers (#1941)', () => {
  const tr = (fr: string) => fr;
  const base: PostMortemInput = {
    summary: '',
    root_cause: '',
    impact: '',
    timeline: [],
    corrective_actions: [],
  };

  it('refuses a corrective action that names a risk the incident is not linked to', () => {
    const form = {
      ...base,
      corrective_actions: [{ id: '', title: 'x', status: 'open', risk_id: 'foreign' }],
    };
    expect(firstPostMortemError(form, tr, [RISK_A])).toMatch(/pas lié à cet incident/);
    expect(
      firstPostMortemError(
        { ...form, corrective_actions: [{ ...form.corrective_actions[0], risk_id: RISK_A }] },
        tr,
        [RISK_A],
      ),
    ).toBeNull();
  });

  it('does not import an event twice and keeps the chronology in order', () => {
    const ev: IncidentTimelineEvent = {
      id: 1,
      incident_id: 42,
      event_type: 'assignment',
      message: 'Assigné à l’astreinte',
      created_by: 'u1',
      created_at: '2026-12-01T07:00:00Z',
    };
    const once = importTimelineEvents(
      [{ at: '2026-12-01T08:00:00Z', title: 'Incident declared' }],
      [ev],
    );
    expect(once.map((t) => t.title)).toEqual(['Assigné à l’astreinte', 'Incident declared']);
    expect(once[0].kind).toBe('escalation');
    expect(importTimelineEvents(once, [ev])).toHaveLength(2);
  });

  it('round-trips a datetime-local value and ignores a cleared input', () => {
    const iso = '2026-12-01T08:20:00.000Z';
    expect(fromLocalInput(toLocalInput(iso))).toBe(iso);
    expect(fromLocalInput('')).toBeNull();
    expect(toLocalInput('not a date')).toBe('');
  });
});
