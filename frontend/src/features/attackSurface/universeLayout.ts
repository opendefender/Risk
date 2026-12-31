// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The universe view: the same layers as Couches, as orbits around the data.
// Positions are computed once, not simulated, so the same estate always gives
// the same sky.

import { LAYERS, layerOf, type Layer } from './layerModel';
import type { TopologyEdge, TopologyNode } from './topologyTypes';

export interface Orbit {
  layer: Layer;
  rx: number;
  ry: number;
}

export interface Planet {
  id: string;
  node: TopologyNode;
  x: number;
  y: number;
  r: number;
  /** One of the many in its layer's belt: a dot until it is lit or pointed at. */
  minor: boolean;
}

export interface UniverseLayout {
  orbits: Orbit[];
  planets: Planet[];
}

/** The whole galaxy leans, as if seen from the side. */
export const TILT = (-9 * Math.PI) / 180;

export const PLANET_R: Record<TopologyNode['criticality'], number> = {
  CRITICAL: 25,
  HIGH: 21,
  MEDIUM: 17,
  LOW: 14,
};

/** Least room between two orbits, sideways and up. Names need more sideways. */
const GAP_X = 84;
const GAP_Y = 64;
/** Room along an orbit for one asset and its name. */
const SLOT = 108;
const TURNS = 72;
/** Orbits start this many gaps from the centre: the sun needs room for its name. */
const START = 1.35;
/** The belt runs between its layer's orbit and the next, in gaps from the orbit. */
const BELT = { from: 0.36, to: 0.64 };
const STEPS = 360;
const GOLDEN = Math.PI * (3 - Math.sqrt(5));

export const tilt = (u: number, v: number) => ({
  x: u * Math.cos(TILT) - v * Math.sin(TILT),
  y: u * Math.sin(TILT) + v * Math.cos(TILT),
});

/** Points of an ellipse at even distances along its outline. */
function walkEllipse(rx: number, ry: number) {
  const at = [0];
  for (let i = 1; i <= STEPS; i++) {
    const a = ((i - 1) / STEPS) * 2 * Math.PI;
    const b = (i / STEPS) * 2 * Math.PI;
    at.push(
      at[i - 1] + Math.hypot(rx * (Math.cos(b) - Math.cos(a)), ry * (Math.sin(b) - Math.sin(a))),
    );
  }
  const length = at[STEPS];
  return {
    length,
    point(fraction: number) {
      const target = (((fraction % 1) + 1) % 1) * length;
      let lo = 0;
      let hi = STEPS;
      while (lo < hi) {
        const mid = (lo + hi) >> 1;
        if (at[mid] < target) lo = mid + 1;
        else hi = mid;
      }
      const angle = (lo / STEPS) * 2 * Math.PI;
      return tilt(rx * Math.cos(angle), ry * Math.sin(angle));
    },
  };
}

