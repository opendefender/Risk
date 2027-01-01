// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).
//
// Topology on the October 2026 redesign (#907): how assets depend on each
// other and which routes lead from the internet to a critical asset.
//
// Two views of the same graph (#1946). Layers sorts assets from the people to the
// data and shows what stops with a selected one; it is made of buttons, so it is
// also the keyboard and screen-reader way through the topology. Universe draws the
// same layers as orbits around the data, with zoom and pan. Search, filters, colour
// by criticality or exposure, exposure paths, the compromise chain, dependency
// editing and SVG / PNG export work in both.

import { useCallback, useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import {
  AlertTriangle,
  Download,
  Network,
  Pause,
  Play,
  Route,
  Search,
  SlidersHorizontal,
} from 'lucide-react';

import { useI18n } from '../../hooks/useI18n';
import { useAuthStore } from '../../hooks/useAuthStore';
import { useToast } from '../../hooks/useToast';
import { apiErrorMessage } from '../../lib/apiError';
import { Button, Menu, Popover, TabPanel, Tabs } from '../../shared/ds';
import { PageFrame, PageHeader } from '../../shared/ui';
import { critColor, type Criticality } from '../../shared/riskColors';
import { BlockError, BlockSkeleton } from '../dashboard/console/Panel';
import { useDrawerController } from '../entity-drawer/drawerState';
import { useAssetDependencies } from '../assets/useAssetDependencies';
import { zoneText } from './zoneText';
import { topologyService } from './topologyService';
import { mayExport } from '../../lib/exportGate';
import { downloadPng, downloadSvg, exportGraph } from './topologyExport';
import {
  EDGE_DASH,
  TOPOLOGY_EDGE_TYPES,
  type ColorMode,
  type CompromiseChain,
  type TopologyNode,
} from './topologyTypes';
import { highlightFor, neighbourhood, searchNodes, type Highlight } from './topologyModel';
import { DependencyEditor, FirstPanel, NodePanel, PathsPanel } from './TopologyPanel';
import { LayersView } from './LayersView';
import { UniverseView } from './UniverseView';
import { pathDirections, useReducedMotion } from './linkFlow';
import { layoutUniverse } from './universeLayout';
import './space.css';
import { impactCounts, LAYERS, layoutLayers, NODE_SIZE, lightOf, reach } from './layerModel';
import { ExposureDeclareDialog } from './ExposureDeclareDialog';
import { AssetViews } from '../../shared/pageViews';

const EXPOSED_COLOR = 'var(--risk-critical)';
const INTERNAL_COLOR = 'var(--risk-low)';
const CRITS = ['CRITICAL', 'HIGH', 'MEDIUM', 'LOW'] as const;
const CRIT_WEIGHT: Record<string, number> = { CRITICAL: 30, HIGH: 20, MEDIUM: 10, LOW: 0 };
/** The internet-exposure marker, drawn in every colour mode. */
const EXPOSED_MARK = 'var(--warning-text)';

/** Resolves a CSS variable to a concrete colour — canvas and the export cannot
 *  carry `var(--x)`. */
function resolveColor(cssVar: string, root: HTMLElement): string {
  const name = cssVar.match(/var\((--[^)]+)\)/)?.[1];
  if (!name) return cssVar;
  const resolved = getComputedStyle(root).getPropertyValue(name).trim();
  // An unresolvable token falls back to another TOKEN, never a literal: the
  // fallback has to follow the theme too.
  return resolved || getComputedStyle(root).getPropertyValue('--fg-muted').trim();
}

type View = 'layers' | 'universe';

const NONE: ReadonlySet<string> = new Set();
const STARS =
  'M22 31h0M97 12h0M151 78h0M214 40h0M283 19h0M345 66h0M402 28h0M58 119h0M126 163h0M197 128h0' +
  'M262 104h0M331 147h0M389 122h0M14 201h0M83 236h0M168 214h0M236 251h0M305 206h0M372 240h0' +
  'M41 301h0M119 322h0M203 295h0M277 327h0M348 303h0M409 318h0';
