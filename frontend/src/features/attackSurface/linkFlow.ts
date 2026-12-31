// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Small lights travel along the links of both topology views (#1948), from the
// asset that is relied on to the one that relies on it. They show which way a link
// works. OpenRisk does not measure network traffic, so every light has the same
// speed and none is brighter because a link is "busy".

import { useEffect, useRef, useState } from 'react';

export type FlowTone = 'rest' | 'hit' | 'needs';

interface Point {
  x: number;
  y: number;
}

/** A link as a curve, already in the direction the lights travel. */
export interface FlowLink {
  id: string;
  tone: FlowTone;
  from: Point;
  c1: Point;
  c2: Point;
  to: Point;
  length: number;
}

/** Units per second. The same for every link. */
const SPEED = { rest: 46, hit: 96, needs: 96 };
/** Distance between two lights of one link. */
const SPACING = { rest: 130, hit: 84, needs: 84 };
/** Past this many lights at once, each link sends them less often. */
const MAX_LIGHTS = 240;
const TAIL = 9;
const TAIL_STEP = 3.6;

export function curveAt(l: FlowLink, t: number): Point {
  const u = 1 - t;
  const a = u * u * u;
  const b = 3 * u * u * t;
  const c = 3 * u * t * t;
  const d = t * t * t;
  return {
    x: a * l.from.x + b * l.c1.x + c * l.c2.x + d * l.to.x,
    y: a * l.from.y + b * l.c1.y + c * l.c2.y + d * l.to.y,
  };
}

export function flowLink(
  id: string,
  tone: FlowTone,
  from: Point,
  c1: Point,
  c2: Point,
  to: Point,
): FlowLink {
  const link = { id, tone, from, c1, c2, to, length: 0 };
  let last = from;
  for (let i = 1; i <= 12; i++) {
    const p = curveAt(link, i / 12);
    link.length += Math.hypot(p.x - last.x, p.y - last.y);
    last = p;
  }
  return link;
}

/** A quadratic curve written as a cubic one. */
export function flowQuad(id: string, tone: FlowTone, from: Point, c: Point, to: Point): FlowLink {
  const toward = (p: Point) => ({ x: p.x + (2 / 3) * (c.x - p.x), y: p.y + (2 / 3) * (c.y - p.y) });
  return flowLink(id, tone, from, toward(from), toward(to), to);
}

/** A start of its own for each link, so they do not all leave together. */
function phase(id: string): number {
  let h = 2166136261;
  for (let i = 0; i < id.length; i++) h = Math.imul(h ^ id.charCodeAt(i), 16777619);
  return ((h >>> 0) % 1000) / 1000;
}

/** How far along its link each light is, in units of length. */
export function lightsAt(l: FlowLink, seconds: number, rarer = 1): number[] {
  const gap = Math.max(SPACING[l.tone], l.length * 0.55) * rarer;
  const out = [];
  const reach = l.length + TAIL * TAIL_STEP;
  for (let d = (seconds * SPEED[l.tone] + phase(l.id) * gap) % gap; d < reach; d += gap) {
    out.push(d);
  }
  return out;
}

/** Above 1 when there are too many links for each to send lights at the usual pace. */
export function rarity(links: readonly FlowLink[]): number {
  let lights = 0;
  for (const l of links) lights += l.length / Math.max(SPACING[l.tone], l.length * 0.55);
  return Math.max(1, lights / MAX_LIGHTS);
}

