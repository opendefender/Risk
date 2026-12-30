// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The layered topology: which band an asset belongs to, what stops with it, and
// where each asset sits. Pure functions, so the rules are tested without a DOM.

import type { Highlight } from './topologyModel';
import type { TopologyEdge, TopologyNode } from './topologyTypes';

/** Top to bottom, from the people to the data. */
export const LAYERS = ['user', 'network', 'platform', 'application', 'data', 'misc'] as const;
export type Layer = (typeof LAYERS)[number];

/** Asset types and categories, lower case. Anything absent lands in `misc`. */
const LAYER_OF: Record<string, Layer> = {
  workstation: 'user',
  laptop: 'user',
  network: 'network',
  server: 'platform',
  vm: 'platform',
  container: 'platform',
  function: 'platform',
  infrastructure: 'platform',
  cloud: 'platform',
  application: 'application',
  saas: 'application',
  identity: 'application',
  repository: 'application',
  database: 'data',
  storage: 'data',
  data_processing: 'data',
};

/** The type is the more precise of the two; the category catches free-text types. */
export function kindOf(node: TopologyNode): string {
  const type = (node.type ?? '').toLowerCase();
  if (type in LAYER_OF) return type;
  return (node.category ?? '').toLowerCase();
}

export function layerOf(node: TopologyNode): Layer {
  return LAYER_OF[kindOf(node)] ?? 'misc';
}

/* --------------------------------------------------------------- reach */

type Adjacency = Map<string, string[]>;

function adjacency(edges: readonly TopologyEdge[], direction: 'dependents' | 'needs'): Adjacency {
  const out: Adjacency = new Map();
  for (const e of edges) {
    const [from, to] = direction === 'dependents' ? [e.target, e.source] : [e.source, e.target];
    const list = out.get(from);
    if (list) list.push(to);
    else out.set(from, [to]);
  }
  return out;
}

function walk(next: Adjacency, id: string): Set<string> {
  const seen = new Set<string>([id]);
  const stack = [id];
  for (let cur = stack.pop(); cur !== undefined; cur = stack.pop()) {
    for (const to of next.get(cur) ?? []) {
      if (seen.has(to)) continue;
      seen.add(to);
      stack.push(to);
    }
  }
  seen.delete(id);
  return seen;
}

/**
 * Everything linked to `id` in one direction, directly or in a chain.
 * `dependents`: the assets that stop with it. `needs`: the ones it relies on.
 */
export function reach(
  edges: readonly TopologyEdge[],
  id: string,
  direction: 'dependents' | 'needs',
): Set<string> {
  return walk(adjacency(edges, direction), id);
}

/** For every asset, how many others stop with it. */
export function impactCounts(
  nodes: readonly TopologyNode[],
  edges: readonly TopologyEdge[],
): Map<string, number> {
  const next = adjacency(edges, 'dependents');
  return new Map(nodes.map((n) => [n.id, next.has(n.id) ? walk(next, n.id).size : 0]));
}

/* --------------------------------------------------------------- light */

/** `hit` stops with the selection, `needs` is what it relies on. */
export type Tone = 'rest' | 'hit' | 'needs' | 'dim';

export interface Light {
  /** Something is selected or followed, so the rest steps back. */
  on: boolean;
  /** A compromise chain or exposure path is shown, not a selection. */
  following: boolean;
  /** Every asset that is lit. */
  ids: ReadonlySet<string>;
  node: (id: string) => Tone;
  edge: (e: TopologyEdge) => Tone;
}

/** What is lit, for both views and the export. A followed route wins. */
export function lightOf(opts: {
  selectedId: string | null;
  hit: ReadonlySet<string>;
  needs: ReadonlySet<string>;
  route: Highlight | null;
}): Light {
  const { selectedId, hit, needs, route } = opts;
  if (route) {
    return {
      on: true,
      following: true,
      ids: route.nodes,
      node: (id) => (route.nodes.has(id) ? 'hit' : 'dim'),
      edge: (e) => (route.edges.has(e.id) ? 'hit' : 'dim'),
    };
  }
  if (selectedId === null) {
    return {
      on: false,
      following: false,
      ids: new Set(),
      node: () => 'rest',
      edge: () => 'rest',
    };
  }
  const stops = (id: string) => id === selectedId || hit.has(id);
  const needed = (id: string) => id === selectedId || needs.has(id);
  return {
    on: true,
    following: false,
    ids: new Set([selectedId, ...hit, ...needs]),
    node: (id) => (stops(id) ? 'hit' : needed(id) ? 'needs' : 'dim'),
    edge: (e) => {
      if (stops(e.source) && stops(e.target)) return 'hit';
      return needed(e.source) && needed(e.target) ? 'needs' : 'dim';
    },
  };
}

/* -------------------------------------------------------------- layout */

export const NODE_SIZE: Record<TopologyNode['criticality'], number> = {
  CRITICAL: 46,
  HIGH: 40,
  MEDIUM: 34,
  LOW: 30,
};

const SLOT = 116;
const MAX_STEP = 190;
const MAX_NAME = 160;
const ROW = 78;
const BAND_PAD = 10;
const BAND_GAP = 8;
const LABEL = 120;
const MORE = 36;
/** Under this width the band's name goes above its assets instead of beside. */
const NARROW = 640;
/** Rows shown before a band asks to be opened. */
const COLLAPSED_ROWS = 2;