/** Width the layers are laid out at for an export, whatever the screen. */
const EXPORT_WIDTH = 1100;

export default function TopologyView() {
  const { t } = useI18n();
  const toast = useToast();
  const { open: openDrawer } = useDrawerController();
  const [view, setView] = useState<View>('layers');
  // Assets the user dragged in the universe. The map is written by the canvas.
  const [moved] = useState(() => new Map<string, { x: number; y: number }>());
  const [colorMode, setColorMode] = useState<ColorMode>('criticality');
  const [zoneFilter, setZoneFilter] = useState('');
  // Unticking a level drops those assets and every edge ending on one.
  const [critFilter, setCritFilter] = useState<Set<string>>(new Set(CRITS));
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [chainOrigin, setChainOrigin] = useState<string | null>(null);
  const [pathsOn, setPathsOn] = useState(false);
  const [activePath, setActivePath] = useState<number | null>(null);
  // Hovering or focusing a path card previews it; a click pins it.
  const [previewPath, setPreviewPath] = useState<number | null>(null);
  // Moving unless the reader stops it, or asked the system for less motion.
  const [flow, setFlow] = useState<boolean | null>(null);
  const reducedMotion = useReducedMotion();
  const playing = flow ?? !reducedMotion;
  const [declaring, setDeclaring] = useState(false);
  const [editOnOpen, setEditOnOpen] = useState(false);
  const [query, setQuery] = useState('');
  const [exporting, setExporting] = useState(false);

  const canEdit = useAuthStore((st) => st.hasPermission('assets:update'));
  const { dependencies, createDependency, deleteDependency } = useAssetDependencies();

  const { data, isLoading, isError, refetch } = useQuery({
    queryKey: ['attack-surface', 'topology'],
    queryFn: () => topologyService.get(),
  });
  const { data: chain } = useQuery<CompromiseChain>({
    queryKey: ['attack-surface', 'chain', chainOrigin],
    queryFn: () => topologyService.compromiseChain(chainOrigin as string),
    enabled: !!chainOrigin,
  });

  const nodes = useMemo(() => data?.nodes ?? [], [data]);
  const edges = useMemo(() => data?.edges ?? [], [data]);
  const paths = useMemo(
    () =>
      (data?.exposure_paths ?? []).map((p) => ({
        asset_ids: p.asset_ids as string[],
        edge_ids: p.edge_ids as string[],
        hops: p.hops,
      })),
    [data],
  );
  const byId = useMemo(() => new Map(nodes.map((n) => [n.id as string, n])), [nodes]);
  const nameOf = useCallback((id: string) => byId.get(id)?.name ?? id.slice(0, 8), [byId]);
  const selected = selectedId ? byId.get(selectedId) : undefined;

  const visible = useCallback(
    (n: TopologyNode) =>
      (!zoneFilter || n.zone === zoneFilter) && critFilter.has((n.criticality ?? 'LOW') as string),
    [zoneFilter, critFilter],
  );
  const visibleCount = useMemo(() => nodes.filter(visible).length, [nodes, visible]);

  const shownNodes = useMemo(() => nodes.filter(visible), [nodes, visible]);
  const impact = useMemo(() => impactCounts(nodes, edges), [nodes, edges]);
  const hit = useMemo(
    () => (selectedId ? reach(edges, selectedId, 'dependents') : NONE),
    [edges, selectedId],
  );
  const needs = useMemo(
    () => (selectedId ? reach(edges, selectedId, 'needs') : NONE),
    [edges, selectedId],
  );
  const first = useMemo(
    () =>
      nodes
        .map((n) => ({ id: n.id, name: n.name, count: impact.get(n.id) ?? 0 }))
        .filter((n) => n.count > 0)
        .sort((a, b) => b.count - a.count || a.name.localeCompare(b.name))
        .slice(0, 5),
    [nodes, impact],
  );

  // What the user asked to follow: a compromise chain or exposure paths.
  const shownPaths = useMemo(
    () =>
      activePath !== null
        ? [paths[activePath]]
        : previewPath !== null && paths[previewPath]
          ? [paths[previewPath]]
          : pathsOn
            ? paths
            : null,
    [paths, activePath, previewPath, pathsOn],
  );
  const route: Highlight | null = useMemo(() => {
    const chainSet = chain
      ? {
          nodes: new Set<string>([
            chain.origin_id as string,
            ...(chain.impacted ?? []).map((h) => h.asset_id as string),
            ...(chain.reachable ?? []).map((h) => h.asset_id as string),
          ]),
          edges: new Set((chain.edge_ids ?? []) as string[]),
        }
      : null;
    return highlightFor({
      chain: chainSet,
      paths: shownPaths,
      edges,
    });
  }, [chain, shownPaths, edges]);
  const forward = useMemo(
    () => pathDirections(edges, { chain: chain ?? null, paths: shownPaths }),
    [edges, chain, shownPaths],
  );
  const light = useMemo(
    () => lightOf({ selectedId, hit, needs, route }),
    [selectedId, hit, needs, route],
  );

  const colorOf = useCallback(
    (n: TopologyNode): string => {
      if (colorMode === 'exposure') return n.internet_exposed ? EXPOSED_COLOR : INTERNAL_COLOR;
      const crit = ((n.criticality ?? 'LOW') as string).toLowerCase() as Criticality;
      return critColor[crit] ?? critColor.low;
    },
    [colorMode],
  );

  /** A new selection takes over from the paths, and from another asset's chain. */
  const focusOn = (id: string | null, edit = false) => {
    setSelectedId(id);
    setActivePath(null);
    setPathsOn(false);
    setEditOnOpen(edit);
    setChainOrigin((origin) => (origin === id ? origin : null));
  };
  const showAsset = (id: string) => {
    const n = byId.get(id);
    if (n && !visible(n)) {
      setZoneFilter('');
      setCritFilter(new Set(CRITS));
    }
    focusOn(id);
  };

  // --- export ---------------------------------------------------------------
  const doExport = async (format: 'svg' | 'png') => {
    if (!mayExport()) return;
    // Every band opened: a file must not leave out what a closed band hides.
    const layers =
      view === 'layers'
        ? layoutLayers({
            nodes: shownNodes,
            edges,
            width: EXPORT_WIDTH,
            impact,
            opened: new Set(LAYERS),
          })
        : null;
    const st = exportGraph(
      layers
        ? layers.placed.map(({ node, x, y, size }) => ({ id: node.id, node, x, y, r: size / 2 }))
        : layoutUniverse(shownNodes, edges, impact, undefined, moved).planets,
      edges,
    );
    const root = document.documentElement;
    const colors = new Map<string, string>();
    for (const n of st.nodes) colors.set(n.id, resolveColor(colorOf(n.node), root));
    const opts = {
      colorOf: (id: string) => colors.get(id) ?? resolveColor('var(--fg-muted)', root),
      highlighted: light.ids,
      highlightedEdges: new Set(
        edges.filter((e) => ['hit', 'needs'].includes(light.edge(e))).map((e) => e.id),
      ),
      background: resolveColor('var(--surface-1)', root),
      ink: resolveColor('var(--fg-primary)', root),
      title: `${t('topology.title')} (${st.nodes.length})`,
      bands: layers?.bands.map((b) => ({ y: b.top, label: t(`topology.layer.${b.layer}`) })),
    };
    setExporting(true);
    try {
      if (format === 'svg') downloadSvg(st, opts);
      else await downloadPng(st, opts);
      toast.success(t('topology.exported', { format: format.toUpperCase() }));
    } catch {
      toast.error(t('topology.exportFailed'));
    } finally {
      setExporting(false);
    }
  };

  const zones = (data?.zones ?? []).map((z) => ({ ...z, label: zoneText(z, t) }));
  const zoneLabel = (key?: string) => zones.find((z) => z.key === key)?.label ?? key ?? '';
  const results = useMemo(() => searchNodes(nodes, query), [nodes, query]);
  const nb = selectedId ? neighbourhood(edges, selectedId) : null;
  const anyExposed = nodes.some((n) => n.internet_exposed);
  const legend =
    colorMode === 'exposure'
      ? [
          { c: EXPOSED_COLOR, size: 10, label: t('topology.legendExposure.exposed') },
          { c: INTERNAL_COLOR, size: 10, label: t('topology.legendExposure.internal') },
        ]
      : (['critical', 'high', 'medium', 'low'] as const).map((c) => ({
          c: critColor[c],
          // Size says criticality on the map, so it does here too.
          size: NODE_SIZE[c.toUpperCase() as keyof typeof NODE_SIZE] * 0.7 - 12,
          label: t(`topology.legendCrit.${c}`),
        }));

  return (
    <PageFrame>
      <PageHeader
        className="!mb-4"
        title={t('topology.title')}
        subtitle={t(view === 'layers' ? 'topology.subtitle' : 'topology.subtitleUniverse')}
        actions={
          <>
            <AssetViews active="topology" />
            <Menu
              label={t('topology.export')}
              trigger={
                <Button
                  variant="ghost"
                  icon={Download}
                  loading={exporting}
                  aria-label={t('topology.export')}
                />
              }
              items={[
                { label: t('topology.exportSvg'), onSelect: () => void doExport('svg') },
                { label: t('topology.exportPng'), onSelect: () => void doExport('png') },
              ]}
            />
            <Button
              variant={pathsOn ? 'primary' : 'secondary'}
              icon={Route}
              aria-pressed={pathsOn}
              onClick={() => {
                setPathsOn((v) => !v);
                setActivePath(null);
                setSelectedId(null);
                setChainOrigin(null);
              }}
              data-testid="topo-paths-toggle"
            >
              {t('topology.paths')}
            </Button>
          </>
        }
      />

      {data?.truncated && (
        <div className="mb-3 flex items-start gap-2 rounded-[12px] border border-border-subtle px-3 py-2 text-[13px] text-ink-soft bg-surface-2">
          <AlertTriangle
            size={16}
            className="mt-0.5 shrink-0 text-warning-text"
            aria-hidden="true"
          />
          <span>{t('topology.truncated', { limit: data.node_limit ?? 0 })}</span>
        </div>
      )}

      <div className="flex flex-wrap items-center gap-2 mb-3">
        <SearchBox
          query={query}
          onQuery={setQuery}
          results={results}
          onPick={(id) => {
            setQuery('');
            showAsset(id);
          }}
        />
        <Tabs
          id="topo-view"
          items={[
            { id: 'layers', label: t('topology.layers') },
            { id: 'universe', label: t('topology.universe') },
          ]}
          value={view}
          onChange={(v) => setView(v as View)}
          label={t('topology.viewLabel')}
        />
        <span className="flex-1" />
        <span className="text-[12px] text-ink-muted" data-testid="topo-count">
          {data
            ? visibleCount !== nodes.length
              ? t('topology.countFiltered', { shown: visibleCount, total: nodes.length })
              : t('topology.count', { count: nodes.length, links: edges.length })
            : null}
        </span>
        {edges.length > 0 && (
          <Button
            variant="secondary"
            size="sm"
            icon={playing ? Pause : Play}
            onClick={() => setFlow(!playing)}
            data-testid="topo-flow"
          >
            {t(playing ? 'topology.flowPause' : 'topology.flowPlay')}
          </Button>
        )}
        <Popover
          label={t('topology.display')}
          placement="bottom"
          trigger={
            <Button variant="secondary" size="sm" icon={SlidersHorizontal}>
              {t('topology.display')}
            </Button>
          }
        >
          <DisplaySettings
            colorMode={colorMode}
            setColorMode={setColorMode}
            zones={zones}
            zoneFilter={zoneFilter}
            setZoneFilter={setZoneFilter}
            critFilter={critFilter}
            setCritFilter={setCritFilter}
          />
        </Popover>
      </div>

      <div className="flex flex-wrap gap-4 items-stretch">
        <section className="flex-[2_1_600px] min-w-0 or-card overflow-hidden flex">
          <div className="space-sky relative flex min-w-0 flex-1 flex-col">
            <Stars />
            <TabPanel tabsId="topo-view" id={view} active>
              {isLoading ? (
                <div className="p-5">
                  <BlockSkeleton lines={8} height={36} />
                </div>
              ) : isError ? (
                <div className="p-5">
                  <BlockError onRetry={() => void refetch()} />
                </div>
              ) : nodes.length === 0 ? (
                <div className="flex h-[420px] flex-col items-center justify-center gap-2 text-center px-6">
                  <Network size={32} className="text-ink-muted" aria-hidden="true" />
                  <p className="m-0 text-sm text-ink-soft">{t('topology.empty')}</p>
                  <p className="m-0 text-[12px] text-ink-muted">{t('topology.emptyHint')}</p>
                </div>
              ) : view === 'layers' ? (
                <LayersView
                  nodes={shownNodes}
                  edges={edges}
                  impact={impact}
                  selectedId={selectedId}
                  light={light}
                  colorOf={colorOf}
                  exposedMark={EXPOSED_MARK}
                  playing={playing}
                  forward={forward}
                  onSelect={(id) => focusOn(id)}
                />
              ) : (
                <UniverseView
                  nodes={shownNodes}
                  edges={edges}
                  impact={impact}
                  selectedId={selectedId}
                  light={light}
                  colorOf={colorOf}
                  exposedMark={EXPOSED_MARK}
                  moved={moved}
                  playing={playing}
                  forward={forward}
                  onSelect={(id) => focusOn(id)}
                />
              )}
            </TabPanel>
            {nodes.length > 0 && (
              <div className="relative mt-auto flex flex-wrap items-center gap-x-4 gap-y-1.5 px-4 py-2.5 border-t border-border-subtle text-[12px] text-ink-soft bg-surface-1">
                {legend.map((l) => (
                  <span key={l.label} className="flex items-center gap-1.5">
                    <span
                      className="rounded-full border-2"
                      style={{
                        borderColor: l.c,
                        background:
                          view === 'universe' ? l.c.replace('var(--', 'var(--planet-') : undefined,
                        width: l.size,
                        height: l.size,
                      }}
                    />
                    {l.label}
                  </span>
                ))}
                {anyExposed && (
                  <span className="flex items-center gap-1.5">
                    <span
                      className="w-3 h-3 rounded-full border border-dashed"
                      style={{ borderColor: EXPOSED_MARK }}
                    />
                    {t('topology.legendEntry')}
                  </span>
                )}
                {view === 'universe' && (
                  <span className="flex items-center gap-1.5">
                    <span className="h-1.5 w-1.5 rounded-full bg-ink-soft" />
                    {t('topology.legendMoon')}
                  </span>
                )}
                {view === 'universe' && <span className="h-0 basis-full" />}
                {view === 'universe' &&
                  TOPOLOGY_EDGE_TYPES.map((ty) => (
                    <span key={ty} className="flex items-center gap-1.5">
                      <LineStroke dash={EDGE_DASH[ty].join(' ')} color="currentColor" />
                      {t(`topology.rel.${ty}`)}
                    </span>
                  ))}
                <span className="h-0 basis-full" />
                {edges.length > 0 && (
                  <span className="flex items-center gap-1.5">
                    <svg width="26" height="8" aria-hidden="true">
                      <path
                        d="M2 4h18"
                        stroke="var(--flow)"
                        strokeOpacity="0.45"
                        strokeWidth="2"
                        strokeLinecap="round"
                      />
                      <circle cx="21" cy="4" r="3" fill="var(--flow)" />
                    </svg>
                    {t(route ? 'topology.legendFlowRoute' : 'topology.legendFlow')}
                  </span>
                )}
                {route && <LineKey label={t('topology.legendRoute')} />}
                {!route && light.on && (
                  <>
                    <LineKey label={t('topology.legendHit')} />
                    <LineKey label={t('topology.legendNeeds')} needs dotted={view === 'layers'} />
                  </>
                )}
              </div>
            )}
          </div>
        </section>

        <div className="flex-[1_1_300px] min-w-[280px]">
          {selected && nb ? (
            <NodePanel
              key={selected.id as string}
              startEditing={editOnOpen}
              impact={{ count: hit.size, atLeast: !!data?.truncated }}
              node={selected}
              zoneLabel={zoneLabel(selected.zone as string)}
              slug={selected.slug ?? ''}
              up={nb.up}
              down={nb.down}
              nameOf={nameOf}
              onSelect={(id) => focusOn(id)}
              onClose={() => focusOn(null)}
              onOpenAsset={() => openDrawer('asset', selected.id as string)}
              chainOn={chainOrigin === selected.id}
              chainCounts={
                chain && chainOrigin === selected.id
                  ? {
                      impacted: chain.impacted?.length ?? 0,
                      reachable: chain.reachable?.length ?? 0,
                    }
                  : null
              }
              onChain={() =>
                setChainOrigin(chainOrigin === selected.id ? null : (selected.id as string))
              }
              editor={
                <DependencyEditor
                  assetId={selected.id as string}
                  nodes={nodes}
                  dependencies={dependencies}
                  canEdit={canEdit}
                  busy={createDependency.isPending || deleteDependency.isPending}
                  onCreate={async (targetId, type) => {
                    try {
                      await createDependency.mutateAsync({
                        source_asset_id: selected.id,
                        target_asset_id: targetId,
                        type,
                      });
                      await refetch();
                      toast.success(t('topology.depAdded'));
                    } catch (err) {
                      toast.error(apiErrorMessage(err) || t('topology.depAddFailed'));
                    }
                  }}
                  onDelete={async (id) => {
                    try {
                      await deleteDependency.mutateAsync(id);
                      await refetch();
                    } catch (err) {
                      toast.error(apiErrorMessage(err) || t('topology.depRemoveFailed'));
                    }
                  }}
                />
              }
            />
          ) : isLoading ? (
            <div className="or-card p-5">
              <BlockSkeleton lines={5} height={28} />
            </div>
          ) : data ? (
            <div className="grid gap-4">
              {first.length > 0 && (
                <FirstPanel items={first} atLeast={!!data?.truncated} onSelect={showAsset} />
              )}
              <PathsPanel
                paths={paths}
                infoOf={(id) => {
                  const n = byId.get(id);
                  return {
                    name: n?.name ?? id.slice(0, 8),
                    kev: n?.kev_count ?? 0,
                    vulns: n?.vuln_count ?? 0,
                  };
                }}
                anyExposed={anyExposed}
                anyEdges={edges.length > 0}
                canEdit={canEdit}
                activeIndex={activePath}
                onPick={(i) => {
                  setActivePath(i);
                  setChainOrigin(null);
                }}
                onPreview={setPreviewPath}
                onDeclare={() => setDeclaring(true)}
                onAddDependencies={() => {
                  // Start from the most critical asset: that is where a missing
                  // dependency hides the most.
                  const top = [...nodes].sort(
                    (a, b) =>
                      (CRIT_WEIGHT[(b.criticality ?? 'LOW') as string] ?? 0) -
                      (CRIT_WEIGHT[(a.criticality ?? 'LOW') as string] ?? 0),
                  )[0];
                  if (top) focusOn(top.id as string, true);
                }}
              />
            </div>
          ) : null}
        </div>
      </div>

      {declaring && (
        <ExposureDeclareDialog
          nodes={nodes}
          onClose={() => setDeclaring(false)}
          onSaved={(n) => {
            toast.success(t('topology.declare.done', { count: n }));
            void refetch();
          }}
        />
      )}
    </PageFrame>
  );
}