/** Draws one frame. `unit` is one screen pixel in the units of the links. */
export function drawFlow(
  ctx: CanvasRenderingContext2D,
  links: readonly FlowLink[],
  seconds: number,
  colors: Record<FlowTone, string>,
  unit = 1,
): void {
  const rarer = rarity(links);
  ctx.lineCap = 'round';
  // One path per colour and tail step: the cost does not grow with the links.
  const paths = new Map<FlowTone, Path2D[]>();
  for (const l of links) {
    if (l.length === 0) continue;
    let steps = paths.get(l.tone);
    if (!steps) {
      steps = Array.from({ length: TAIL + 1 }, () => new Path2D());
      paths.set(l.tone, steps);
    }
    for (const d of lightsAt(l, seconds, rarer)) {
      for (let i = 1; i <= TAIL; i++) {
        const near = d - (i - 1) * TAIL_STEP;
        const far = near - TAIL_STEP;
        if (far < 0 || near > l.length) continue;
        const a = curveAt(l, near / l.length);
        const b = curveAt(l, far / l.length);
        steps[i].moveTo(a.x, a.y);
        steps[i].lineTo(b.x, b.y);
      }
      if (d <= l.length) {
        const p = curveAt(l, d / l.length);
        const r = (l.tone === 'rest' ? 2.3 : 2.8) * unit;
        steps[0].moveTo(p.x + r, p.y);
        steps[0].arc(p.x, p.y, r, 0, Math.PI * 2);
      }
    }
  }
  for (const [tone, steps] of paths) {
    ctx.strokeStyle = colors[tone];
    ctx.fillStyle = colors[tone];
    for (let i = TAIL; i > 0; i--) {
      const k = 1 - i / (TAIL + 1);
      ctx.globalAlpha = 0.75 * k;
      ctx.lineWidth = (1 + (tone === 'rest' ? 2.2 : 2.8) * k) * unit;
      ctx.stroke(steps[i]);
    }
    ctx.globalAlpha = 1;
    ctx.fill(steps[0]);
  }
}

export const FLOW_COLORS: Record<FlowTone, string> = {
  rest: '--flow',
  hit: '--flow-hit',
  needs: '--flow-needs',
};

/** True when the reader asked the system for less motion. Follows the setting. */
export function useReducedMotion(): boolean {
  const query = '(prefers-reduced-motion: reduce)';
  const [reduced, setReduced] = useState(() => !!window.matchMedia?.(query).matches);
  useEffect(() => {
    const media = window.matchMedia?.(query);
    if (!media) return;
    const follow = () => setReduced(media.matches);
    media.addEventListener?.('change', follow);
    return () => media.removeEventListener?.('change', follow);
  }, []);
  return reduced;
}

/** Calls `draw` with the seconds elapsed, on every frame while `playing`. Time stops
 *  with it, so the lights resume where they were. */
export function useFlowClock(playing: boolean, draw: (seconds: number) => void): () => void {
  const drawRef = useRef(draw);
  // The lights are already on their way in the first frame.
  const clock = useRef(20);
  useEffect(() => {
    drawRef.current = draw;
    if (!playing) draw(clock.current);
  });
  useEffect(() => {
    if (!playing) return;
    let last = 0;
    let frame = requestAnimationFrame(function step(now) {
      // A tab that was in the background does not jump ahead.
      if (last > 0) clock.current += Math.min(now - last, 64) / 1000;
      last = now;
      drawRef.current(clock.current);
      frame = requestAnimationFrame(step);
    });
    return () => cancelAnimationFrame(frame);
  }, [playing]);
  return useRef(() => drawRef.current(clock.current)).current;
}

/** Links to follow from source to target. An attack path goes from the exposed asset
 *  to what it relies on, against the way a service is delivered. */
export function pathDirections(
  edges: readonly { id: string; source: string; target: string }[],
  shown: {
    chain: {
      origin_id?: string;
      reachable?: { asset_id?: string }[] | null;
      edge_ids?: string[] | null;
    } | null;
    paths: readonly { asset_ids: string[]; edge_ids: string[] }[] | null;
  },
): ReadonlySet<string> {
  const out = new Set<string>();
  const byId = new Map(edges.map((e) => [e.id, e]));
  if (shown.chain) {
    const behind = new Set((shown.chain.reachable ?? []).map((h) => h.asset_id));
    for (const id of shown.chain.edge_ids ?? []) {
      const e = byId.get(id);
      const ahead = e && (e.source === shown.chain.origin_id || behind.has(e.source));
      if (e && ahead && behind.has(e.target)) out.add(id);
    }
    return out;
  }
  for (const p of shown.paths ?? []) {
    p.edge_ids.forEach((id, i) => {
      if (byId.get(id)?.source === p.asset_ids[i]) out.add(id);
    });
  }
  return out;
}