export interface PlacedNode {
  node: TopologyNode;
  x: number;
  y: number;
  size: number;
  /** Room for the asset's name. */
  width: number;
}

export interface Band {
  layer: Layer;
  top: number;
  height: number;
  total: number;
  hidden: number;
  /** More assets than a closed band shows, so it gets an open/close button. */
  foldable: boolean;
}

export interface LayersLayout {
  bands: Band[];
  placed: PlacedNode[];
  height: number;
  narrow: boolean;
}

/**
 * Orders each band so that linked assets sit near each other: every asset moves
 * towards the average position of its neighbours, a few times over.
 */
function untangle(bands: TopologyNode[][], edges: readonly TopologyEdge[]): TopologyNode[][] {
  const at = new Map<string, number>();
  const record = (band: TopologyNode[]) =>
    band.forEach((n, i) => at.set(n.id, (i + 0.5) / band.length));
  bands.forEach(record);

  const near = new Map<string, string[]>();
  for (const e of edges) {
    if (!at.has(e.source) || !at.has(e.target)) continue;
    near.set(e.source, [...(near.get(e.source) ?? []), e.target]);
    near.set(e.target, [...(near.get(e.target) ?? []), e.source]);
  }

  let current = bands;
  for (let pass = 0; pass < 6; pass++) {
    current = current.map((band) => {
      const pull = new Map(
        band.map((n) => {
          const ids = near.get(n.id) ?? [];
          const own = at.get(n.id) ?? 0.5;
          return [n.id, ids.reduce((sum, id) => sum + (at.get(id) ?? 0.5), own) / (ids.length + 1)];
        }),
      );
      const next = [...band].sort((a, b) => (pull.get(a.id) ?? 0) - (pull.get(b.id) ?? 0));
      record(next);
      return next;
    });
  }
  return current;
}

export function layoutLayers(opts: {
  nodes: readonly TopologyNode[];
  edges: readonly TopologyEdge[];
  width: number;
  impact: ReadonlyMap<string, number>;
  opened: ReadonlySet<Layer>;
  /** Always drawn, even in a closed band: the selection and all it lights. */
  keep?: ReadonlySet<string>;
}): LayersLayout {
  const { nodes, edges, width, impact, opened, keep } = opts;
  const narrow = width < NARROW;
  const left = narrow ? 0 : LABEL;
  const header = narrow ? 26 : 0;
  const usable = Math.max(SLOT, width - left - 8);
  const perRow = Math.max(1, Math.floor(usable / SLOT));

  const rank = (n: TopologyNode) => (keep?.has(n.id) ? Infinity : (impact.get(n.id) ?? 0));
  const groups = LAYERS.map((layer) => {
    const all = nodes.filter((n) => layerOf(n) === layer);
    const limit = perRow * COLLAPSED_ROWS;
    const kept = all.filter((n) => keep?.has(n.id)).length;
    const shown =
      opened.has(layer) || all.length <= limit
        ? all
        : [...all]
            .sort((a, b) => (rank(b) > rank(a) ? 1 : rank(b) < rank(a) ? -1 : 0))
            .slice(0, Math.max(limit, kept));
    return { layer, total: all.length, shown };
  }).filter((g) => g.total > 0);

  const ordered = untangle(
    groups.map((g) => g.shown),
    edges,
  );

  const bands: Band[] = [];
  const placed: PlacedNode[] = [];
  let top = 0;
  groups.forEach((g, gi) => {
    const list = ordered[gi];
    const rows = Math.ceil(list.length / perRow);
    // Even rows: six assets over two rows are 3 + 3, not 5 + 1.
    const inRow = Math.ceil(list.length / rows);
    const foldable = g.total > perRow * COLLAPSED_ROWS;
    const height = header + rows * ROW + BAND_PAD * 2 + (foldable ? MORE : 0);
    bands.push({
      layer: g.layer,
      top,
      height,
      total: g.total,
      hidden: g.total - list.length,
      foldable,
    });
    for (let r = 0; r < rows; r++) {
      const row = list.slice(r * inRow, (r + 1) * inRow);
      const step = Math.min(usable / row.length, MAX_STEP);
      const start = left + (usable - step * (row.length - 1)) / 2;
      row.forEach((node, i) =>
        placed.push({
          node,
          x: start + i * step,
          y: top + header + BAND_PAD + r * ROW + 28,
          size: NODE_SIZE[node.criticality] ?? NODE_SIZE.LOW,
          width: Math.floor(Math.min(step - 4, MAX_NAME)),
        }),
      );
    }
    top += height + BAND_GAP;
  });
  return { bands, placed, height: Math.max(0, top - BAND_GAP), narrow };
}

/** The control points of the line between two assets. In one row it arcs over the
 *  assets between. The lights of the traffic follow the same curve. */
export function linkCurve(a: PlacedNode, b: PlacedNode) {
  if (a.y === b.y) {
    const y = a.y - (4 / 3) * Math.min(44, Math.abs(a.x - b.x) / 6);
    const third = (b.x - a.x) / 3;
    return { c1: { x: a.x + third, y }, c2: { x: b.x - third, y } };
  }
  const my = (a.y + b.y) / 2;
  return { c1: { x: a.x, y: my }, c2: { x: b.x, y: my } };
}

export function linkPath(a: PlacedNode, b: PlacedNode): string {
  const { c1, c2 } = linkCurve(a, b);
  return `M${a.x} ${a.y}C${c1.x} ${c1.y} ${c2.x} ${c2.y} ${b.x} ${b.y}`;
}