/* --------------------------------------------------------------- search */

function SearchBox({
  query,
  onQuery,
  results,
  onPick,
}: {
  query: string;
  onQuery: (q: string) => void;
  results: TopologyNode[];
  onPick: (id: string) => void;
}) {
  const { t } = useI18n();
  const [active, setActive] = useState(0);
  const open = query.trim().length > 0;
  return (
    <div className="relative flex-[0_1_280px] min-w-[200px]">
      <Search
        size={15}
        className="absolute left-2.5 top-1/2 -translate-y-1/2 text-ink-muted pointer-events-none"
        aria-hidden="true"
      />
      <input
        type="search"
        role="combobox"
        aria-expanded={open}
        aria-controls="topo-search-list"
        aria-activedescendant={
          open && results[active] ? `topo-opt-${results[active].id}` : undefined
        }
        aria-label={t('topology.searchLabel')}
        placeholder={t('topology.search')}
        value={query}
        onChange={(e) => {
          onQuery(e.target.value);
          setActive(0);
        }}
        onKeyDown={(e) => {
          if (e.key === 'ArrowDown') {
            e.preventDefault();
            setActive((a) => Math.min(a + 1, results.length - 1));
          } else if (e.key === 'ArrowUp') {
            e.preventDefault();
            setActive((a) => Math.max(a - 1, 0));
          } else if (e.key === 'Enter' && results[active]) {
            e.preventDefault();
            onPick(results[active].id as string);
          } else if (e.key === 'Escape') {
            onQuery('');
          }
        }}
        className="w-full h-9 pl-8 pr-2 rounded-[10px] text-[13px] text-ink bg-surface-1 border border-border-default"
        data-testid="topo-search"
      />
      {open && (
        <ul
          id="topo-search-list"
          role="listbox"
          className="absolute z-20 mt-1 w-full max-h-72 overflow-auto m-0 p-1 list-none rounded-[10px] border border-border-subtle bg-surface-2 shadow-lg"
        >
          {results.length === 0 ? (
            <li className="px-2.5 py-2 text-[12.5px] text-ink-muted">{t('topology.noMatch')}</li>
          ) : (
            results.map((n, i) => (
              <li
                key={n.id}
                id={`topo-opt-${n.id}`}
                role="option"
                aria-selected={i === active}
                onMouseDown={(e) => {
                  e.preventDefault();
                  onPick(n.id as string);
                }}
                onMouseEnter={() => setActive(i)}
                className={`flex items-center gap-2 px-2.5 py-1.5 rounded-[8px] text-[13px] cursor-pointer ${
                  i === active ? 'bg-surface-3 text-ink' : 'text-ink-soft'
                }`}
              >
                <span
                  className="w-2 h-2 rounded-full shrink-0"
                  style={{
                    background:
                      critColor[((n.criticality ?? 'LOW') as string).toLowerCase() as Criticality],
                  }}
                />
                <span className="truncate">{n.name}</span>
              </li>
            ))
          )}
        </ul>
      )}
    </div>
  );
}

