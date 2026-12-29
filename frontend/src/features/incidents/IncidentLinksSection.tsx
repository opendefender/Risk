// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// "Liens" on the incident sheet (#1933).
//
// An incident declared without links used to stay that way: the sheet showed
// nothing about what it touched and offered no way to say. It now names every
// linked risk, asset and control, and someone who can update incidents can
// change them, with the same searchable pickers as the declaration form.

import { useMemo, useState } from 'react';
import { Link } from 'react-router';
import { toast } from 'sonner';
import { AlertTriangle, Database, Link2, Pencil, RotateCw, ShieldCheck, Siren } from 'lucide-react';
import { useI18n } from '../../hooks/useI18n';
import { assetTypeLabel } from '../../shared/labels';
import { Skeleton } from '../../shared/ds/States';
import { Btn } from '../../shared/ui';
import { apiErrorMessage } from '../../lib/apiError';
import { useIncident, useUpdateIncidentLinks } from './useIncidents';
import type { IncidentLink } from './incidentService';
import { LinkChecklist, type LinkOption } from './LinkChecklist';
import {
  CONTROL_PAGE,
  useAssetsForLinks,
  useControlsForLinks,
  useFiltered,
  useRisksForLinks,
  withKept,
} from './linkSources';

type Kind = 'risks' | 'assets' | 'controls';

const toOptions = (links: IncidentLink[] | undefined, deletedLabel: string): LinkOption[] =>
  (links ?? []).map((l) => ({ id: l.id, label: l.deleted ? deletedLabel : l.label }));

const toKept = (options: LinkOption[]): Record<string, LinkOption> =>
  Object.fromEntries(options.map((o) => [o.id, o]));

export function IncidentLinksSection({
  incidentId,
  canWrite,
}: {
  incidentId: number;
  canWrite: boolean;
}) {
  const { t } = useI18n();
  const detail = useIncident(incidentId);
  const mutation = useUpdateIncidentLinks(incidentId);
  const [editing, setEditing] = useState(false);

  const labelCls = 'text-[11px] font-semibold uppercase tracking-[.04em] text-ink-muted';
  const links = detail.data?.links;

  if (detail.isPending) {
    return (
      <section aria-busy="true" className="flex flex-col gap-2">
        <span className={labelCls}>{t('incidents.links.title', 'Liens')}</span>
        <span className="sr-only">{t('incidents.links.loading', 'Chargement des liens…')}</span>
        <Skeleton className="h-[26px] w-2/3 rounded-lg" />
        <Skeleton className="h-[26px] w-1/2 rounded-lg" />
      </section>
    );
  }
  if (detail.isError || !detail.data) {
    return (
      <section className="flex flex-col gap-2">
        <span className={labelCls}>{t('incidents.links.title', 'Liens')}</span>
        <p role="alert" className="m-0 text-[12.5px] text-ink-muted flex items-center gap-2">
          <AlertTriangle size={14} aria-hidden style={{ color: 'var(--high)' }} />
          {t('incidents.links.error', 'Les liens n’ont pas pu être chargés.')}
          <button
            type="button"
            onClick={() => void detail.refetch()}
            className="inline-flex items-center gap-1 font-semibold text-accent-strong hover:underline"
          >
            <RotateCw size={12} aria-hidden /> {t('incidents.declare.retry', 'Réessayer')}
          </button>
        </p>
      </section>
    );
  }

  const deletedLabel = t('incidents.links.deleted', 'Élément supprimé');

  return (
    <section className="flex flex-col gap-2.5" data-testid="incident-links">
      <div className="flex items-center justify-between">
        <span className={labelCls}>{t('incidents.links.title', 'Liens')}</span>
        {canWrite && !editing && (
          <button
            type="button"
            onClick={() => setEditing(true)}
            className="inline-flex items-center gap-1 text-[12px] font-semibold text-accent-strong hover:underline"
          >
            <Pencil size={12} aria-hidden /> {t('incidents.links.edit', 'Modifier les liens')}
          </button>
        )}
      </div>

      {editing ? (
        <LinksEditor
          initial={{
            risks: toOptions(links?.risks, deletedLabel),
            assets: toOptions(links?.assets, deletedLabel),
            controls: toOptions(links?.controls, deletedLabel),
          }}
          saving={mutation.isPending}
          onCancel={() => setEditing(false)}
          onSave={(ids) =>
            mutation.mutate(
              { risk_ids: ids.risks, asset_ids: ids.assets, control_ids: ids.controls },
              {
                onSuccess: () => {
                  toast.success(t('incidents.links.saved', 'Liens enregistrés.'));
                  setEditing(false);
                },
                onError: (e) =>
                  toast.error(
                    apiErrorMessage(e) ||
                      t('incidents.links.saveFailed', 'Les liens n’ont pas pu être enregistrés.'),
                  ),
              },
            )
          }
        />
      ) : (
        <>
          <LinkRow
            kind="risks"
            label={t('incidents.links.risks', 'Risques')}
            links={links?.risks}
            empty={t('incidents.links.none', 'Aucun')}
            deletedLabel={deletedLabel}
          />
          <LinkRow
            kind="assets"
            label={t('incidents.links.assets', 'Actifs')}
            links={links?.assets}
            empty={t('incidents.links.none', 'Aucun')}
            deletedLabel={deletedLabel}
          />
          <LinkRow
            kind="controls"
            label={t('incidents.links.controls', 'Contrôles')}
            links={links?.controls}
            empty={t('incidents.links.none', 'Aucun')}
            deletedLabel={deletedLabel}
          />
        </>
      )}
    </section>
  );
}

