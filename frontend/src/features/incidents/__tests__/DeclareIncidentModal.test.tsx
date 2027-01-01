// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1878: opened straight from /incidents, with no other page visited, the
// declaration form loads the tenant's assets and risks itself, and never says
// "no assets" or "no risks" while it is still asking or after a failure.

import { describe, it, expect, vi, beforeAll, beforeEach } from 'vitest';
import { render, screen, waitFor, fireEvent } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { useUIStore } from '../../../store/uiStore';
import { useRiskStore } from '../../../hooks/useRiskStore';
import { useAssetStore } from '../../../hooks/useAssetStore';
import { loadCatalog, loadScreenCatalogs } from '../../../i18n/catalog';

const gets = vi.fn<(url: string, params?: Record<string, unknown>) => void>();
const posts = vi.fn<(url: string, body: unknown) => void>();
let assetsResponse: () => Promise<{ data: unknown }>;
let risksResponse: (q?: string) => Promise<{ data: unknown }>;

const ASSET = 'aaaaaaaa-0000-4000-8000-000000000001';
const RISK_A = 'bbbbbbbb-0000-4000-8000-000000000002';
const RISK_FAR = 'cccccccc-0000-4000-8000-000000000003';

vi.mock('../../../lib/api', () => ({
  api: {
    get: (url: string, config?: { params?: Record<string, unknown> }) => {
      gets(url, config?.params);
      if (url === '/assets') return assetsResponse();
      if (url === '/risks') return risksResponse(config?.params?.q as string | undefined);
      if (url.startsWith('/ownership/assignable')) return Promise.resolve({ data: { users: [] } });
      return Promise.resolve({ data: {} });
    },
    post: (url: string, body: unknown) => {
      posts(url, body);
      return Promise.resolve({ data: { id: 7 } });
    },
    put: () => Promise.resolve({ data: {} }),
    patch: () => Promise.resolve({ data: {} }),
    delete: () => Promise.resolve({ data: {} }),
    interceptors: { request: { use: () => 0 }, response: { use: () => 0 } },
  },
  onMFARequired: () => () => undefined,
}));

import { DeclareIncidentModal } from '../DeclareIncidentModal';

function renderForm() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <DeclareIncidentModal onClose={() => undefined} />
    </QueryClientProvider>,
  );
}

const never = () => new Promise<{ data: unknown }>(() => undefined);

// The French words the app loads at start, so labels read as in production.
beforeAll(async () => {
  await loadCatalog('fr');
  await loadScreenCatalogs();
});

beforeEach(() => {
  gets.mockClear();
  posts.mockClear();
  useUIStore.setState({ lang: 'fr' });
  // The state a direct load of /incidents leaves: nobody filled these.
  useRiskStore.setState({ risks: [], total: 0 });
  useAssetStore.setState({ assets: [] });
  assetsResponse = () =>
    Promise.resolve({ data: [{ id: ASSET, name: 'srv-facturation', type: 'Server' }] });
  risksResponse = (q) =>
    Promise.resolve({
      data: q
        ? { items: [{ id: RISK_FAR, title: 'Fraude au virement' }], total: 1 }
        : { items: [{ id: RISK_A, title: 'Exfiltration de données' }], total: 120 },
    });
});