/* ------------------------------------------------------- display popover */

function DisplaySettings({
  colorMode,
  setColorMode,
  zones,
  zoneFilter,
  setZoneFilter,
  critFilter,
  setCritFilter,
}: {
  colorMode: ColorMode;
  setColorMode: (m: ColorMode) => void;
  zones: { key?: string; label?: string; count?: number }[];
  zoneFilter: string;
  setZoneFilter: (z: string) => void;
  critFilter: Set<string>;
  setCritFilter: (f: Set<string>) => void;
}) {
  const { t } = useI18n();
  const group = 'text-[11px] font-medium text-ink-muted mb-1.5';
  return (
    <div className="grid gap-3 p-3 w-[300px]" data-testid="topo-display">
      <div>
        <div className={group}>{t('topology.color')}</div>
        <div className="flex gap-1.5">
          <Opt on={colorMode === 'criticality'} onClick={() => setColorMode('criticality')}>
            {t('topology.colorCrit')}
          </Opt>
          <Opt on={colorMode === 'exposure'} onClick={() => setColorMode('exposure')}>
            {t('topology.colorExposure')}
          </Opt>
        </div>
      </div>
      <div>
        <div className={group}>{t('topology.criticality')}</div>
        <div className="flex flex-wrap gap-1.5">
          {CRITS.map((c) => (
            <Opt
              key={c}
              testId={`topo-crit-${c.toLowerCase()}`}
              on={critFilter.has(c)}
              onClick={() => {
                const next = new Set(critFilter);
                if (next.has(c)) next.delete(c);
                else next.add(c);
                setCritFilter(next);
              }}
            >
              {t(`topology.crit.${c}`)}
            </Opt>
          ))}
        </div>
      </div>
      {zones.length > 0 && (
        <div>
          <div className={group}>{t('topology.zone')}</div>
          <div className="flex flex-wrap gap-1.5 max-h-32 overflow-auto">
            <Opt on={!zoneFilter} onClick={() => setZoneFilter('')}>
              {t('topology.allZones')}
            </Opt>
            {zones.map((z) => (
              <Opt
                key={z.key}
                on={zoneFilter === z.key}
                onClick={() => setZoneFilter(zoneFilter === z.key ? '' : (z.key as string))}
              >
                {z.label} {z.count}
              </Opt>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

function LineStroke({ dash, color, width = 1.5 }: { dash: string; color: string; width?: number }) {
  return (
    <svg width="26" height="6" aria-hidden="true">
      <line
        x1="1"
        y1="3"
        x2="25"
        y2="3"
        stroke={color}
        strokeWidth={width}
        strokeDasharray={dash || undefined}
        strokeLinecap="round"
      />
    </svg>
  );
}

function LineKey({ label, needs, dotted }: { label: string; needs?: boolean; dotted?: boolean }) {
  return (
    <span className="flex items-center gap-1.5">
      <LineStroke
        dash={dotted ? '2 5' : ''}
        color={needs ? 'var(--graph-edge-needs)' : 'var(--graph-edge-active)'}
        width={2}
      />
      {label}
    </span>
  );
}

function Opt({
  on,
  onClick,
  children,
  testId,
}: {
  on: boolean;
  onClick: () => void;
  children: React.ReactNode;
  testId?: string;
}) {
  return (
    <button
      type="button"
      aria-pressed={on}
      onClick={onClick}
      data-testid={testId}
      className={`h-7 px-2.5 rounded-full border text-[12px] font-medium ${
        on
          ? 'bg-surface-3 border-border-strong text-ink'
          : 'border-border-default text-ink-soft hover:border-border-strong'
      }`}
    >
      {children}
    </button>
  );
}

/** A tile of still stars, repeated behind both views. */
function Stars() {
  return (
    <svg aria-hidden="true" className="pointer-events-none absolute inset-0 h-full w-full">
      <defs>
        <pattern id="topo-stars" width="420" height="340" patternUnits="userSpaceOnUse">
          <path
            d={STARS}
            stroke="var(--fg-primary)"
            strokeWidth="1.5"
            strokeLinecap="round"
            opacity="0.55"
          />
        </pattern>
      </defs>
      <rect width="100%" height="100%" fill="url(#topo-stars)" />
    </svg>
  );
}
