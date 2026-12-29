// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest';

import { impactCounts, lightOf } from '../layerModel';
import type { TopologyEdge, TopologyNode } from '../topologyTypes';
import { layoutUniverse, universeExtent } from '../universeLayout';

const node = (id: string, type: string): TopologyNode => ({
  id,
  name: id,
  type,
  category: '',
  criticality: 'CRITICAL',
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
const TYPES = ['Laptop', 'Network', 'Server', 'Application', 'Database', '???'];
const estate = (n: number) => {
  const nodes = Array.from({ length: n }, (_, i) => node(`n${i}`, TYPES[i % TYPES.length]));
  const edges = nodes.slice(6).map((x, i) => edge(x.id, nodes[(i * 7) % 6].id));
  return { nodes, edges, impact: impactCounts(nodes, edges) };
};

describe('layoutUniverse', () => {
  it('puts the data asset the most others rely on at the centre, people outside data', () => {
    const nodes = [node('small', 'Database'), node('core', 'Database'), node('pc', 'Laptop')];
    const edges = [edge('pc', 'core')];
    const { planets, orbits } = layoutUniverse(nodes, edges, impactCounts(nodes, edges));
    const far = (id: string) => {
      const p = planets.find((x) => x.id === id);
      return p ? Math.hypot(p.x, p.y) : NaN;
    };
    expect(far('core')).toBe(0);
    expect(far('pc')).toBeGreaterThan(far('small'));
    expect(orbits.map((o) => o.layer)).toEqual(['data', 'user']);
  });

  it.each([1, 7, 20, 120, 2000])('draws all of %i assets, and no two planets touch', (n) => {
    const { nodes, edges, impact } = estate(n);
    const { planets } = layoutUniverse(nodes, edges, impact);
    expect(new Set(planets.map((p) => p.id)).size).toBe(n);
    const full = planets.filter((p) => !p.minor);
    for (const [i, a] of full.entries()) {
      for (const b of full.slice(i + 1)) {
        if (Math.hypot(a.x - b.x, a.y - b.y) <= a.r + b.r) throw new Error(`${a.id} on ${b.id}`);
      }
    }
  });

  it('keeps its size when the estate grows, and the assets that matter as planets', () => {
    const small = estate(60);
    const large = estate(2000);
    const at = (e: typeof small) => layoutUniverse(e.nodes, e.edges, e.impact);
    // The last belt adds a little; thirty times the assets adds no orbit.
    expect(at(large).orbits).toHaveLength(at(small).orbits.length);
    expect(universeExtent(at(large)).w).toBeLessThan(universeExtent(at(small)).w * 1.15);
    // The six assets everything relies on are never reduced to a dot.
    const { planets } = at(large);
    for (const n of large.nodes.slice(0, 6)) {
      expect(planets.find((p) => p.id === n.id)?.minor).toBe(false);
    }
  });

  it('leaves a dragged asset where it was dropped', () => {
    const { nodes, edges, impact } = estate(20);
    const moved = new Map([['n3', { x: 900, y: -40 }]]);
    const layout = layoutUniverse(nodes, edges, impact, undefined, moved);
    expect(layout.planets.find((p) => p.id === 'n3')).toMatchObject({ x: 900, y: -40 });
    expect(universeExtent(layout).w).toBeGreaterThan(900);
  });

  it('gives the same sky for the same estate', () => {
    const { nodes, edges, impact } = estate(40);
    expect(layoutUniverse(nodes, edges, impact)).toEqual(layoutUniverse(nodes, edges, impact));
  });
});

describe('lightOf', () => {
  const none = new Set<string>();
  const db = { selectedId: 'db', hit: new Set(['api']), needs: new Set(['disk']) };

  it('tells what stops from what is needed, and dims the rest', () => {
    const light = lightOf({ ...db, route: null });
    expect(['db', 'api', 'disk', 'pc'].map(light.node)).toEqual(['hit', 'hit', 'needs', 'dim']);
    expect(light.edge(edge('api', 'db'))).toBe('hit');
    expect(light.edge(edge('db', 'disk'))).toBe('needs');
    expect(light.edge(edge('api', 'disk'))).toBe('dim');
  });

  it('lets a followed route win, and dims nothing when nothing is selected', () => {
    const route = { nodes: new Set(['pc']), edges: none };
    expect(lightOf({ ...db, route }).node('db')).toBe('dim');
    const rest = lightOf({ selectedId: null, hit: none, needs: none, route: null });
    expect(rest.on).toBe(false);
    expect(rest.node('db')).toBe('rest');
  });
});
