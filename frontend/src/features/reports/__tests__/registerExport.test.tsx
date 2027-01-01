// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The "Register export" card of /reports (#2017): it called a route that does
// not exist, and its failure was a toast gone in four seconds. Only the network
// and sonner are replaced.

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { setExportGate } from '../../../lib/exportGate';
import { useUIStore } from '../../../store/uiStore';

const toast = vi.hoisted(() => ({ success: vi.fn(), error: vi.fn(), info: vi.fn() }));
vi.mock('sonner', () => ({ toast }));
const get = vi.fn();
vi.mock('../../../lib/api', () => ({ api: { get: (...a: unknown[]) => get(...a) } }));

import { ReportsScreen } from '../ReportsScreen';

interface Config {
  params?: { page: number; limit: number };
  signal?: AbortSignal;
}

let rows: Record<string, unknown>[];
let files: string[];
const makeRows = (n: number) =>
  Array.from({ length: n }, (_, i) => ({
    id: `r${i}`,
    title: i === 0 ? '=cmd|calc "x"' : `Risque ${i}`,
    score: 7.2,
    probability: 0.62,
    impact: 8,
    criticality: 'critical',
    status: 'open',
    ale_xaf: 2_000_000,
    ale_basis: 'entered',
  }));

function answer(url: string, config?: Config) {
  if (url === '/risks') {
    const { page, limit } = config!.params!;
    return Promise.resolve({
      data: { items: rows.slice((page - 1) * limit, page * limit), total: rows.length },
    });
  }
  if (url === '/risks/summary')
    return Promise.resolve({ data: { active: { fx: { currency: 'EUR', rate_xaf: 655.957 } } } });
  if (url === '/entitlements')
    return Promise.resolve({
      data: { plan: 'pro', features: { financial_quantification: { enabled: true } } },
    });
  // Everything else on the page is somebody else's: it stays pending.
  return new Promise(() => {});
}

