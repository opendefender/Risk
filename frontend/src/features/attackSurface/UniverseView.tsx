// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The estate as a galaxy (#1946): data at the centre, people on the last orbit.
// A planet's size and colour say how critical it is, a critical one has a ring,
// and its moons are its linked risks. Drawn on a canvas so an estate of
// 2,000 assets still pans and zooms; the Layers view is the keyboard way in.
// A layer with more assets than its orbit holds turns the rest into a belt of dots,
// so the galaxy keeps its size however large the estate is.

import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { Maximize2, Minus, Plus } from 'lucide-react';

import { useI18n } from '../../hooks/useI18n';
import { kindOf, type Light } from './layerModel';
import { FlowCanvas, type FlowHandle, type FlowScene } from './FlowCanvas';
import { flowQuad } from './linkFlow';
import { placeLabels, type LabelCandidate } from './topologyModel';
import { EDGE_DASH, type TopologyEdge, type TopologyNode } from './topologyTypes';
import { bend, layoutUniverse, onOrbit, TILT, universeExtent, type Planet } from './universeLayout';

const DISK =
  'M4 6c0-1.7 3.6-3 8-3s8 1.3 8 3-3.6 3-8 3-8-1.3-8-3zM4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3';
const BOX = 'M3 5h18v5H3zM5 10v9h14v-9M10 14h4';
const WINDOW = 'M3 4h18v16H3zM3 9h18M6.5 6.5h.01M9.5 6.5h.01';
const RACK = 'M3 4h18v7H3zM3 13h18v7H3zM7 7.5h.01M7 16.5h.01';
const CUBE = 'M12 3l8 4.5v9L12 21l-8-4.5v-9zM4 7.5l8 4.5 8-4.5M12 12v9';
const TREE = 'M9 3h6v5H9zM3 16h6v5H3zM15 16h6v5h-6zM12 8v4M6 16v-4h12v4';
const LAPTOP = 'M5 5h14v10H5zM2 19h20';
const CLOUD = 'M7 18a4 4 0 0 1-.6-7.95A6 6 0 0 1 18 9.5a4.3 4.3 0 0 1-.5 8.5z';
const PERSON = 'M12 4a4 4 0 1 1 0 8a4 4 0 0 1 0-8M5 20c.6-4 3.4-5.5 7-5.5s6.4 1.5 7 5.5';
const DOT = 'M12 7v6M12 17h.01';

const ICONS: Record<string, string> = {
  workstation: LAPTOP,
  laptop: LAPTOP,
  network: TREE,
  server: RACK,
  vm: RACK,
  container: CUBE,
  infrastructure: CUBE,
  function: CUBE,
  cloud: CLOUD,
  saas: CLOUD,
  application: WINDOW,
  repository: WINDOW,
  identity: PERSON,
  database: DISK,
  data_processing: DISK,
  storage: BOX,
};

const MAX_ZOOM = 5;
const MAX_MOONS = 2;
/** Zoom from which the belt's assets show their names. */
const DOT_NAMES = 1.5;

/** Dust of a two-armed spiral, in units of the outer orbit. Same every time. */
function spiral(): { u: number; v: number; size: number; alpha: number }[] {
  let state = 7;
  const random = () => {
    state = (state * 16807) % 2147483647;
    return state / 2147483647;
  };
  return Array.from({ length: 1300 }, (_, i) => {
    const d = Math.pow(random(), 0.75);
    const angle = (i % 2) * Math.PI + d * 5.2 + (random() + random() - 1) * (0.35 + d * 0.5);
    return {
      u: d * Math.cos(angle),
      v: d * Math.sin(angle),
      size: 0.6 + random() * 1.1,
      alpha: (0.15 + random() * 0.55) * (1.1 - d * 0.7),
    };
  });
}

