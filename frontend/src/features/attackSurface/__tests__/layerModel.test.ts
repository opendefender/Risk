// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest';

import { impactCounts, layerOf, layoutLayers, reach } from '../layerModel';
import type { TopologyEdge, TopologyNode } from '../topologyTypes';

const node = (id: string, type: string, category = ''): TopologyNode => ({
  id,
  name: id,
  type,
  category,
  criticality: 'HIGH',
  zone: 'z',
  internet_exposed: false,
  risk_count: 0,
  max_risk_score: 0,
  vuln_count: 0,
  degree: 0,
});
const edge = (source: string, target: string): TopologyEdge => ({
  id: `${source}>${target}`,
  source,
  target,
  type: 'depends_on',
});

describe('layerOf', () => {
  it.each([
    ['Laptop', '', 'user'],
    ['Network', '', 'network'],
    ['Infrastructure', '', 'platform'],
    ['SaaS', '', 'application'],
    ['Storage', 'cloud', 'data'],
    ['Serveur', 'server', 'platform'],
    ['', '', 'misc'],
    ['Coffre-fort', 'vendor', 'misc'],
  ])('puts %s (%s) in %s', (type, category, layer) => {
    expect(layerOf(node('a', type, category))).toBe(layer);
  });
});

describe('reach', () => {
  const edges = [edge('laptop', 'vpn'), edge('vpn', 'idp'), edge('portal', 'idp')];

  it('follows a chain both ways and leaves the asset itself out', () => {
    expect([...reach(edges, 'idp', 'dependents')].sort()).toEqual(['laptop', 'portal', 'vpn']);
    expect([...reach(edges, 'laptop', 'needs')].sort()).toEqual(['idp', 'vpn']);
    expect(reach(edges, 'idp', 'needs').size).toBe(0);
  });

  it('ends on a loop, counting each asset once', () => {
    const loop = [edge('a', 'b'), edge('b', 'c'), edge('c', 'a')];
    expect([...reach(loop, 'a', 'dependents')].sort()).toEqual(['b', 'c']);
    const counts = impactCounts([node('a', ''), node('b', ''), node('alone', '')], loop);
    expect(counts.get('a')).toBe(2);
    expect(counts.get('alone')).toBe(0);
  });
});

describe('layoutLayers', () => {
  const base = { edges: [], impact: new Map<string, number>(), opened: new Set<never>() };

  it('stacks people above data and draws no empty band', () => {
    const { bands } = layoutLayers({
      ...base,
      width: 900,
      nodes: [node('db', 'Database'), node('pc', 'Laptop'), node('box', '???')],
    });
    expect(bands.map((b) => b.layer)).toEqual(['user', 'data', 'misc']);
    expect(bands[1].top).toBeGreaterThanOrEqual(bands[0].top + bands[0].height);
  });

  it.each([1100, 900, 700, 330])('never overlaps two assets nor leaves the frame at %i px', (w) => {
    const nodes = Array.from({ length: 23 }, (_, i) => node(`s${i}`, 'Server'));
    const { placed, bands } = layoutLayers({
      ...base,
      width: w,
      nodes,
      opened: new Set(['platform' as const]),
    });
    expect(placed).toHaveLength(23);
    for (const [i, a] of placed.entries()) {
      expect(a.x - a.width / 2).toBeGreaterThanOrEqual(0);
      expect(a.x + a.width / 2).toBeLessThanOrEqual(w);
      expect(a.y + 40).toBeLessThanOrEqual(bands[0].height);
      for (const b of placed.slice(i + 1)) {
        expect(Math.abs(a.x - b.x) >= (a.width + b.width) / 2 || Math.abs(a.y - b.y) >= 66).toBe(
          true,
        );
      }
    }
  });

  it('shares a wrapped band evenly between its rows', () => {
    const nodes = Array.from({ length: 6 }, (_, i) => node(`s${i}`, 'Server'));
    const { placed } = layoutLayers({ ...base, width: 730, nodes });
    const rows = new Map<number, number>();
    for (const p of placed) rows.set(p.y, (rows.get(p.y) ?? 0) + 1);
    expect([...rows.values()]).toEqual([3, 3]);
  });

  it('folds the assets that touch the fewest others', () => {
    const nodes = Array.from({ length: 60 }, (_, i) => node(`s${i}`, 'Server'));
    const impact = new Map(nodes.map((n, i) => [n.id, i]));
    const { placed, bands } = layoutLayers({ ...base, width: 900, nodes, impact });
    const ids = placed.map((p) => p.node.id);
    expect(ids).toContain('s59');
    expect(ids).not.toContain('s0');
    expect(bands[0]).toMatchObject({ foldable: true, hidden: 60 - ids.length });
  });

  it('never folds an asset it was told to keep, however many there are', () => {
    const nodes = Array.from({ length: 60 }, (_, i) => node(`s${i}`, 'Server'));
    const impact = new Map(nodes.map((n, i) => [n.id, i]));
    const keep = new Set(nodes.slice(0, 40).map((n) => n.id));
    const { placed, bands } = layoutLayers({ ...base, width: 900, nodes, impact, keep });
    expect(new Set(placed.map((p) => p.node.id))).toEqual(keep);
    expect(bands[0].hidden).toBe(20);
  });
});
