// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The estate in layers (#1946): people at the top, data at the bottom. Selecting
// an asset lights what stops with it and, apart, what it relies on.
//
// Assets are buttons over an SVG of links, not a canvas: this view is also how a
// keyboard or a screen reader goes through the topology.

import { useEffect, useId, useLayoutEffect, useMemo, useRef, useState } from 'react';
import {
  Archive,
  AppWindow,
  Boxes,
  CircleHelp,
  Cloud,
  Database,
  Fingerprint,
  Laptop,
  Network,
  Server,
  type LucideIcon,
} from 'lucide-react';

import { useI18n } from '../../hooks/useI18n';
import {
  kindOf,
  layerOf,
  layoutLayers,
  linkCurve,
  linkPath,
  type Layer,
  type Light,
  type PlacedNode,
} from './layerModel';
import { FlowCanvas, type FlowHandle, type FlowScene } from './FlowCanvas';
import { flowLink } from './linkFlow';
import type { TopologyEdge, TopologyNode } from './topologyTypes';

const ICONS: Record<string, LucideIcon> = {
  workstation: Laptop,
  laptop: Laptop,
  network: Network,
  server: Server,
  vm: Server,
  container: Boxes,
  infrastructure: Boxes,
  function: Boxes,
  cloud: Cloud,
  saas: Cloud,
  application: AppWindow,
  repository: AppWindow,
  identity: Fingerprint,
  database: Database,
  data_processing: Database,
  storage: Archive,
};

const DEFAULT_WIDTH = 900;

interface LayersViewProps {
  nodes: readonly TopologyNode[];
  edges: readonly TopologyEdge[];
  impact: ReadonlyMap<string, number>;
  selectedId: string | null;
  light: Light;
  colorOf: (n: TopologyNode) => string;
  exposedMark: string;
  /** The lights on the links move. */
  playing: boolean;
  /** Links whose light goes from source to target, along an attack path. */
  forward: ReadonlySet<string>;
  onSelect: (id: string | null) => void;
}

