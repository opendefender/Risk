// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// A register left open while risks change elsewhere (#2024): the row and the
// panel follow, and the reader keeps their place. The store, the page and the
// realtime sync are the real ones; the network and the stream are replaced.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { act, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, useLocation } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { AxiosError, type AxiosResponse } from 'axios';

const bus = vi.hoisted(() => ({ event: new Set<(e: unknown) => void>() }));
vi.mock('../../../lib/realtime', () => ({
  realtime: {
    start: () => undefined,
    switchTenant: () => undefined,
    getStatus: () => ({ state: 'CONNECTED', cursor: 0, attempts: 0, lastFrameAt: 0 }),
    onStatus: () => () => undefined,
    onEvent: (l: (e: unknown) => void) => {
      bus.event.add(l);
      return () => bus.event.delete(l);
    },
    onResync: () => () => undefined,
  },
}));
vi.mock('../../../hooks/useAuthStore', () => ({
  useAuthStore: (selector: (s: { hasPermission: () => boolean }) => unknown) =>
    selector({ hasPermission: () => true }),
}));
vi.mock('../components/EditRiskModal', () => ({ EditRiskModal: () => null }));
vi.mock('../../mitigations/CreateMitigationModal', () => ({ CreateMitigationModal: () => null }));

const get = vi.fn();
const patch = vi.fn();
const post = vi.fn();
vi.mock('../../../lib/api', () => ({
  api: {
    get: (...a: unknown[]) => get(...a),
    post: (...a: unknown[]) => post(...a),
    patch: (...a: unknown[]) => patch(...a),
    delete: vi.fn(),
    defaults: { baseURL: '' },
  },
}));

import { useRiskStore, type Risk } from '../../../hooks/useRiskStore';
import { useUIStore } from '../../../store/uiStore';
import { useRealtimeQuerySync } from '../../realtime/useRealtime';
import { RiskRegisterPage } from '../RiskRegisterPage';

const risk = (id: string, title: string, score: number): Risk =>
  ({
    id,
    title,
    score,
    description: 'Scénario.',
    impact: 7,
    probability: 0.9,
    status: 'open',
    tags: [],
    source: 'manual',
    criticality: score >= 4 ? 'high' : 'medium',
    ale_xaf: null,
  }) as Risk;

let page: Risk[];
let details: Record<string, Risk>;
let listFails: boolean;
/** When set, an answer waits for it: the test decides the order, not the clock. */
let listGate: Promise<void> | null;
let detailGate: Promise<void> | null;

const notFound = () =>
  new AxiosError('gone', undefined, undefined, undefined, { status: 404 } as AxiosResponse);

const after = <T,>(ms: number, value: T) =>
  new Promise<T>((resolve) => setTimeout(() => resolve(value), ms));

function held() {
  let release: () => void = () => undefined;
  const promise = new Promise<void>((resolve) => (release = resolve));
  return { promise, release: () => release() };
}

function route(url: string) {
  if (url === '/risks')
    return listFails
      ? Promise.reject(new Error('down'))
      : (listGate ?? Promise.resolve()).then(() => ({ data: { items: page, total: 120 } }));
  const one = /^\/risks\/(r\d)$/.exec(url)?.[1];
  // Not in the same tick as the list: the panel must hold meanwhile.
  if (one)
    return (detailGate ?? after(50, undefined)).then(() => {
      if (!details[one]) throw notFound();
      return { data: details[one] };
    });
  if (url === '/risks/bulk/capabilities')
    return Promise.resolve({ data: { entity_type: 'risk', actions: ['change_status'] } });
  // Only the fact that it is asked again matters here.
  if (url.endsWith('/score-working') || url.endsWith('/smart-score'))
    return Promise.reject(new Error('not in this test'));
  if (url.endsWith('/transitions')) return Promise.resolve({ data: { options: [] } });
  return Promise.resolve({ data: {} });
}

function Sync() {
  useRealtimeQuerySync();
  return <output data-testid="address">{useLocation().search}</output>;
}

function open(path: string) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={qc}>
      <MemoryRouter initialEntries={[path]}>
        <Sync />
        <RiskRegisterPage />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

