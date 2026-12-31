// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Topology on the redesign (#907): exposure paths, node panel, search, the
// layers (#1946), and the pure helpers behind them.

import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor, fireEvent, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { useUIStore } from '../../../store/uiStore';
import { useAuthStore } from '../../../hooks/useAuthStore';
import { highlightFor, neighbourhood, placeLabels, searchNodes } from '../topologyModel';
import type { TopologyEdge, TopologyNode } from '../topologyTypes';

const FW = 'f0000000-0000-4000-8000-000000000001';
const API = 'a0000000-0000-4000-8000-000000000002';
const DB = 'd0000000-0000-4000-8000-000000000003';
const AD = 'ad000000-0000-4000-8000-000000000004';
const E1 = 'e1000000-0000-4000-8000-000000000001';
const E2 = 'e2000000-0000-4000-8000-000000000002';
const E3 = 'e3000000-0000-4000-8000-000000000003';

const node = (id: string, name: string, criticality: string, exposed = false): TopologyNode =>
  ({
    id,
    name,
    type: 'Serveur',
    criticality,
    zone: 'dc',
    internet_exposed: exposed,
    risk_count: 1,
    max_risk_score: 6.4,
    vuln_count: 2,
    kev_count: id === AD ? 1 : 0,
    slug: id === AD ? 'ad-dc-01' : undefined,
    category: id === API ? 'application' : 'server',
    degree: 1,
  }) as TopologyNode;
const NODES = [
  node(FW, 'Pare-feu périmétrique', 'HIGH', true),
  node(API, 'API banque mobile', 'HIGH'),
  node(DB, 'Base clients', 'CRITICAL'),
  node(AD, 'Contrôleur de domaine AD', 'CRITICAL'),
];
const EDGES = [
  { id: E1, source: FW, target: API, type: 'connects_to', raw_type: 'connects_to' },
  { id: E2, source: API, target: DB, type: 'depends_on', raw_type: 'depends_on' },
  { id: E3, source: FW, target: AD, type: 'connects_to', raw_type: 'connects_to' },
] as TopologyEdge[];

let topology: unknown;
const patches = vi.fn<(url: string, body: unknown) => Promise<{ data: unknown }>>();
vi.mock('../../../lib/api', () => ({
  api: {
    get: (url: string) => {
      if (url === '/attack-surface/topology')
        return topology instanceof Error
          ? Promise.reject(topology)
          : Promise.resolve({ data: topology });
      if (url.startsWith('/assets/') && !url.endsWith('/analysis'))
        return Promise.resolve({
          data: { id: url.split('/')[2], attributes: { network_zone: 'dmz' } },
        });
      if (url.startsWith('/asset-dependencies')) return Promise.resolve({ data: [] });
      if (url.endsWith('/analysis'))
        return Promise.resolve({
          data: {
            asset_id: AD,
            criticality: 'CRITICAL',
            internet_facing: false,
            by_severity: { critical: 0, high: 1, medium: 0, low: 0 },
            open: 1,
            kev_open: 1,
            overdue: 0,
            resolved: 0,
            last_detected_at: '2026-10-08T00:00:00Z',
            truncated: false,
            vulnerabilities: [],
            risks: [],
            findings: [{ code: 'kev_open', count: 1 }],
            next_action: null,
          },
        });
      return Promise.resolve({ data: {} });
    },
    post: () => Promise.resolve({ data: {} }),
    patch: (url: string, body: unknown) => patches(url, body),
    put: (url: string, body: unknown) => patches(url, body),
    delete: () => Promise.resolve({ data: {} }),
    interceptors: { request: { use: () => 0 }, response: { use: () => 0 } },
  },
  onMFARequired: () => () => undefined,
}));

import TopologyView from '../TopologyView';

function Where() {
  const l = useLocation();
  return <div data-testid="where">{l.search}</div>;
}

function renderPage() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={['/assets/topology']}>
        <Routes>
          <Route path="*" element={<TopologyView />} />
        </Routes>
        <Where />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

beforeEach(() => {
  patches.mockReset();
  useUIStore.setState({ lang: 'fr' });
  useAuthStore.setState({
    user: {
      id: 'u',
      email: 'u@example.test',
      username: 'u',
      full_name: 'U',
      role: '',
      tenant_id: 'org-a',
      permissions: ['*'],
    },
  });
  topology = {
    nodes: NODES,
    edges: EDGES,
    zones: [{ key: 'dc', label: 'DC Dakar', count: 4 }],
    truncated: false,
    exposure_paths: [
      { asset_ids: [FW, AD], edge_ids: [E3], hops: 2 },
      { asset_ids: [FW, API, DB], edge_ids: [E1, E2], hops: 3 },
    ],
  };
});