const ICON = { risks: Siren, assets: Database, controls: ShieldCheck } as const;

function hrefOf(kind: Kind, id: string): string | null {
  if (kind === 'risks') return `/risks?focus=${encodeURIComponent(id)}`;
  if (kind === 'assets') return `/assets?focus=${encodeURIComponent(id)}`;
  return null; // An internal control has no page of its own yet.
}

function LinkRow({
  kind,
  label,
  links,
  empty,
  deletedLabel,
}: {
  kind: Kind;
  label: string;
  links: IncidentLink[] | undefined;
  empty: string;
  deletedLabel: string;
}) {
  const Icon = ICON[kind];
  const chip =
    'inline-flex items-center gap-1.5 h-[26px] px-2.5 rounded-lg border border-border-default bg-surface-2 text-[12.5px] text-ink';
  return (
    <div className="flex items-start gap-2">
      <span className="w-[72px] shrink-0 pt-1 text-[12px] text-ink-soft">{label}</span>
      <div className="flex gap-1.5 flex-wrap">
        {(links ?? []).length === 0 ? (
          <span className="pt-1 text-[12.5px] text-ink-muted">{empty}</span>
        ) : (
          (links ?? []).map((l) => {
            const href = l.deleted ? null : hrefOf(kind, l.id);
            const body = (
              <>
                <Icon size={13} aria-hidden className="text-ink-muted" />
                {l.deleted ? <em className="text-ink-muted">{deletedLabel}</em> : l.label}
              </>
            );
            return href ? (
              <Link key={l.id} to={href} className={`${chip} hover:border-border-strong`}>
                {body}
              </Link>
            ) : (
              <span key={l.id} className={chip}>
                {body}
              </span>
            );
          })
        )}
      </div>
    </div>
  );
}