const scoreChanged = (id = 'r1') =>
  act(() =>
    bus.event.forEach((l) => l({ type: 'risk.score_changed', aggregate: { type: 'risk', id } })),
  );
const calls = (url: string) => get.mock.calls.filter((c) => c[0] === url);
const SOON = { timeout: 3_000 };

beforeEach(() => {
  window.localStorage.clear();
  useUIStore.setState({ lang: 'fr' });
  useRiskStore.setState({ risks: [], total: 0, isLoading: false, error: false });
  page = [risk('r1', 'Messagerie', 3.2), risk('r2', 'Fuite', 2.4)];
  details = { r1: page[0], r2: page[1] };
  listFails = false;
  listGate = null;
  detailGate = null;
  patch.mockReset();
  post.mockReset();
  get.mockReset();
  get.mockImplementation(route);
});

describe('a risk changes elsewhere', () => {
  it('updates the row and keeps the query, the address and the selection', async () => {
    open('/risks?page=2&q=mess&sort=score:asc');
    const box = await screen.findByTestId('row-select-r1');
    await userEvent.click(box);
    const address = screen.getByTestId('address').textContent;
    const asked = calls('/risks').at(-1)?.[1].params;

    page = [risk('r1', 'Messagerie', 6.3), page[1]];
    scoreChanged();

    await waitFor(() => expect(useRiskStore.getState().risks[0].score).toBe(6.3), SOON);
    expect(await screen.findByText(/6,3/)).toBeInTheDocument();
    expect(calls('/risks').at(-1)?.[1].params).toEqual(asked);
    expect(screen.getByTestId('address')).toHaveTextContent(address ?? '');
    expect(screen.getByTestId('bulk-count')).toHaveTextContent('1');
  });

  it('shows the new score in the open panel and reads its detail again', async () => {
    open('/risks?focus=r1&tab=score');
    const panel = await screen.findByTestId('risk-drawer');
    await waitFor(() => expect(workings()).toBeGreaterThan(0));
    const before = workings();

    page = [risk('r1', 'Messagerie', 6.3), page[1]];
    scoreChanged();

    await waitFor(() => expect(within(panel).getAllByText(/6,3/).length).toBeGreaterThan(0), SOON);
    expect(screen.getByTestId('risk-drawer')).toBe(panel);
    await waitFor(() => expect(workings()).toBeGreaterThan(before));
  });

  it('keeps the same panel open when the risk leaves the page', async () => {
    // Opened from the row: nothing has read this risk on its own yet.
    open('/risks');
    await userEvent.click(await screen.findByText('Messagerie'));
    const panel = await screen.findByTestId('risk-drawer');
    details.r1 = risk('r1', 'Messagerie', 6.3);
    page = [risk('r2', 'Fuite', 2.4)];
    scoreChanged();

    await waitFor(() => expect(within(panel).getAllByText(/6,3/).length).toBeGreaterThan(0), SOON);
    // The same element: it was not closed and opened again.
    expect(screen.getByTestId('risk-drawer')).toBe(panel);
  });

  it('says so when the open risk was deleted', async () => {
    open('/risks?focus=r1');
    await screen.findByTestId('risk-drawer');
    delete details.r1;
    page = [risk('r2', 'Fuite', 2.4)];
    scoreChanged();
    await waitFor(() => expect(screen.queryByTestId('risk-drawer')).not.toBeInTheDocument(), SOON);
    expect(screen.getByText('Risque indisponible')).toBeInTheDocument();
  });

  it('keeps the rows when the read fails', async () => {
    open('/risks');
    await screen.findByTestId('row-select-r1');
    const before = calls('/risks').length;
    listFails = true;
    scoreChanged();
    await waitFor(() => expect(calls('/risks').length).toBe(before + 1), SOON);
    expect(screen.getByTestId('row-select-r1')).toBeInTheDocument();
    expect(useRiskStore.getState().error).toBe(false);
  });

  it('does not count a selected row that left the page', async () => {
    open('/risks');
    await userEvent.click(await screen.findByTestId('row-select-r1'));
    await userEvent.click(screen.getByTestId('row-select-r2'));
    expect(screen.getByTestId('bulk-count')).toHaveTextContent('2');
    page = [page[1]];
    scoreChanged();
    await waitFor(() => expect(screen.getByTestId('bulk-count')).toHaveTextContent('1'), SOON);
  });

  it('reads the score detail again even when the score did not move, once per burst', async () => {
    open('/risks?focus=r1&tab=score');
    await screen.findByTestId('risk-drawer');
    await waitFor(() => expect(workings()).toBe(1));
    for (let i = 0; i < 20; i += 1) scoreChanged(`r${i}`);
    await waitFor(() => expect(workings()).toBe(2), SOON);
    await waitFor(() => expect(calls('/risks/r1/smart-score')).toHaveLength(2));
    expect(workings()).toBe(2);
  });

  it('keeps a panel opened while the list is being read', async () => {
    open('/risks');
    const title = await screen.findByText('Messagerie');
    const before = calls('/risks').length;
    page = [risk('r2', 'Fuite', 2.4)];
    details.r1 = risk('r1', 'Messagerie', 6.3);
    const gate = held();
    listGate = gate.promise;
    scoreChanged();
    await waitFor(() => expect(calls('/risks').length).toBe(before + 1), SOON);
    await userEvent.click(title);
    const panel = await screen.findByTestId('risk-drawer');
    gate.release();
    await waitFor(() => expect(within(panel).getAllByText(/6,3/).length).toBeGreaterThan(0), SOON);
    expect(screen.getByTestId('risk-drawer')).toBe(panel);
  });

  it('waits for a change the user is saving, then reads', async () => {
    let answer: (v: unknown) => void = () => undefined;
    patch.mockReturnValue(new Promise((resolve) => (answer = resolve)));
    open('/risks');
    await userEvent.click(await screen.findByTestId('cell-status-r1'));
    await userEvent.click(await screen.findByRole('option', { name: 'En cours' }));
    await waitFor(() => expect(patch).toHaveBeenCalled());
    const before = calls('/risks').length;
    scoreChanged();
    await act(() => after(1_500, undefined));
    expect(calls('/risks')).toHaveLength(before);
    expect(screen.getByTestId('cell-status-r1')).toHaveTextContent('En cours');

    page = [{ ...page[0], status: 'in_progress' }, page[1]];
    answer({ data: page[0] });
    await waitFor(() => expect(calls('/risks').length).toBeGreaterThan(before), SOON);
  });

  it('does not move the rows under a bulk preview', async () => {
    post.mockReturnValue(new Promise(() => undefined));
    open('/risks');
    await userEvent.click(await screen.findByTestId('row-select-r1'));
    await userEvent.click(await screen.findByTestId('bulk-action-status'));
    await userEvent.click(await screen.findByRole('option', { name: 'Atténué' }));
    await waitFor(() => expect(post).toHaveBeenCalled());
    const before = calls('/risks').length;
    scoreChanged();
    await act(() => after(1_500, undefined));
    expect(calls('/risks')).toHaveLength(before);
  });

  it('does not put an old value back in a panel whose risk is off the page', async () => {
    patch.mockReturnValue(new Promise(() => undefined));
    details.r3 = risk('r3', 'Ailleurs', 5);
    open('/risks?focus=r3');
    const panel = await screen.findByTestId('risk-drawer');
    await userEvent.click(within(panel).getByTestId('risk-drawer-status'));
    const choice = await screen.findByRole('option', { name: 'En cours' });
    const before = calls('/risks/r3').length;
    const gate = held();
    detailGate = gate.promise;
    scoreChanged('r3');
    await waitFor(() => expect(calls('/risks/r3').length).toBe(before + 1));
    act(() => choice.click());
    await waitFor(() => expect(patch).toHaveBeenCalled());
    gate.release();
    await act(() => after(50, undefined));
    expect(within(panel).getByTestId('risk-drawer-status')).toHaveTextContent('En cours');
  });
});

/** Reads of the score working. */
function workings() {
  return calls('/risks/r1/score-working').length;
}