export function LayersView({
  nodes,
  edges,
  impact,
  selectedId,
  light,
  colorOf,
  exposedMark,
  playing,
  forward,
  onSelect,
}: LayersViewProps) {
  const { t } = useI18n();
  const uid = useId();
  const [box, setBox] = useState<HTMLDivElement | null>(null);
  const [width, setWidth] = useState(DEFAULT_WIDTH);
  const [opened, setOpened] = useState<ReadonlySet<Layer>>(new Set());

  useLayoutEffect(() => {
    if (!box || typeof ResizeObserver === 'undefined') return;
    const observer = new ResizeObserver(([entry]) => {
      if (entry.contentRect.width > 0) setWidth(Math.round(entry.contentRect.width));
    });
    observer.observe(box);
    return () => observer.disconnect();
  }, [box]);

  // A closed band never hides an asset that is lit.
  const layout = useMemo(
    () => layoutLayers({ nodes, edges, width, impact, opened, keep: light.ids }),
    [nodes, edges, width, impact, opened, light],
  );

  // An asset picked in the search or the panel can be off screen.
  useEffect(() => {
    if (!selectedId || !box) return;
    const target = [...box.querySelectorAll<HTMLElement>('[data-asset]')].find(
      (el) => el.dataset.asset === selectedId,
    );
    target?.scrollIntoView?.({ block: 'nearest' });
  }, [selectedId, box]);

  const links = useMemo(() => {
    const at = new Map(layout.placed.map((p) => [p.node.id, p]));
    const out = { rest: '', needs: '', hit: '' };
    for (const e of edges) {
      const a = at.get(e.source);
      const b = at.get(e.target);
      if (!a || !b) continue;
      const tone = light.edge(e);
      out[tone === 'dim' ? 'rest' : tone] += linkPath(a, b);
    }
    return out;
  }, [layout, edges, light]);

  const flowRef = useRef<FlowHandle | null>(null);
  const scene = useRef<FlowScene>({ links: [], x: 0, y: 0, k: 1 });
  useLayoutEffect(() => {
    const at = new Map(layout.placed.map((p) => [p.node.id, p]));
    scene.current.links = edges.flatMap((e) => {
      const tone = light.edge(e);
      const source = at.get(e.source);
      const target = at.get(e.target);
      if (!source || !target || tone === 'dim') return [];
      const [a, b] = forward.has(e.id) ? [source, target] : [target, source];
      const { c1, c2 } = linkCurve(a, b);
      return [flowLink(e.id, tone, a, c1, c2, b)];
    });
    flowRef.current?.redraw();
  }, [layout, edges, light, forward]);

  const toggle = (layer: Layer) =>
    setOpened((prev) => {
      const next = new Set(prev);
      if (!next.delete(layer)) next.add(layer);
      return next;
    });

  const asset = ({ node, x, y, size, width: room }: PlacedNode) => {
    const Icon = ICONS[kindOf(node)] ?? CircleHelp;
    const on = node.id === selectedId;
    const tone = light.node(node.id);
    const lit = tone !== 'dim';
    // Only the ring and the icon fade: the name stays readable, and the filled
    // circle keeps links from showing through.
    const ring = (color: string) =>
      lit ? color : `color-mix(in srgb, ${color} 30%, var(--surface-2))`;
    const label = [
      t('topology.assetLabel', {
        name: node.name,
        type: node.type || t('topology.layer.misc'),
        crit: t(`topology.crit.${node.criticality}`),
        count: node.degree,
      }),
      node.internet_exposed && t('topology.exposed'),
      !on && tone === 'hit' && t(light.following ? 'topology.legendRoute' : 'topology.legendHit'),
      !on && tone === 'needs' && t('topology.legendNeeds'),
    ].filter(Boolean);
    return (
      <button
        key={node.id}
        type="button"
        data-asset={node.id}
        data-testid="topo-asset"
        data-lit={lit}
        aria-pressed={on}
        aria-label={label.join(', ')}
        title={node.name}
        onClick={() => onSelect(on ? null : node.id)}
        className="group absolute flex flex-col items-center gap-1 bg-transparent p-0 outline-none"
        style={{ left: x - room / 2, top: y - 23, width: room }}
      >
        <span className="flex h-[46px] items-center">
          <span
            className={`flex items-center justify-center rounded-full border-[2.5px] ring-4 ring-surface-1 group-focus-visible:ring-accent ${
              on ? 'bg-ink text-surface-1' : 'bg-surface-2 text-ink group-hover:bg-surface-3'
            }`}
            style={{
              width: size,
              height: size,
              borderColor: ring(colorOf(node)),
              outline: node.internet_exposed ? `1.5px dashed ${ring(exposedMark)}` : undefined,
              outlineOffset: 3,
            }}
          >
            <Icon
              size={size > 34 ? 18 : 15}
              strokeWidth={1.8}
              aria-hidden="true"
              className={lit ? undefined : 'opacity-40'}
            />
          </span>
        </span>
        <span
          className={`max-w-full truncate rounded bg-surface-1 px-1 text-[12px] leading-4 ${
            lit ? 'text-ink' : 'text-ink-muted group-hover:text-ink'
          } ${on ? 'font-medium' : ''}`}
        >
          {node.name}
        </span>
      </button>
    );
  };

  return (
    <div className="p-3" data-testid="topo-layers">
      <div ref={setBox} className="relative" style={{ height: layout.height }}>
        {layout.bands.map((b) => (
          <div
            key={b.layer}
            className="absolute inset-x-0 rounded-[12px] border border-border-subtle bg-surface-1/70"
            style={{ top: b.top, height: b.height }}
          />
        ))}

        <svg
          aria-hidden="true"
          className="absolute inset-0 h-full w-full pointer-events-none"
          fill="none"
          strokeLinecap="round"
        >
          <path
            d={links.rest}
            stroke="var(--graph-edge)"
            strokeWidth={1}
            opacity={light.on ? 0.25 : 1}
          />
          <path
            d={links.needs}
            stroke="var(--graph-edge-needs)"
            strokeWidth={2}
            strokeDasharray="2 5"
          />
          <path d={links.hit} stroke="var(--graph-edge-active)" strokeWidth={2} />
        </svg>
        <FlowCanvas
          ref={flowRef}
          scene={scene}
          width={width}
          height={layout.height}
          playing={playing}
        />

        {layout.bands.map((b) => (
          <div key={b.layer} role="group" aria-labelledby={`${uid}-${b.layer}`}>
            <h3
              id={`${uid}-${b.layer}`}
              className={`absolute m-0 rounded text-[13px] leading-[18px] font-normal text-ink-soft ${
                layout.narrow ? 'left-3 bg-surface-1 px-1' : 'left-4 w-[100px] -translate-y-1/2'
              }`}
              style={{ top: layout.narrow ? b.top + 8 : b.top + b.height / 2 }}
            >
              {t(`topology.layer.${b.layer}`)}
            </h3>
            {layout.placed.filter((p) => layerOf(p.node) === b.layer).map(asset)}
            {b.foldable && (
              <button
                type="button"
                onClick={() => toggle(b.layer)}
                aria-expanded={opened.has(b.layer)}
                className="absolute right-3 h-7 rounded-full border border-border-default bg-surface-2 px-3 text-[12px] font-medium text-ink-soft hover:border-border-strong hover:text-ink"
                style={{ top: b.top + b.height - 38 }}
              >
                {b.hidden > 0
                  ? t('topology.showMore', { count: b.hidden })
                  : t('topology.showLess')}
              </button>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}