/** Resolves the scheme's variables where the sky redefines them. */
function resolver(el: HTMLElement) {
  const styles = getComputedStyle(el);
  const seen = new Map<string, string>();
  return (value: string): string => {
    const known = seen.get(value);
    if (known !== undefined) return known;
    const name = value.match(/var\((--[^)]+)\)/)?.[1];
    const out = name ? styles.getPropertyValue(name).trim() || 'currentColor' : value;
    seen.set(value, out);
    return out;
  };
}

interface UniverseViewProps {
  nodes: readonly TopologyNode[];
  edges: readonly TopologyEdge[];
  impact: ReadonlyMap<string, number>;
  selectedId: string | null;
  light: Light;
  colorOf: (n: TopologyNode) => string;
  exposedMark: string;
  /** Where the user dragged assets. Kept by the page, so views and export agree. */
  moved: Map<string, { x: number; y: number }>;
  /** The lights on the links move. */
  playing: boolean;
  /** Links whose light goes from source to target, along an attack path. */
  forward: ReadonlySet<string>;
  onSelect: (id: string | null) => void;
}

export function UniverseView({
  nodes,
  edges,
  impact,
  selectedId,
  light,
  colorOf,
  exposedMark,
  moved,
  playing,
  forward,
  onSelect,
}: UniverseViewProps) {
  const { t } = useI18n();
  const wrapRef = useRef<HTMLDivElement | null>(null);
  // Three sheets: sky and links, the lights on them, then planets and names. Only
  // the lights are drawn again on every frame, so a large estate stays smooth.
  const skyRef = useRef<HTMLCanvasElement | null>(null);
  const flowRef = useRef<FlowHandle | null>(null);
  const sceneRef = useRef<FlowScene>({ links: [], x: 0, y: 0, k: 1 });
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  // The camera and the hover live in refs: they change on every pointer event,
  // and a render per event would be the whole frame budget.
  const camRef = useRef({ x: 0, y: 0, k: 1 });
  const hoverRef = useRef<string | null>(null);
  const movedRef = useRef(false);
  const [size, setSize] = useState({ w: 0, h: 0 });

  const layout = useMemo(() => {
    const { orbits, planets } = layoutUniverse(
      nodes,
      edges,
      impact,
      size.w > 0 && size.h > 0 ? size : undefined,
      moved,
    );
    const byId = new Map(planets.map((p) => [p.id, p]));
    const links = edges.flatMap((edge) => {
      const a = byId.get(edge.source);
      const b = byId.get(edge.target);
      return a && b ? [{ edge, a, b }] : [];
    });
    return { orbits, planets, byId, links };
  }, [nodes, edges, impact, size, moved]);
  const dust = useMemo(() => spiral(), []);

  const paint = () => {
    const canvas = canvasRef.current;
    const wrap = wrapRef.current;
    const ctx = skyRef.current?.getContext('2d');
    const top = canvas?.getContext('2d');
    if (!canvas || !wrap || !ctx || !top || size.w === 0) return;
    const color = resolver(wrap);
    const dpr = window.devicePixelRatio || 1;
    const cam = camRef.current;
    const px = 1 / cam.k;
    const { orbits, planets, byId, links } = layout;
    const outer = orbits[orbits.length - 1];
    const isDot = (p: Planet) =>
      p.minor &&
      p.id !== selectedId &&
      p.id !== hoverRef.current &&
      !(light.on && light.node(p.id) !== 'dim');
    /** A dot that is lit or pointed at shows as a small planet. */
    const radius = (p: Planet) => (p.minor && !isDot(p) ? Math.max(p.r * 2.2, 7 * px) : p.r);
    const at = (x: number, y: number) => ({ x: x * cam.k + cam.x, y: y * cam.k + cam.y });

    for (const c of [ctx, top]) {
      c.setTransform(dpr, 0, 0, dpr, 0, 0);
      c.clearRect(0, 0, size.w, size.h);
      c.save();
      c.translate(cam.x, cam.y);
      c.scale(cam.k, cam.k);
      c.lineCap = 'round';
      c.lineJoin = 'round';
    }

    // The sun, dust, then orbits.
    if (outer) {
      const reach = outer.rx * 0.62;
      const glow = ctx.createRadialGradient(0, 0, 0, 0, 0, reach);
      glow.addColorStop(0, color('var(--sun)'));
      glow.addColorStop(0.18, color('var(--sun-halo)'));
      glow.addColorStop(1, color('var(--sun-clear)'));
      ctx.save();
      ctx.scale(1, outer.ry / outer.rx);
      ctx.fillStyle = glow;
      ctx.fillRect(-reach, -reach, reach * 2, reach * 2);
      ctx.restore();
      ctx.save();
      ctx.rotate(TILT);
      ctx.fillStyle = color('var(--dust)');
      for (const d of dust) {
        ctx.globalAlpha = d.alpha;
        ctx.fillRect(d.u * outer.rx, d.v * outer.ry, d.size * px, d.size * px);
      }
      ctx.strokeStyle = color('var(--graph-edge)');
      ctx.lineWidth = px;
      // Seen from the side: the near half of an orbit is stronger than the far one.
      for (const o of orbits) {
        for (const [alpha, from] of [
          [0.28, Math.PI],
          [0.7, 0],
        ]) {
          ctx.globalAlpha = alpha;
          ctx.beginPath();
          ctx.ellipse(0, 0, o.rx, o.ry, 0, from, from + Math.PI);
          ctx.stroke();
        }
      }
      ctx.restore();
    }

    // Links, the lit ones last.
    const trace = (l: (typeof links)[number]) => {
      ctx.beginPath();
      ctx.moveTo(l.a.x, l.a.y);
      const c = bend(l.a, l.b);
      ctx.quadraticCurveTo(c.x, c.y, l.b.x, l.b.y);
      ctx.stroke();
    };
    // The dash says what kind of link it is, the colour which way it acts.
    const dash = (l: (typeof links)[number]) =>
      ctx.setLineDash((EDGE_DASH[l.edge.type] ?? []).map((d) => d * px));
    // Hundreds of links at full strength would hide the assets.
    const rest = Math.max(0.16, Math.min(0.6, 60 / links.length));
    const lit = [];
    for (const l of links) {
      const tone = light.edge(l.edge);
      if (tone === 'hit' || tone === 'needs') {
        lit.push({ ...l, tone });
        continue;
      }
      // Pointing at an asset brings its own links forward.
      const near = l.a.id === hoverRef.current || l.b.id === hoverRef.current;
      ctx.globalAlpha = near ? 1 : tone === 'dim' ? Math.min(0.18, rest) : rest;
      ctx.strokeStyle = color(near ? 'var(--fg-secondary)' : 'var(--graph-edge)');
      ctx.lineWidth = near ? 1.6 * px : px;
      dash(l);
      trace(l);
    }
    ctx.setLineDash([]);
    ctx.globalAlpha = 1;
    for (const l of lit) {
      ctx.strokeStyle = color(
        l.tone === 'hit' ? 'var(--graph-edge-active)' : 'var(--graph-edge-needs)',
      );
      ctx.lineWidth = 2 * px;
      dash(l);
      trace(l);
      ctx.setLineDash([]);
    }
    ctx.restore();
    Object.assign(sceneRef.current, {
      ...cam,
      links: links.flatMap(({ edge, a, b }) => {
        const tone = light.edge(edge);
        if (tone === 'dim') return [];
        const [from, to] = forward.has(edge.id) ? [a, b] : [b, a];
        return [flowQuad(edge.id, tone, from, bend(a, b), to)];
      }),
    });
    flowRef.current?.redraw();

    for (const p of planets) if (isDot(p)) drawDot(top, p, px);
    for (const p of planets) if (!isDot(p)) drawPlanet(top, p, px);
    top.restore();

    top.font = `${size.w < 500 ? 11 : 12}px 'Red Hat Text', ui-sans-serif, system-ui, sans-serif`;
    top.textAlign = 'left';
    top.lineJoin = 'round';
    for (const n of placeNames(top, at)) {
      if (n.pill > 0) {
        top.fillStyle = color('var(--surface-1)');
        top.beginPath();
        top.roundRect(n.x - 7, n.y - 13, n.pill, 18, 9);
        top.fill();
      } else {
        // A halo in the colour of the sky keeps a name readable over a link.
        top.lineWidth = 4;
        top.strokeStyle = color('var(--surface-1)');
        top.strokeText(n.text, n.x, n.y);
      }
      top.fillStyle = color(n.tone);
      top.fillText(n.text, n.x, n.y);
    }

    /** Every name at screen size, whatever the zoom, none over another. */
    function placeNames(
      c: CanvasRenderingContext2D,
      toScreen: (x: number, y: number) => { x: number; y: number },
    ) {
      const out: { text: string; x: number; y: number; pill: number; tone: string }[] = [];
      const discs = planets.map((p) => ({ ...toScreen(p.x, p.y), r: radius(p) * cam.k + 3 }));
      // Names may cross the belt: its dots are many, and small.
      const blocked = discs.filter((_, i) => !isDot(planets[i]));

      // A layer's name goes on the free stretch of its orbit nearest to the top.
      for (const o of orbits) {
        const text = t(`topology.layer.${o.layer}`);
        const w = c.measureText(text).width + 14;
        // On the line first, then just inside or outside it.
        for (let step = 0; step < 48 * 3; step++) {
          const at48 = step % 48;
          const turn = ((at48 % 2 ? 1 : -1) * Math.ceil(at48 / 2)) / 48;
          const world = onOrbit(o, turn, [1, 0.84, 1.16][Math.floor(step / 48)]);
          const s = toScreen(world.x, world.y);
          const x0 = s.x - w / 2;
          if (x0 < 48 || x0 + w > size.w - 4 || s.y < 14 || s.y > size.h - 14) continue;
          const free = blocked.every(
            (b) => b.x + b.r < x0 || b.x - b.r > x0 + w || Math.abs(b.y - s.y) > b.r + 11,
          );
          if (!free) continue;
          for (let x = x0 + 8; x < x0 + w; x += 12) blocked.push({ x, y: s.y, r: 9 });
          out.push({ text, x: x0 + 7, y: s.y + 4, pill: w, tone: 'var(--fg-secondary)' });
          break;
        }
      }

      const names: LabelCandidate[] = [];
      planets.forEach((p, i) => {
        const s = discs[i];
        // A dot has a name once there is room to read it.
        if (isDot(p) && cam.k < DOT_NAMES) return;
        if (s.x < 0 || s.y < 0 || s.x > size.w || s.y > size.h) return;
        const must = p.id === selectedId || p.id === hoverRef.current;
        names.push({
          id: p.id,
          ...s,
          width: c.measureText(p.node.name).width,
          height: 15,
          priority:
            (must ? 1e6 : 0) +
            (light.node(p.id) === 'dim' ? 0 : 1e5) +
            (p.minor ? 0 : 1e4) +
            p.r * 100 +
            (impact.get(p.id) ?? 0),
          mustShow: must,
        });
      });
      for (const l of placeLabels(names, blocked, 3, 'below', size)) {
        const p = byId.get(l.id);
        if (!p) continue;
        const tone = light.node(p.id) === 'dim' ? 'var(--fg-muted)' : 'var(--fg-primary)';
        out.push({ text: p.node.name, x: l.x, y: l.y, pill: 0, tone });
      }
      return out;
    }

    function drawDot(c: CanvasRenderingContext2D, p: Planet, unit: number) {
      c.globalAlpha = light.on ? 0.3 : 1;
      c.fillStyle = color(colorOf(p.node).replace('var(--', 'var(--planet-'));
      c.strokeStyle = color(p.node.internet_exposed ? exposedMark : colorOf(p.node));
      c.lineWidth = unit;
      c.beginPath();
      c.arc(p.x, p.y, Math.max(p.r, 2 * unit), 0, Math.PI * 2);
      c.fill();
      c.stroke();
      c.globalAlpha = 1;
    }

    function drawPlanet(c: CanvasRenderingContext2D, p: Planet, unit: number) {
      const dim = light.node(p.id) === 'dim';
      const { x, y } = p;
      const r = radius(p);
      const disc = () => {
        c.beginPath();
        c.arc(x, y, r, 0, Math.PI * 2);
      };
      // Opaque first, so a dimmed planet does not show the links behind it.
      c.globalAlpha = 1;
      c.fillStyle = color('var(--surface-1)');
      disc();
      c.fill();
      c.globalAlpha = dim ? 0.35 : 1;

      const critical = p.node.criticality === 'CRITICAL';
      const ring = (from: number, to: number) => {
        c.strokeStyle = color(colorOf(p.node));
        c.lineWidth = Math.max(2, 1.4 * unit);
        c.beginPath();
        c.ellipse(x, y, r * 1.55, r * 0.36, (-18 * Math.PI) / 180, from, to);
        c.stroke();
      };
      if (critical) ring(Math.PI, Math.PI * 2);
      c.fillStyle = color(colorOf(p.node).replace('var(--', 'var(--planet-'));
      disc();
      c.fill();
      // Lit by the sun: the bright side faces the centre.
      const far = Math.hypot(x, y) || 1;
      const sx = x - (x / far) * r * 0.5;
      const sy = y - (y / far) * r * 0.5;
      const shade = c.createRadialGradient(sx, sy, 0, sx, sy, r * 1.55);
      shade.addColorStop(0, color('var(--planet-shine)'));
      shade.addColorStop(0.45, color('var(--planet-clear)'));
      shade.addColorStop(1, color('var(--planet-shade)'));
      c.fillStyle = shade;
      disc();
      c.fill();

      c.strokeStyle = color(colorOf(p.node));
      c.lineWidth = 1.5;
      disc();
      c.stroke();

      const scale = (r * 0.8) / 24;
      c.save();
      c.translate(x - 12 * scale, y - 12 * scale);
      c.scale(scale, scale);
      c.strokeStyle = color('var(--planet-icon)');
      c.lineWidth = 2.2;
      c.stroke(new Path2D(ICONS[kindOf(p.node)] ?? DOT));
      c.restore();
      if (critical) ring(0.12, Math.PI - 0.12);

      const moons = p.minor ? 0 : Math.min(p.node.risk_count, MAX_MOONS);
      if (moons > 0) {
        // Their path, so they read as moons and not as stray dots.
        c.globalAlpha = dim ? 0.15 : 0.45;
        c.strokeStyle = color('var(--fg-muted)');
        c.lineWidth = unit;
        c.beginPath();
        c.arc(x, y, r + 9, -1.75, 0.05);
        c.stroke();
        c.globalAlpha = dim ? 0.35 : 1;
      }
      c.fillStyle = color('var(--fg-secondary)');
      for (let i = 0; i < moons; i++) {
        const angle = -1.05 + i * 0.42;
        c.beginPath();
        c.arc(x + (r + 9) * Math.cos(angle), y + (r + 9) * Math.sin(angle), 3, 0, Math.PI * 2);
        c.fill();
      }
      if (p.node.internet_exposed) {
        c.strokeStyle = color(exposedMark);
        c.lineWidth = 1.5 * unit;
        c.setLineDash([3 * unit, 3 * unit]);
        c.beginPath();
        c.arc(x, y, r + 5, 0, Math.PI * 2);
        c.stroke();
        c.setLineDash([]);
      }
      if (p.id === selectedId) {
        c.strokeStyle = color('var(--fg-primary)');
        c.lineWidth = 2 * unit;
        c.beginPath();
        c.arc(x, y, r + 14, 0, Math.PI * 2);
        c.stroke();
      }
      c.globalAlpha = 1;
    }
  };
  // Event handlers always paint with the latest props.
  const paintRef = useRef(paint);
  useEffect(() => {
    paintRef.current = paint;
    paint();
  });

  const fit = useCallback(() => {
    const { w, h } = universeExtent(layout);
    const k = Math.min(size.w / (w * 2), size.h / (h * 2), 1.6);
    camRef.current = { k, x: size.w / 2, y: size.h / 2 };
    movedRef.current = false;
    paintRef.current();
  }, [layout, size]);

  // Follow the size of the box, and frame the galaxy until the user moves it.
  useEffect(() => {
    const wrap = wrapRef.current;
    if (!wrap || typeof ResizeObserver === 'undefined') return;
    const observer = new ResizeObserver(() =>
      setSize({ w: wrap.clientWidth, h: wrap.clientHeight }),
    );
    observer.observe(wrap);
    return () => observer.disconnect();
  }, []);
  useEffect(() => {
    if (size.w > 0 && !movedRef.current) fit();
  }, [size, fit]);

  // The canvas holds resolved colours and glyphs: draw again when the theme
  // changes and once the typeface has arrived.
  useEffect(() => {
    const again = () => paintRef.current();
    const observer = new MutationObserver(again);
    observer.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['data-theme', 'data-variant'],
    });
    void document.fonts?.ready.then(again);
    return () => observer.disconnect();
  }, []);

  // An asset picked in the search or the panel can be off screen.
  useEffect(() => {
    const p = selectedId ? layout.byId.get(selectedId) : undefined;
    if (!p || size.w === 0) return;
    const cam = camRef.current;
    const x = p.x * cam.k + cam.x;
    const y = p.y * cam.k + cam.y;
    if (x > 30 && y > 30 && x < size.w - 30 && y < size.h - 30) return;
    cam.x = size.w / 2 - p.x * cam.k;
    cam.y = size.h / 2 - p.y * cam.k;
    movedRef.current = true;
    paintRef.current();
  }, [selectedId, layout, size]);

  const zoomBy = useCallback((factor: number, cx?: number, cy?: number) => {
    const wrap = wrapRef.current;
    const cam = camRef.current;
    const x = cx ?? (wrap?.clientWidth ?? 0) / 2;
    const y = cy ?? (wrap?.clientHeight ?? 0) / 2;
    const k = Math.min(MAX_ZOOM, Math.max(0.05, cam.k * factor));
    camRef.current = {
      k,
      x: x - ((x - cam.x) / cam.k) * k,
      y: y - ((y - cam.y) / cam.k) * k,
    };
    movedRef.current = true;
    paintRef.current();
  }, []);
  // React's wheel listener is passive, so it cannot keep the page still.
  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const onWheel = (e: WheelEvent) => {
      e.preventDefault();
      const rect = canvas.getBoundingClientRect();
      zoomBy(e.deltaY < 0 ? 1.12 : 1 / 1.12, e.clientX - rect.left, e.clientY - rect.top);
    };
    canvas.addEventListener('wheel', onWheel, { passive: false });
    return () => canvas.removeEventListener('wheel', onWheel);
  }, [zoomBy]);

  const dragRef = useRef<{ x: number; y: number; far: boolean; planet: Planet | null } | null>(
    null,
  );
  const planetAt = (e: React.PointerEvent): Planet | null => {
    const rect = e.currentTarget.getBoundingClientRect();
    const cam = camRef.current;
    const x = (e.clientX - rect.left - cam.x) / cam.k;
    const y = (e.clientY - rect.top - cam.y) / cam.k;
    let best: Planet | null = null;
    let nearest = Infinity;
    for (const p of layout.planets) {
      const d = Math.hypot(p.x - x, p.y - y);
      // At least a 24 px target, however far out the camera is.
      if (d <= Math.max(p.r + 4, 12 / cam.k) && d < nearest) {
        best = p;
        nearest = d;
      }
    }
    return best;
  };

  return (
    <div className="relative">
      <div ref={wrapRef} className="h-[min(72vh,640px)] min-h-[380px] w-full overflow-hidden">
        <div className="relative motion-safe:animate-[or-universe-in_1100ms_var(--ease-glide)_backwards]">
          <canvas
            ref={skyRef}
            aria-hidden="true"
            width={Math.round(size.w * (window.devicePixelRatio || 1))}
            height={Math.round(size.h * (window.devicePixelRatio || 1))}
            className="absolute inset-0 pointer-events-none"
            style={{ width: size.w, height: size.h }}
          />
          <FlowCanvas
            ref={flowRef}
            scene={sceneRef}
            width={size.w}
            height={size.h}
            playing={playing}
          />
          <canvas
            ref={canvasRef}
            role="img"
            aria-label={t('topology.canvasLabel')}
            width={Math.round(size.w * (window.devicePixelRatio || 1))}
            height={Math.round(size.h * (window.devicePixelRatio || 1))}
            className="relative block touch-none"
            style={{ width: size.w, height: size.h, cursor: 'grab' }}
            data-testid="topo-canvas"
            onPointerDown={(e) => {
              e.currentTarget.setPointerCapture?.(e.pointerId);
              dragRef.current = { x: e.clientX, y: e.clientY, far: false, planet: planetAt(e) };
            }}
            onPointerMove={(e) => {
              const drag = dragRef.current;
              if (!drag) {
                const id = planetAt(e)?.id ?? null;
                e.currentTarget.style.cursor = id ? 'pointer' : 'grab';
                if (id !== hoverRef.current) {
                  hoverRef.current = id;
                  paintRef.current();
                }
                return;
              }
              const dx = e.clientX - drag.x;
              const dy = e.clientY - drag.y;
              if (!drag.far && Math.hypot(dx, dy) < 4) return;
              if (drag.planet) {
                // Its links follow it, and it stays where it is dropped.
                drag.planet.x += dx / camRef.current.k;
                drag.planet.y += dy / camRef.current.k;
                moved.set(drag.planet.id, { x: drag.planet.x, y: drag.planet.y });
              } else {
                camRef.current.x += dx;
                camRef.current.y += dy;
              }
              movedRef.current = true;
              dragRef.current = { ...drag, x: e.clientX, y: e.clientY, far: true };
              paintRef.current();
            }}
            onPointerUp={(e) => {
              // A click on the empty sky lets go of the selection.
              if (dragRef.current && !dragRef.current.far) onSelect(planetAt(e)?.id ?? null);
              dragRef.current = null;
            }}
            onPointerCancel={() => {
              dragRef.current = null;
            }}
            onPointerLeave={() => {
              hoverRef.current = null;
              paintRef.current();
            }}
          />
        </div>
      </div>
      <div className="absolute top-3 left-3 flex flex-col gap-1">
        <MapBtn title={t('topology.zoomIn')} onClick={() => zoomBy(1.25)}>
          <Plus size={15} />
        </MapBtn>
        <MapBtn title={t('topology.zoomOut')} onClick={() => zoomBy(1 / 1.25)}>
          <Minus size={15} />
        </MapBtn>
        <MapBtn title={t('topology.fit')} onClick={fit}>
          <Maximize2 size={15} />
        </MapBtn>
      </div>
    </div>
  );
}

function MapBtn({
  title,
  onClick,
  children,
}: {
  title: string;
  onClick: () => void;
  children: ReactNode;
}) {
  return (
    <button
      type="button"
      title={title}
      aria-label={title}
      onClick={onClick}
      className="flex h-8 w-8 items-center justify-center rounded-full border border-border-default bg-surface-1 text-ink hover:border-border-strong"
    >
      {children}
    </button>
  );
}