function LinksEditor({
  initial,
  saving,
  onCancel,
  onSave,
}: {
  initial: Record<Kind, LinkOption[]>;
  saving: boolean;
  onCancel: () => void;
  onSave: (ids: Record<Kind, string[]>) => void;
}) {
  const { t } = useI18n();
  const [selected, setSelected] = useState<Record<Kind, string[]>>({
    risks: initial.risks.map((o) => o.id),
    assets: initial.assets.map((o) => o.id),
    controls: initial.controls.map((o) => o.id),
  });
  // Ticked risks stay listed whatever the server search returns.
  const [keptRisks, setKeptRisks] = useState(() => toKept(initial.risks));
  const [search, setSearch] = useState<Record<Kind, string>>({
    risks: '',
    assets: '',
    controls: '',
  });

  const assetsQ = useAssetsForLinks();
  const risksQ = useRisksForLinks(search.risks);
  const controlsQ = useControlsForLinks();

  const toggle = (kind: Kind, o: LinkOption) => {
    setSelected((s) => ({
      ...s,
      [kind]: s[kind].includes(o.id) ? s[kind].filter((x) => x !== o.id) : [...s[kind], o.id],
    }));
    if (kind === 'risks') {
      setKeptRisks((m) => {
        const next = { ...m };
        if (next[o.id]) delete next[o.id];
        else next[o.id] = o;
        return next;
      });
    }
  };
  const onSearch = (kind: Kind) => (v: string) => setSearch((s) => ({ ...s, [kind]: v }));

  // A linked record deleted since is kept in the list, so it can be removed.
  const assetOptions = useMemo<LinkOption[]>(() => {
    const live = (assetsQ.data ?? []).map((a) => ({
      id: a.id,
      label: a.name,
      meta: a.type ? assetTypeLabel(t, a.type) : undefined,
    }));
    return withKept(live, toKept(initial.assets));
  }, [assetsQ.data, initial.assets, t]);
  const controlOptions = useMemo<LinkOption[]>(
    () =>
      withKept(
        (controlsQ.data ?? []).map((c) => ({ id: c.id, label: c.name })),
        toKept(initial.controls),
      ),
    [controlsQ.data, initial.controls],
  );

  // Suggestion (#1933 §6): the risks the chosen assets already carry come
  // first, so the usual link is one tick away.
  const suggestedRiskIDs = useMemo(() => {
    const chosen = new Set(selected.assets);
    const out = new Set<string>();
    for (const a of assetsQ.data ?? []) {
      if (chosen.has(a.id)) for (const r of a.risks ?? []) out.add(r.id);
    }
    return out;
  }, [assetsQ.data, selected.assets]);
  const suggestedRisks = useMemo<LinkOption[]>(() => {
    const out: LinkOption[] = [];
    for (const a of assetsQ.data ?? []) {
      if (!selected.assets.includes(a.id)) continue;
      for (const r of a.risks ?? []) {
        if (!out.some((o) => o.id === r.id)) out.push({ id: r.id, label: r.title });
      }
    }
    return out;
  }, [assetsQ.data, selected.assets]);

  const riskOptions = useMemo<LinkOption[]>(() => {
    const found = (risksQ.data?.items ?? [])
      .filter((r) => !suggestedRiskIDs.has(r.id))
      .map((r) => ({ id: r.id, label: r.title }));
    const kept = Object.fromEntries(
      Object.entries(keptRisks).filter(([id]) => !suggestedRiskIDs.has(id)),
    );
    const q = search.risks.trim().toLowerCase();
    const suggested = suggestedRisks
      .filter((o) => !q || o.label.toLowerCase().includes(q))
      .map((o) => ({ ...o, meta: t('incidents.links.suggestedTag', 'Suggéré') }));
    return [...suggested, ...withKept(found, kept)];
  }, [risksQ.data, keptRisks, suggestedRisks, suggestedRiskIDs, search.risks, t]);

  const filteredAssets = useFiltered(assetOptions, search.assets);
  const filteredControls = useFiltered(controlOptions, search.controls);

  const riskShown = risksQ.data?.items.length ?? 0;
  const riskTotal = risksQ.data?.total ?? 0;

  return (
    <div className="flex flex-col gap-3">
      <LinkChecklist
        label={t('incidents.links.assets', 'Actifs')}
        options={filteredAssets}
        selected={selected.assets}
        onToggle={(o) => toggle('assets', o)}
        search={search.assets}
        onSearch={onSearch('assets')}
        searchPlaceholder={t('incidents.declare.searchAssets', 'Rechercher un actif')}
        isLoading={assetsQ.isPending}
        isError={assetsQ.isError}
        onRetry={() => void assetsQ.refetch()}
        loadingText={t('incidents.declare.loadingAssets', 'Chargement de l’inventaire…')}
        errorText={t('incidents.declare.errorAssets', 'L’inventaire n’a pas pu être chargé.')}
        retryText={t('incidents.declare.retry', 'Réessayer')}
        emptyText={t('incidents.declare.emptyAssets', 'Aucun actif dans l’inventaire.')}
        noMatchText={t('incidents.declare.noMatch', 'Aucun résultat pour cette recherche.')}
      />
      <LinkChecklist
        label={t('incidents.links.risks', 'Risques')}
        hint={
          suggestedRisks.length > 0
            ? t('incidents.links.suggested', 'Risques déjà liés aux actifs choisis')
            : undefined
        }
        options={riskOptions}
        selected={selected.risks}
        onToggle={(o) => toggle('risks', o)}
        search={search.risks}
        onSearch={onSearch('risks')}
        searchPlaceholder={t('incidents.declare.searchRisks', 'Rechercher un risque')}
        isLoading={risksQ.isPending}
        isError={risksQ.isError && !risksQ.data}
        onRetry={() => void risksQ.refetch()}
        loadingText={t('incidents.declare.loadingRisks', 'Chargement du registre…')}
        errorText={t('incidents.declare.errorRisks', 'Le registre n’a pas pu être chargé.')}
        retryText={t('incidents.declare.retry', 'Réessayer')}
        emptyText={t('incidents.declare.emptyRisks', 'Aucun risque au registre.')}
        noMatchText={t('incidents.declare.noMatch', 'Aucun résultat pour cette recherche.')}
        footer={
          riskTotal > riskShown
            ? t('incidents.declare.moreRisks', { shown: riskShown, total: riskTotal })
            : undefined
        }
      />
      <LinkChecklist
        label={t('incidents.links.controls', 'Contrôles')}
        options={filteredControls}
        selected={selected.controls}
        onToggle={(o) => toggle('controls', o)}
        search={search.controls}
        onSearch={onSearch('controls')}
        searchPlaceholder={t('incidents.links.searchControls', 'Rechercher un contrôle')}
        isLoading={controlsQ.isPending}
        isError={controlsQ.isError}
        onRetry={() => void controlsQ.refetch()}
        loadingText={t('incidents.links.loadingControls', 'Chargement des contrôles…')}
        errorText={t('incidents.links.errorControls', 'Les contrôles n’ont pas pu être chargés.')}
        retryText={t('incidents.declare.retry', 'Réessayer')}
        emptyText={t('incidents.links.emptyControls', 'Aucun contrôle interne.')}
        footer={
          (controlsQ.data?.length ?? 0) >= CONTROL_PAGE
            ? t('incidents.links.controlsCeiling', { count: CONTROL_PAGE })
            : undefined
        }
        noMatchText={t('incidents.declare.noMatch', 'Aucun résultat pour cette recherche.')}
      />
      <div className="flex justify-end gap-2">
        <Btn label={t('incidents.links.cancel', 'Annuler')} onClick={onCancel} disabled={saving} />
        <Btn
          label={t('incidents.links.save', 'Enregistrer les liens')}
          icon={Link2}
          primary
          loading={saving}
          disabled={saving}
          onClick={() => onSave(selected)}
        />
      </div>
    </div>
  );
}