describe('#907 — topology helpers', () => {
  it('reads a node’s neighbourhood both ways', () => {
    const n = neighbourhood(EDGES, API);
    expect(n.up).toEqual([DB]);
    expect(n.down).toEqual([FW]);
    expect(n.edges).toEqual([E1, E2]);
  });

  it('highlights a chain first, then paths, then the neighbourhood', () => {
    const chain = { nodes: new Set([AD]), edges: new Set<string>() };
    expect(highlightFor({ chain, edges: EDGES })).toBe(chain);
    const paths = highlightFor({
      paths: [{ asset_ids: [FW, AD], edge_ids: [E3], hops: 2 }],
      edges: EDGES,
    });
    expect([...(paths?.nodes ?? [])]).toEqual([FW, AD]);
    const sel = highlightFor({ selectedId: DB, edges: EDGES });
    expect([...(sel?.nodes ?? [])].sort()).toEqual([API, DB].sort());
    expect(highlightFor({ edges: EDGES })).toBeNull();
  });

  it('searches names without accents, prefixes first', () => {
    expect(searchNodes(NODES, 'controleur').map((n) => n.name)).toEqual([
      'Contrôleur de domaine AD',
    ]);
    expect(searchNodes(NODES, 'ba').map((n) => n.name)).toEqual([
      'Base clients',
      'API banque mobile',
    ]);
    expect(searchNodes(NODES, '  ')).toEqual([]);
  });
});

describe('#907 — label placement', () => {
  it('moves a colliding label to a free side, drops it when there is none', () => {
    const nodes = [
      { x: 0, y: 0, r: 5 },
      { x: 40, y: 0, r: 5 },
    ];
    const placed = placeLabels(
      [
        { id: 'a', x: 0, y: 0, r: 5, width: 50, height: 10, priority: 2 },
        { id: 'b', x: 40, y: 0, r: 5, width: 50, height: 10, priority: 1 },
      ],
      nodes,
      2,
    );
    // a's right side is blocked by b's node, so its label goes left.
    const a = placed.find((p) => p.id === 'a');
    expect(a && a.x < 0).toBe(true);
    expect(placed.find((p) => p.id === 'b')).toBeDefined();

    // A label boxed in on every side is dropped, unless it must show.
    const crowd = [
      { x: 0, y: 0, r: 5 },
      { x: 12, y: 0, r: 6 },
      { x: -12, y: 0, r: 6 },
      { x: 0, y: -12, r: 6 },
      { x: 0, y: 12, r: 6 },
    ];
    const boxed = { id: 'c', x: 0, y: 0, r: 5, width: 20, height: 8, priority: 1 };
    expect(placeLabels([boxed], crowd, 1)).toHaveLength(0);
    expect(placeLabels([{ ...boxed, mustShow: true }], crowd, 1)).toHaveLength(1);
  });
});