function renderScreen(qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })) {
  return render(
    <QueryClientProvider client={qc}>
      <MemoryRouter>
        <ReportsScreen />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

/** The card's only button, whatever it says at the moment. */
const button = () =>
  within(screen.getByText('Export du registre').parentElement as HTMLElement).getByRole('button');
const pages = () =>
  get.mock.calls.filter((c) => c[0] === '/risks').map((c) => (c[1] as Config).params!.page);

const createObjectURL = URL.createObjectURL;
beforeEach(() => {
  useUIStore.setState({ lang: 'fr' });
  rows = makeRows(3);
  files = [];
  get.mockReset().mockImplementation(answer);
  Object.values(toast).forEach((f) => f.mockReset());
  URL.createObjectURL = ((blob: Blob) => {
    const reader = new FileReader();
    reader.onload = () => files.push(String(reader.result));
    reader.readAsText(blob);
    return 'blob:x';
  }) as typeof URL.createObjectURL;
  vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
});
afterEach(() => {
  cleanup();
  setExportGate(null);
  vi.restoreAllMocks();
  URL.createObjectURL = createObjectURL;
});

describe('register export card (#2017)', () => {
  it('writes every risk, beyond the first page, and never calls /risks/export', async () => {
    rows = makeRows(250);
    renderScreen();
    await userEvent.click(button());
    await waitFor(() => expect(files).toHaveLength(1));
    expect(pages()).toEqual([1, 2, 3]);
    expect(files[0].split('\n')).toHaveLength(251);
    expect(get.mock.calls.map((c) => c[0])).not.toContain('/risks/export');
    expect(toast.success).toHaveBeenCalledWith('250 risques exportés en CSV');
  });

  it('writes the register file: labels, currency, quotes and formulas guarded', async () => {
    renderScreen();
    await userEvent.click(button());
    await waitFor(() => expect(files).toHaveLength(1));
    const [header, first] = files[0].split('\n');
    expect(header).toContain('Score P×I×C inhérent (sur 30)');
    expect(header).toContain('ALE (M EUR)');
    expect(first).toContain(`"'=cmd|calc ""x"""`);
  });

  it('waits for the currency instead of writing blank amounts', async () => {
    let release = () => {};
    get.mockImplementation((url: string, config?: Config) =>
      url === '/risks/summary'
        ? new Promise((resolve) => {
            release = () => void answer(url).then(resolve);
          })
        : answer(url, config),
    );
    renderScreen();
    await userEvent.click(button());
    await waitFor(() => expect(pages()).toEqual([1]));
    await new Promise((r) => setTimeout(r, 20));
    expect(files).toHaveLength(0);
    expect(button()).toHaveAttribute('aria-busy', 'true');
    release();
    await waitFor(() => expect(files).toHaveLength(1));
    // 2 000 000 XAF at 655.957, in millions of euros.
    expect(files[0].split('\n')[1]).toContain('"0,003"');
  });

  it('reads the currency again once it changed, not the cached one', async () => {
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    qc.setQueryData(['risks', 'summary', 'all', ''], {
      active: { fx: { currency: 'USD', rate_xaf: 600 } },
    });
    // What changing the organisation's currency does.
    await qc.invalidateQueries({ queryKey: ['risks', 'summary'] });
    renderScreen(qc);
    await userEvent.click(button());
    await waitFor(() => expect(files).toHaveLength(1));
    expect(files[0]).toContain('ALE (M EUR)');
  });

  it('stops reading the register when the currency cannot be read', async () => {
    let signal: AbortSignal | undefined;
    get.mockImplementation((url: string, config?: Config) => {
      if (url === '/risks/summary') return Promise.reject(new Error('boom'));
      if (url !== '/risks') return answer(url, config);
      signal = config?.signal;
      return new Promise(() => {});
    });
    renderScreen();
    await userEvent.click(button());
    expect(await screen.findByRole('alert')).toBeVisible();
    expect(button()).toBeEnabled();
    expect(signal?.aborted).toBe(true);
  });

  it('is busy while it runs and ignores a second click', async () => {
    let release = () => {};
    get.mockImplementation((url: string, config?: Config) =>
      url === '/risks'
        ? new Promise((resolve) => {
            release = () => void answer(url, config).then(resolve);
          })
        : answer(url, config),
    );
    renderScreen();
    await userEvent.dblClick(button());
    expect(button()).toBeDisabled();
    expect(button()).toHaveAttribute('aria-busy', 'true');
    expect(pages()).toEqual([1]);
    release();
    await waitFor(() => expect(button()).toBeEnabled());
    await waitFor(() => expect(files).toHaveLength(1));
  });

  it('keeps the failure on the card, then clears it on a successful retry', async () => {
    get.mockImplementation((url: string, config?: Config) =>
      url === '/risks' ? Promise.reject(new Error('boom')) : answer(url, config),
    );
    renderScreen();
    await userEvent.click(button());
    expect(await screen.findByRole('alert')).toHaveTextContent('L’export a échoué');
    expect(button()).toHaveTextContent('Réessayer');
    expect(files).toHaveLength(0);

    get.mockImplementation(answer);
    await userEvent.click(button());
    await waitFor(() => expect(files).toHaveLength(1));
    expect(screen.queryByRole('alert')).toBeNull();
    expect(button()).toHaveTextContent('Générer');
  });

  it('says there is nothing to export, and downloads no empty file', async () => {
    rows = [];
    renderScreen();
    await userEvent.click(button());
    await waitFor(() => expect(toast.info).toHaveBeenCalledWith('Aucun risque à exporter.'));
    expect(files).toHaveLength(0);
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('reads nothing while exports wait for a confirmed address (#1869)', async () => {
    const explain = vi.fn();
    setExportGate({ blocked: () => true, explain });
    renderScreen();
    await userEvent.click(button());
    expect(explain).toHaveBeenCalledTimes(1);
    expect(pages()).toEqual([]);
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('abandons the export when the page is left', async () => {
    let signal: AbortSignal | undefined;
    get.mockImplementation((url: string, config?: Config) => {
      if (url !== '/risks') return answer(url, config);
      signal = config?.signal;
      return new Promise(() => {});
    });
    const { unmount } = renderScreen();
    await userEvent.click(button());
    await waitFor(() => expect(signal).toBeDefined());
    unmount();
    expect(signal?.aborted).toBe(true);
  });
});