describe('DeclareIncidentModal (#1878)', () => {
  it('loads the assets and risks itself when the stores are empty', async () => {
    renderForm();

    expect(await screen.findByText('srv-facturation')).toBeInTheDocument();
    expect(await screen.findByText('Exfiltration de données')).toBeInTheDocument();
    expect(gets).toHaveBeenCalledWith('/assets', undefined);
    expect(gets.mock.calls.some(([url]) => url === '/risks')).toBe(true);
    expect(screen.queryByText(/Aucun actif/)).toBeNull();
    expect(screen.queryByText(/Aucun risque/)).toBeNull();
  });

  it('shows a loading state, never "no assets" or "no risks", while asking', () => {
    assetsResponse = never;
    risksResponse = never;
    renderForm();

    expect(screen.getAllByRole('status').length).toBeGreaterThanOrEqual(2);
    expect(screen.queryByText(/Aucun actif/)).toBeNull();
    expect(screen.queryByText(/Aucun risque/)).toBeNull();
  });

  it('shows an error with a retry on a failed load, and the incident can still be declared', async () => {
    let fail = true;
    assetsResponse = () =>
      fail
        ? Promise.reject(new Error('boom'))
        : Promise.resolve({ data: [{ id: ASSET, name: 'srv-facturation', type: 'Server' }] });
    renderForm();

    const alerts = await screen.findAllByRole('alert');
    expect(alerts.some((a) => /inventaire/i.test(a.textContent ?? ''))).toBe(true);
    expect(screen.queryByText(/Aucun actif/)).toBeNull();

    fireEvent.change(screen.getByPlaceholderText(/exfiltration suspectée/i), {
      target: { value: 'Rançongiciel sur le poste RH' },
    });
    fireEvent.change(screen.getByPlaceholderText(/Les faits/i), {
      target: { value: 'Écran de rançon constaté à 9 h.' },
    });
    fireEvent.click(screen.getByRole('button', { name: /^Déclarer$/ }));
    await waitFor(() => expect(posts).toHaveBeenCalledTimes(1));
    expect(posts.mock.calls[0][1]).toMatchObject({ asset_ids: [], risk_ids: [] });

    fail = false;
    fireEvent.click(screen.getAllByRole('button', { name: /Réessayer/ })[0]);
    expect(await screen.findByText('srv-facturation')).toBeInTheDocument();
  });

  it('finds an asset whatever its accents and case (#2035)', async () => {
    assetsResponse = () =>
      Promise.resolve({
        data: [
          { id: ASSET, name: 'Données de sécurité', type: 'Database' },
          { id: RISK_A, name: 'srv-facturation', type: 'Server' },
        ],
      });
    renderForm();
    await screen.findByText('srv-facturation');
    fireEvent.change(screen.getByLabelText(/Rechercher un actif/), {
      target: { value: 'SECURITE' },
    });
    expect(screen.getByText('Données de sécurité')).toBeInTheDocument();
    expect(screen.queryByText('srv-facturation')).toBeNull();
  });

  it('finds a risk beyond the first page by search, and keeps a ticked one listed', async () => {
    renderForm();
    fireEvent.click(await screen.findByLabelText('Exfiltration de données'));
    expect(screen.getByText(/1 risques affichés sur 120|Showing 1 of 120/)).toBeInTheDocument();

    fireEvent.change(screen.getByLabelText(/Rechercher un risque|Search risks/), {
      target: { value: 'fraude' },
    });
    expect(await screen.findByText('Fraude au virement')).toBeInTheDocument();
    expect(gets).toHaveBeenCalledWith('/risks', expect.objectContaining({ q: 'fraude' }));
    expect(screen.getByLabelText('Exfiltration de données')).toBeChecked();
  });

  it('says the description is required instead of silently refusing', async () => {
    renderForm();
    fireEvent.change(screen.getByPlaceholderText(/exfiltration suspectée/i), {
      target: { value: 'Rançongiciel' },
    });
    fireEvent.click(screen.getByRole('button', { name: /^Déclarer$/ }));

    expect(await screen.findByText(/Décrivez ce que l’on sait|Say what is known/)).toBeVisible();
    expect(posts).not.toHaveBeenCalled();
  });

  // #1959: the message used to appear on blur and push the form down between the
  // mousedown and the mouseup, so the first click on an asset was lost. jsdom has
  // no layout: what is held here is that the line exists, at its full height,
  // before the message does.
  it.each([
    ['title', /exfiltration suspectée/i, 'declare-title-error', /au moins 3 caractères/],
    ['description', /Les faits/i, 'declare-description-error', /Décrivez ce que l’on sait/],
  ])('keeps the error line of the %s in place before its message shows', (_, field, id, text) => {
    renderForm();
    const input = screen.getByPlaceholderText(field);
    const line = document.getElementById(id);
    expect(line).toBeEmptyDOMElement();
    expect(line).toHaveClass('min-h-[17px]', 'leading-[17px]');
    expect(input).not.toHaveAttribute('aria-describedby');

    fireEvent.blur(input);
    expect(document.getElementById(id)).toBe(line);
    expect(line).toHaveTextContent(text);
    expect(input).toHaveAttribute('aria-describedby', id);
  });

  it('labels types, roles and channels in French', async () => {
    renderForm();
    await screen.findByText('srv-facturation');
    expect(screen.getByRole('option', { name: 'Violation de données' })).toBeInTheDocument();
    expect(screen.getByRole('option', { name: 'Perte de données' })).toBeInTheDocument();
    expect(screen.getByRole('option', { name: 'Autre' })).toBeInTheDocument();
    expect(screen.getByRole('option', { name: 'Analyste sécurité' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Dans l’application' })).toBeInTheDocument();
    expect(screen.queryByRole('option', { name: 'data_loss' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'in_app' })).toBeNull();
  });
});