describe('#907 — topology page', () => {
  it('lists the exposure paths from the internet, shortest first', async () => {
    renderPage();
    const paths = await screen.findAllByTestId('topo-path');
    expect(paths).toHaveLength(2);
    expect(paths[0]).toHaveTextContent('Chemin 1');
    expect(paths[0]).toHaveTextContent('2 étapes');
    expect(paths[0]).toHaveTextContent('InternetPare-feu périmétriqueContrôleur de domaine AD');
    // What is at stake on the target.
    expect(paths[0]).toHaveTextContent('1 KEV');
    expect(paths[0]).toHaveTextContent('2 vulnérabilités ouvertes');
    expect(paths[1]).toHaveTextContent(
      'InternetPare-feu périmétriqueAPI banque mobileBase clients',
    );
    expect(screen.getByTestId('topo-paths')).toHaveTextContent(
      '2 chemins relient Internet à un actif critique en 3 étapes au plus.',
    );
    fireEvent.click(paths[0]);
    expect(paths[0]).toHaveAttribute('aria-pressed', 'true');
  });

  it('says so when no asset is declared exposed', async () => {
    topology = {
      ...(topology as object),
      nodes: NODES.map((n) => ({ ...n, internet_exposed: false })),
      exposure_paths: [],
    };
    renderPage();
    expect(await screen.findByTestId('topo-paths')).toHaveTextContent(
      "Aucun actif n'est déclaré exposé",
    );
    // An editor can declare them from here; likely ones are pre-ticked.
    patches.mockResolvedValue({ data: {} });
    fireEvent.click(screen.getByTestId('topo-declare'));
    const list = await screen.findByTestId('declare-list');
    expect(within(list).getAllByRole('checkbox')).toHaveLength(4);
    fireEvent.click(within(list).getByLabelText('API banque mobile'));
    fireEvent.click(screen.getByRole('button', { name: 'Déclarer 1 actif' }));
    await waitFor(() =>
      expect(patches).toHaveBeenCalledWith(`/assets/${API}`, {
        // Unclassified in the fixture: the category comes from its type.
        category: 'application',
        attributes: { network_zone: 'dmz', internet_exposed: true },
      }),
    );
  });

  it('without dependencies, "Ajouter des dépendances" opens the editor on the most critical asset', async () => {
    topology = { ...(topology as object), edges: [], exposure_paths: [] };
    renderPage();
    fireEvent.click(await screen.findByTestId('topo-add-deps'));
    const panel = await screen.findByTestId('topo-node');
    expect(panel).toHaveTextContent(/Base clients|Contrôleur de domaine AD/);
    expect(within(panel).getByTestId('topo-deps')).toBeInTheDocument();
  });

  it('search centres on an asset and opens its panel with its exposure', async () => {
    renderPage();
    await screen.findAllByTestId('topo-path');
    fireEvent.change(screen.getByTestId('topo-search'), { target: { value: 'contro' } });
    fireEvent.keyDown(screen.getByTestId('topo-search'), { key: 'Enter' });
    const panel = await screen.findByTestId('topo-node');
    expect(panel).toHaveTextContent('Contrôleur de domaine AD');
    expect(panel).toHaveTextContent('ad-dc-01');
    expect(await within(panel).findByTestId('exposure-digest')).toHaveTextContent(
      '1 vulnérabilité exploitée activement',
    );
    expect(within(panel).getByText('Pare-feu périmétrique')).toBeInTheDocument();
    fireEvent.click(within(panel).getByRole('button', { name: "Ouvrir l'actif" }));
    await waitFor(() =>
      expect(screen.getByTestId('where')).toHaveTextContent(`drawer=asset&entity=${AD}`),
    );
  });

  it('opens on the layers, and has no list any more (#1946)', async () => {
    renderPage();
    expect(await screen.findByTestId('topo-layers')).toBeInTheDocument();
    expect(screen.getAllByRole('tab').map((el) => el.textContent)).toEqual(['Couches', 'Univers']);
    expect(screen.getByRole('tab', { name: 'Couches' })).toHaveAttribute('aria-selected', 'true');
    fireEvent.click(screen.getByRole('tab', { name: 'Univers' }));
    expect(await screen.findByTestId('topo-canvas')).toBeInTheDocument();
  });

  it('selecting an asset lights its whole chain and counts what stops with it', async () => {
    renderPage();
    const db = await screen.findByRole('button', {
      name: 'Base clients, Serveur, criticité Critique, 1 lien',
    });
    fireEvent.click(db);
    expect(db).toHaveAttribute('aria-pressed', 'true');
    // The firewall is two links away; the domain controller is not in the chain.
    const lit = (name: RegExp) => screen.getByRole('button', { name }).dataset.lit;
    expect(lit(/^API banque mobile,/)).toBe('true');
    expect(lit(/^Pare-feu périmétrique,/)).toBe('true');
    expect(lit(/^Contrôleur de domaine AD,/)).toBe('false');
    expect(await screen.findByTestId('topo-impact')).toHaveTextContent(
      '2actifs s’arrêtent avec lui',
    );
    // A second click lets go.
    fireEvent.click(db);
    expect(lit(/^Contrôleur de domaine AD,/)).toBe('true');
    expect(screen.queryByTestId('topo-node')).toBeNull();
  });

  /** A gateway that 40 workstations rely on: far more than a closed band shows. */
  const crowd = () => {
    const pcs = Array.from({ length: 40 }, (_, i) => ({
      ...node(`pc-${i}`, `Poste ${i}`, 'LOW'),
      type: 'Laptop',
    }));
    topology = {
      ...(topology as object),
      nodes: [...pcs, { ...node('gw', 'Passerelle VPN', 'HIGH'), type: 'Network' }, NODES[3]],
      edges: pcs.map((p) => ({ id: `l-${p.id}`, source: p.id, target: 'gw', type: 'depends_on' })),
      exposure_paths: [],
    };
  };

  it('a closed layer never hides an asset that stops with the selection', async () => {
    crowd();
    renderPage();
    await screen.findByTestId('topo-layers');
    const pcs = () =>
      screen.getAllByTestId('topo-asset').filter((el) => el.title.startsWith('Poste '));
    expect(pcs().length).toBeLessThan(40);
    // The button opens the layer, and closes it again.
    fireEvent.click(screen.getByText(/^Voir \d+ autres$/));
    expect(pcs()).toHaveLength(40);
    fireEvent.click(screen.getByText('Réduire'));
    fireEvent.click(screen.getByTitle('Passerelle VPN'));
    expect(pcs()).toHaveLength(40);
    for (const pc of pcs()) expect(pc).toHaveAccessibleName(/s’arrête avec lui$/);
    expect(screen.getByTestId('topo-impact')).toHaveTextContent('40');
  });

  it('exports every asset, closed layers included, with the layer names', async () => {
    crowd();
    const blobs: Blob[] = [];
    const make = vi.fn((b: Blob) => {
      blobs.push(b);
      return 'blob:x';
    });
    vi.stubGlobal('URL', Object.assign(URL, { createObjectURL: make, revokeObjectURL: vi.fn() }));
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    renderPage();
    await screen.findByTestId('topo-layers');
    await userEvent.click(screen.getByRole('button', { name: 'Exporter' }));
    await userEvent.click(await screen.findByText('Exporter en SVG'));
    await waitFor(() => expect(blobs).toHaveLength(1));
    const svg = await new Promise<string>((resolve) => {
      const reader = new FileReader();
      reader.onload = () => resolve(String(reader.result));
      reader.readAsText(blobs[0]);
    });
    for (let i = 0; i < 40; i++) expect(svg).toContain(`>Poste ${i}<`);
    expect(svg).toContain('>Postes de travail<');
    click.mockRestore();
    vi.unstubAllGlobals();
  });

  it('works with the keyboard alone', async () => {
    const user = userEvent.setup();
    renderPage();
    const db = await screen.findByRole('button', { name: /^Base clients,/ });
    while (document.activeElement !== db) {
      await user.tab();
      if (document.activeElement === document.body) throw new Error('never reached');
    }
    await user.keyboard('{Enter}');
    expect(db).toHaveAttribute('aria-pressed', 'true');
    expect(await screen.findByTestId('topo-node')).toHaveTextContent('Base clients');
  });

  it('a new selection takes over from the exposure paths', async () => {
    renderPage();
    const first = await screen.findByTestId('topo-first');
    fireEvent.click(screen.getByRole('button', { name: 'Chemins depuis Internet' }));
    const asset = (name: RegExp) => screen.getByRole('button', { name });
    expect(asset(/^Contrôleur de domaine AD,/)).toHaveAccessibleName(/chaîne ou chemin affiché$/);
    fireEvent.click(within(first).getByRole('button', { name: /^Base clients/ }));
    await screen.findByTestId('topo-node');
    expect(asset(/^Contrôleur de domaine AD,/).dataset.lit).toBe('false');
    expect(asset(/^API banque mobile,/)).toHaveAccessibleName(/s’arrête avec lui$/);
  });

  it('shows an error with a retry when the topology cannot load', async () => {
    topology = new Error('down');
    renderPage();
    expect(await screen.findByRole('button', { name: /Réessayer/ })).toBeInTheDocument();
    expect(screen.queryByTestId('topo-layers')).toBeNull();
  });

  it('says "au moins" when the estate is cut', async () => {
    topology = { ...(topology as object), truncated: true, node_limit: 4 };
    renderPage();
    fireEvent.click(await screen.findByRole('button', { name: /^Base clients,/ }));
    expect(await screen.findByTestId('topo-impact')).toHaveTextContent('au moins 2');
    // Nothing found is not a proof either.
    fireEvent.click(screen.getByRole('button', { name: /^Pare-feu périmétrique,/ }));
    expect(screen.getByTestId('topo-impact')).toHaveTextContent('Aucun autre actif chargé');
  });

  it('lists the assets to protect first, and opens the one picked', async () => {
    renderPage();
    const first = await screen.findByTestId('topo-first');
    const rows = within(first).getAllByRole('button');
    expect(rows.map((r) => r.textContent)).toEqual([
      'Base clients2 touchés',
      'API banque mobile1 touché',
      'Contrôleur de domaine AD1 touché',
    ]);
    fireEvent.click(rows[0]);
    expect(await screen.findByTestId('topo-node')).toHaveTextContent('Base clients');
  });

  it('an empty estate says what to do', async () => {
    topology = { nodes: [], edges: [], zones: [], truncated: false, exposure_paths: [] };
    renderPage();
    expect(await screen.findByText('Aucun actif à cartographier.')).toBeInTheDocument();
  });
});
