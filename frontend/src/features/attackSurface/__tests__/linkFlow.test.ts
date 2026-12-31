// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest';

import { curveAt, flowLink, flowQuad, lightsAt, pathDirections, rarity } from '../linkFlow';

const link = (id: string, length = 300) =>
  flowLink(
    id,
    'rest',
    { x: 0, y: 0 },
    { x: length / 3, y: 0 },
    { x: (2 * length) / 3, y: 0 },
    {
      x: length,
      y: 0,
    },
  );

describe('the lights on the links', () => {
  it('leave from the first asset and arrive at the second', () => {
    const l = link('a');
    expect(l.length).toBeCloseTo(300, 5);
    expect(curveAt(l, 0)).toEqual({ x: 0, y: 0 });
    expect(curveAt(l, 1).x).toBeCloseTo(300, 5);
    const [first] = lightsAt(l, 0);
    const later = lightsAt(l, 0.5);
    expect(later.some((d) => Math.abs(d - first - 23) < 1e-6)).toBe(true);
  });

  it('follow the same curve as a quadratic link', () => {
    const l = flowQuad('q', 'hit', { x: 0, y: 0 }, { x: 50, y: 80 }, { x: 100, y: 0 });
    expect(curveAt(l, 0.5)).toEqual({ x: 50, y: expect.closeTo(40, 6) });
  });

  it('do not all leave together, and get rarer when there are many links', () => {
    expect(lightsAt(link('a'), 0)[0]).not.toBe(lightsAt(link('b'), 0)[0]);
    expect(rarity([link('a')])).toBe(1);
    const many = Array.from({ length: 2000 }, (_, i) => link(`l${i}`));
    const rarer = rarity(many);
    const lights = many.reduce((n, l) => n + lightsAt(l, 3, rarer).length, 0);
    expect(lights).toBeLessThan(400);
    expect(lights).toBeGreaterThan(100);
  });
});

describe('the direction of an attack path', () => {
  const edges = [
    { id: 'e1', source: 'web', target: 'api' },
    { id: 'e2', source: 'db', target: 'api' },
  ];

  it('goes the way the path goes, whichever way the link was declared', () => {
    const paths = [{ asset_ids: ['web', 'api', 'db'], edge_ids: ['e1', 'e2'] }];
    expect([...pathDirections(edges, { chain: null, paths })]).toEqual(['e1']);
  });

  it('goes from a compromised asset to what it can reach', () => {
    const chain = { origin_id: 'web', reachable: [{ asset_id: 'api' }], edge_ids: ['e1', 'e2'] };
    expect([...pathDirections(edges, { chain, paths: null })]).toEqual(['e1']);
    expect(pathDirections(edges, { chain: null, paths: null }).size).toBe(0);
  });
});