export function layoutUniverse(
  nodes: readonly TopologyNode[],
  edges: readonly TopologyEdge[],
  impact: ReadonlyMap<string, number>,
  /** The box to fill, in pixels: the galaxy takes its shape. */
  box = { w: 960, h: 640 },
  /** Where the user dragged an asset to. */
  moved?: ReadonlyMap<string, { x: number; y: number }>,
): UniverseLayout {
  const shape = Math.min(1.7, Math.max(0.6, box.w / box.h));
  const gapX = Math.max(GAP_X, GAP_Y * shape);
  const gapY = gapX / shape;
  const layers = new Set(nodes.map(layerOf)).size;
  // Names keep their size on screen, so a small box needs more room around them.
  const zoom = Math.min(1, box.w / (2 * gapX * (layers + START)));
  const clearX = Math.max(88, 58 / zoom);
  const clearY = Math.max(66, 32 / zoom);
  const orbits: Orbit[] = [];
  const planets: Planet[] = [];
  const at = new Map<string, Planet>();
  const near = new Map<string, string[]>();
  const link = (a: string, b: string) => {
    const list = near.get(a);
    if (list) list.push(b);
    else near.set(a, [b]);
  };
  for (const e of edges) {
    link(e.source, e.target);
    link(e.target, e.source);
  }
  const land = (node: TopologyNode, p: { x: number; y: number }, minor = false) => {
    const full = PLANET_R[node.criticality] ?? PLANET_R.LOW;
    const planet = { id: node.id, node, ...p, r: minor ? full / 5 : full, minor };
    planets.push(planet);
    at.set(node.id, planet);
  };

  // From the data outwards; what no layer fits circles last.
  const outwards = [...LAYERS.filter((l) => l !== 'misc')].reverse();
  for (const layer of [...outwards, 'misc' as const]) {
    let rest = nodes
      .filter((n) => layerOf(n) === layer)
      .sort(
        (a, b) => (impact.get(b.id) ?? 0) - (impact.get(a.id) ?? 0) || a.name.localeCompare(b.name),
      );
    if (rest.length === 0) continue;
    // The data asset the most others rely on is the sun.
    if (layer === 'data') land(rest[0], { x: 0, y: 0 });
    if (layer === 'data') rest = rest.slice(1);

    const turnsOut = orbits.length + START;
    const rx = gapX * turnsOut;
    const ry = gapY * turnsOut;
    const path = walkEllipse(rx, ry);
    orbits.push({ layer, rx, ry });
    const crew = rest.slice(0, Math.max(1, Math.floor(path.length / SLOT)));
    if (crew.length > 0) {
      // Each asset wants to sit on the side its neighbours are on.
      const side = new Map<string, number>();
      for (const n of crew) {
        const friends = (near.get(n.id) ?? []).flatMap((id) => at.get(id) ?? []);
        const x = friends.reduce((sum, f) => sum + f.x, 0);
        const y = friends.reduce((sum, f) => sum + f.y, 0);
        side.set(n.id, friends.length > 0 ? Math.atan2(y, x) : Math.PI);
      }
      crew.sort((a, b) => (side.get(a.id) ?? 0) - (side.get(b.id) ?? 0));

      const inner = [...planets].filter((q) => !q.minor);
      let best = { cost: Infinity, spots: [] as { x: number; y: number }[] };
      for (let turn = 0; turn < TURNS; turn++) {
        const spots = crew.map((_, i) => path.point(turn / TURNS + i / crew.length));
        let cost = 0;
        spots.forEach((p, i) => {
          for (const id of near.get(crew[i].id) ?? []) {
            const f = at.get(id);
            if (f) cost += Math.hypot(f.x - p.x, f.y - p.y);
          }
          for (const q of inner) {
            if (Math.abs(q.x - p.x) < clearX && Math.abs(q.y - p.y) < clearY) cost += 600;
          }
          // The top of an orbit is where its name goes.
          if (Math.abs(p.x) < clearX && Math.abs(p.y + ry) < clearY / 2) cost += 400;
        });
        if (cost < best.cost) best = { cost, spots };
      }
      crew.forEach((n, i) => land(n, best.spots[i]));
    }

    // The rest of the layer, spread evenly over the belt just outside the orbit.
    const belt = rest.slice(crew.length);
    belt.forEach((n, i) => {
      const angle = i * GOLDEN;
      const depth = BELT.from + (BELT.to - BELT.from) * (((i * 7) % 11) / 10);
      land(
        n,
        tilt((rx + gapX * depth) * Math.cos(angle), (ry + gapY * depth) * Math.sin(angle)),
        true,
      );
    });
  }
  for (const planet of planets) Object.assign(planet, moved?.get(planet.id));
  return { orbits, planets };
}

/** Half the width and height the galaxy takes, names and moved assets included. */
export function universeExtent({ orbits, planets }: UniverseLayout): { w: number; h: number } {
  const last = orbits[orbits.length - 1] ?? { rx: 100, ry: 60 };
  let w = Math.hypot(last.rx * Math.cos(TILT), last.ry * Math.sin(TILT));
  let h = Math.hypot(last.rx * Math.sin(TILT), last.ry * Math.cos(TILT));
  for (const p of planets) {
    w = Math.max(w, Math.abs(p.x));
    h = Math.max(h, Math.abs(p.y));
  }
  return { w: w + 40, h: h + 46 };
}

/** The line between two planets bends a little, so parallel links stay apart. */
export function bend(a: Planet, b: Planet): { x: number; y: number } {
  return {
    x: (a.x + b.x) / 2 - (b.y - a.y) * 0.14,
    y: (a.y + b.y) / 2 + (b.x - a.x) * 0.14,
  };
}

/** A point of an orbit, `turn` going clockwise from its top. */
export function onOrbit(o: Orbit, turn: number, reach = 1): { x: number; y: number } {
  const angle = turn * 2 * Math.PI - Math.PI / 2;
  return tilt(o.rx * reach * Math.cos(angle), o.ry * reach * Math.sin(angle));
}
