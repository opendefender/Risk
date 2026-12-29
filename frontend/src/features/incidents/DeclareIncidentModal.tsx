// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// "Déclarer un incident".
//
// Declaring is the one moment where the person knows things the platform never
// will: which assets are involved, which risk this finally realises, and who
// needs to hear about it in the next five minutes. The form asks for exactly
// those, and nothing that could be derived later.

import { useEffect, useMemo, useState } from 'react';
import { z } from 'zod';
import { toast } from 'sonner';
import { Siren, X, Plus, Trash2, AlertTriangle } from 'lucide-react';
import { Btn } from '../../shared/ui';
import { useUIStore } from '../../store/uiStore';
import { useI18n } from '../../hooks/useI18n';
import { assetTypeLabel } from '../../shared/labels';
import { useIncidents } from './useIncidents';
import { apiErrorMessage } from '../../lib/apiError';
import {
  SEVERITIES,
  SEV,
  TYPES,
  CHANNELS,
  STAKEHOLDER_ROLES,
  typeLabel,
  roleLabel,
  channelLabel,
} from './incidentMeta';
import { useQuery, keepPreviousData } from '@tanstack/react-query';
import { api } from '../../lib/api';
import type { Asset } from '../../hooks/useAssetStore';
import type { Risk } from '../../hooks/useRiskStore';
import { ownershipService, type Assignee } from '../../services/ownershipService';
import type { IncidentSeverity, IncidentStakeholder } from './incidentService';
import { LinkChecklist, type LinkOption } from './LinkChecklist';

/** How many risks one search asks for. The register can be far larger; the
 *  search is how the rest are reached (#1878). */
export const RISK_PAGE = 50;

const declareSchema = z.object({
  title: z.string().trim().min(3, 'title'),
  description: z.string().trim().min(3, 'description'),
});

/** The form loads its own lists (#1878). It used to read the risk and asset
 *  stores, which only a visit to those pages fills: opened straight from
 *  /incidents it claimed the tenant had no assets and no risks. */
async function fetchAssets(): Promise<Asset[]> {
  const { data } = await api.get<Asset[] | { items?: Asset[] }>('/assets');
  return Array.isArray(data) ? data : (data.items ?? []);
}

async function fetchRisks(q: string): Promise<{ items: Risk[]; total: number }> {
  const { data } = await api.get<Risk[] | { items?: Risk[]; total?: number }>('/risks', {
    params: { q: q || undefined, page: 1, limit: RISK_PAGE },
  });
  if (Array.isArray(data)) return { items: data, total: data.length };
  const items = data.items ?? [];
  return { items, total: data.total ?? items.length };
}

function useDebounced<T>(value: T, ms: number): T {
  const [v, setV] = useState(value);
  useEffect(() => {
    const id = setTimeout(() => setV(value), ms);
    return () => clearTimeout(id);
  }, [value, ms]);
  return v;
}

export function DeclareIncidentModal({
  onClose,
  onCreated,
}: {
  onClose: () => void;
  onCreated?: (id: number) => void;
}) {
  const lang = useUIStore((s) => s.lang);
  const { t } = useI18n();
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const { createIncident } = useIncidents();

  const [assetSearch, setAssetSearch] = useState('');
  const [riskSearch, setRiskSearch] = useState('');
  const riskQuery = useDebounced(riskSearch.trim(), 250);

  const assetsQ = useQuery({
    queryKey: ['incidents', 'declare', 'assets'],
    queryFn: fetchAssets,
    staleTime: 30_000,
  });
  const risksQ = useQuery({
    queryKey: ['incidents', 'declare', 'risks', riskQuery],
    queryFn: () => fetchRisks(riskQuery),
    staleTime: 30_000,
    placeholderData: keepPreviousData,
  });
  // The same list the API validates against — the picker cannot offer somebody
  // the server would then refuse.
  const { data: assignable } = useQuery({
    queryKey: ['ownership', 'assignable', 'incidents'],
    queryFn: () => ownershipService.listAssignable({}),
  });
  const users: Assignee[] = assignable?.users ?? [];

  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [severity, setSeverity] = useState<IncidentSeverity>('high');
  const [type, setType] = useState(TYPES[0]);
  const [riskIDs, setRiskIDs] = useState<string[]>([]);
  const [assetIDs, setAssetIDs] = useState<string[]>([]);
  // A ticked risk stays listed when the search moves on, so it can be unticked.
  const [pickedRisks, setPickedRisks] = useState<Record<string, LinkOption>>({});
  const [stakeholders, setStakeholders] = useState<IncidentStakeholder[]>([
    { role: 'admin', channels: ['in_app', 'email'] },
  ]);
  const [saving, setSaving] = useState(false);
  const [touched, setTouched] = useState<{ title?: boolean; description?: boolean }>({});
  const [attempted, setAttempted] = useState(false);

  // Say why "Déclarer" will not go, next to the field, instead of greying the
  // button out without a word (#1878).
  const validation = declareSchema.safeParse({ title, description });
  const invalid = new Set(
    validation.success ? [] : validation.error.issues.map((i) => String(i.path[0])),
  );
  const showTitleError = invalid.has('title') && (touched.title || attempted);
  const showDescriptionError = invalid.has('description') && (touched.description || attempted);

  // A critical incident carries a commitment; say so before the click, not after.
  const criticalWarning = severity === 'critical';

  const toggleIn = (list: string[], set: (v: string[]) => void, id: string) =>
    set(list.includes(id) ? list.filter((x) => x !== id) : [...list, id]);

  const toggleRisk = (o: LinkOption) => {
    toggleIn(riskIDs, setRiskIDs, o.id);
    setPickedRisks((m) => {
      const next = { ...m };
      if (next[o.id]) delete next[o.id];
      else next[o.id] = o;
      return next;
    });
  };

  const submit = async () => {
    setAttempted(true);
    if (!validation.success) return;
    setSaving(true);
    try {
      const inc = await createIncident.mutateAsync({
        title: title.trim(),
        description: description.trim(),
        incident_type: type,
        severity,
        source: 'internal',
        reported_by: '', // stamped server-side from the token
        risk_ids: riskIDs,
        asset_ids: assetIDs,
        stakeholders: stakeholders.filter((s) => s.role || s.user_id),
      });
      toast.success(
        tr(
          'Incident déclaré. L’alerte part vers les personnes à prévenir.',
          'Incident declared. The alert is on its way to the people to notify.',
        ),
      );
      onCreated?.(inc.id);
      onClose();
    } catch (e) {
      // Show the server's reason. A generic "the declaration failed" on its own tells
      // the user nothing and tells us nothing either.
      toast.error(
        apiErrorMessage(e) ||
          tr(
            'L’incident n’a pas pu être déclaré. Votre saisie est conservée. Réessayez.',
            'The incident could not be declared. Your entries are still here. Try again.',
          ),
      );
    } finally {
      setSaving(false);
    }
  };

  const field = 'w-full px-3 py-2 rounded-[9px] text-[13px] outline-none';
  const fieldStyle = {
    border: '1px solid var(--border-strong)',
    background: 'var(--bg)',
    color: 'var(--fg-primary)',
  } as const;

  const assetOptions = useMemo<LinkOption[]>(() => {
    const q = assetSearch.trim().toLowerCase();
    return (assetsQ.data ?? [])
      .map((a) => ({
        id: a.id,
        label: a.name,
        meta: a.type ? assetTypeLabel(t, a.type) : undefined,
      }))
      .filter((o) => !q || `${o.label} ${o.meta ?? ''}`.toLowerCase().includes(q));
  }, [assetsQ.data, assetSearch, t]);

  const riskResults = risksQ.data?.items;
  const riskTotal = risksQ.data?.total ?? 0;
  const riskOptions = useMemo<LinkOption[]>(() => {
    const found = (riskResults ?? []).map((r) => ({ id: r.id, label: r.title }));
    const inResults = new Set(found.map((o) => o.id));
    const kept = Object.values(pickedRisks).filter((o) => !inResults.has(o.id));
    return [...kept, ...found];
  }, [riskResults, pickedRisks]);
  const riskShown = riskResults?.length ?? 0;

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4"
      style={{ background: 'var(--surface-overlay)', backdropFilter: 'blur(var(--overlay-blur))' }}
    >
      {/* Announced as a dialog and named by its heading; the incident list
          behind it stays in the accessibility tree otherwise. */}
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="declare-incident-title"
        className="w-full max-w-[640px] max-h-[90vh] flex flex-col rounded-[14px] or-scalein"
        style={{ background: 'var(--bg-elevated)', border: '1px solid var(--border-strong)' }}
      >
        <div
          className="px-5 py-4 flex items-center justify-between shrink-0"
          style={{ borderBottom: '1px solid var(--border)' }}
        >
          <h2
            id="declare-incident-title"
            className="text-[15px] font-bold inline-flex items-center gap-2"
            style={{ color: 'var(--fg-primary)' }}
          >
            <Siren size={16} style={{ color: 'var(--critical)' }} />
            {tr('Déclarer un incident', 'Declare an incident')}
          </h2>
          <button onClick={onClose} className="p-1.5 rounded-lg" aria-label={tr('Fermer', 'Close')}>
            <X size={18} />
          </button>
        </div>

        <div className="p-5 space-y-4 overflow-y-auto">
          <label className="block">
            <span className="text-[12px] font-semibold" style={{ color: 'var(--fg-secondary)' }}>
              {tr('Que se passe-t-il ?', 'What is happening?')}
            </span>
            <input
              autoFocus
              className={field}
              style={fieldStyle}
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              onBlur={() => setTouched((x) => ({ ...x, title: true }))}
              aria-invalid={showTitleError || undefined}
              aria-describedby={showTitleError ? 'declare-title-error' : undefined}
              placeholder={tr(
                'Ex : exfiltration suspectée depuis le serveur de facturation',
                'e.g. suspected exfiltration from the billing server',
              )}
            />
            {showTitleError && (
              <span
                id="declare-title-error"
                className="block text-[11.5px] mt-1"
                style={{ color: 'var(--critical)' }}
              >
                {t('incidents.declare.titleRequired', 'Donnez un titre d’au moins 3 caractères.')}
              </span>
            )}
          </label>

          <label className="block">
            <span className="text-[12px] font-semibold" style={{ color: 'var(--fg-secondary)' }}>
              {tr('Ce que l’on sait pour l’instant', 'What we know so far')}
            </span>
            <textarea
              rows={3}
              className={field}
              style={fieldStyle}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              onBlur={() => setTouched((x) => ({ ...x, description: true }))}
              aria-invalid={showDescriptionError || undefined}
              aria-describedby={showDescriptionError ? 'declare-description-error' : undefined}
              placeholder={tr(
                'Les faits, pas les hypothèses. Elles iront dans le post-mortem.',
                'Facts, not theories. Those belong in the post-mortem.',
              )}
            />
            {showDescriptionError && (
              <span
                id="declare-description-error"
                className="block text-[11.5px] mt-1"
                style={{ color: 'var(--critical)' }}
              >
                {t(
                  'incidents.declare.descriptionRequired',
                  'Décrivez ce que l’on sait, même en une phrase.',
                )}
              </span>
            )}
          </label>

          <div className="grid grid-cols-2 gap-3">
            <label className="block">
              <span className="text-[12px] font-semibold" style={{ color: 'var(--fg-secondary)' }}>
                {tr('Gravité', 'Severity')}
              </span>
              <select
                className={field}
                style={fieldStyle}
                value={severity}
                onChange={(e) => setSeverity(e.target.value as IncidentSeverity)}
              >
                {SEVERITIES.map((s) => (
                  <option key={s} value={s}>
                    {lang === 'fr' ? SEV[s].fr : SEV[s].en}
                  </option>
                ))}
              </select>
            </label>
            <label className="block">
              <span className="text-[12px] font-semibold" style={{ color: 'var(--fg-secondary)' }}>
                {tr('Type', 'Type')}
              </span>
              <select
                className={field}
                style={fieldStyle}
                value={type}
                onChange={(e) => setType(e.target.value)}
              >
                {TYPES.map((code) => (
                  <option key={code} value={code}>
                    {typeLabel(t, code)}
                  </option>
                ))}
              </select>
            </label>
          </div>

          {criticalWarning && (
            <div
              className="rounded-[10px] p-3 flex items-start gap-2.5 text-[12.5px]"
              style={{
                background: 'color-mix(in srgb, var(--critical) 8%, transparent)',
                border: '1px solid color-mix(in srgb, var(--critical) 35%, transparent)',
                color: 'var(--fg-primary)',
              }}
            >
              <AlertTriangle
                size={15}
                style={{ color: 'var(--critical)' }}
                className="shrink-0 mt-0.5"
              />
              <span>
                {tr(
                  'Un incident critique ne pourra pas être clôturé tant que son post-mortem n’est pas publié.',
                  'A critical incident cannot be closed until its post-mortem is published.',
                )}
              </span>
            </div>
          )}

          {/* Links. Real ids, so the incident actually joins the register. */}
          <LinkChecklist
            label={t('incidents.declare.assets', 'Actifs concernés')}
            options={assetOptions}
            selected={assetIDs}
            onToggle={(o) => toggleIn(assetIDs, setAssetIDs, o.id)}
            search={assetSearch}
            onSearch={setAssetSearch}
            searchPlaceholder={t('incidents.declare.searchAssets', 'Rechercher un actif')}
            isLoading={assetsQ.isPending}
            isError={assetsQ.isError}
            onRetry={() => void assetsQ.refetch()}
            loadingText={t('incidents.declare.loadingAssets', 'Chargement de l’inventaire…')}
            errorText={t(
              'incidents.declare.errorAssets',
              'L’inventaire n’a pas pu être chargé. Vous pouvez déclarer l’incident sans actif et le relier plus tard.',
            )}
            retryText={t('incidents.declare.retry', 'Réessayer')}
            emptyText={t('incidents.declare.emptyAssets', 'Aucun actif dans l’inventaire.')}
            noMatchText={t('incidents.declare.noMatch', 'Aucun résultat pour cette recherche.')}
          />

          <LinkChecklist
            label={t('incidents.declare.risks', 'Risques concrétisés')}
            hint={t(
              'incidents.declare.risksHint',
              'Les actions correctives du post-mortem viendront s’y rattacher.',
            )}
            options={riskOptions}
            selected={riskIDs}
            onToggle={toggleRisk}
            search={riskSearch}
            onSearch={setRiskSearch}
            searchPlaceholder={t('incidents.declare.searchRisks', 'Rechercher un risque')}
            isLoading={risksQ.isPending}
            isError={risksQ.isError && !risksQ.data}
            onRetry={() => void risksQ.refetch()}
            loadingText={t('incidents.declare.loadingRisks', 'Chargement du registre…')}
            errorText={t(
              'incidents.declare.errorRisks',
              'Le registre n’a pas pu être chargé. Vous pouvez déclarer l’incident sans risque et le relier plus tard.',
            )}
            retryText={t('incidents.declare.retry', 'Réessayer')}
            emptyText={t('incidents.declare.emptyRisks', 'Aucun risque au registre.')}
            noMatchText={t('incidents.declare.noMatch', 'Aucun résultat pour cette recherche.')}
            footer={
              riskTotal > riskShown
                ? t('incidents.declare.moreRisks', { shown: riskShown, total: riskTotal })
                : undefined
            }
          />

          {/* Stakeholders. Recording the channel per person is what makes
              "notify the stakeholders" a promise rather than a hope. */}
          <div>
            <div className="flex items-center justify-between">
              <span className="text-[12px] font-semibold" style={{ color: 'var(--fg-secondary)' }}>
                {tr('Parties prenantes à notifier', 'Stakeholders to notify')}
              </span>
              <button
                onClick={() => setStakeholders((s) => [...s, { channels: ['in_app', 'email'] }])}
                className="text-[12px] font-semibold inline-flex items-center gap-1"
                style={{ color: 'var(--accent-500)' }}
              >
                <Plus size={13} /> {tr('Ajouter', 'Add')}
              </button>
            </div>
            <div className="mt-1.5 space-y-2">
              {stakeholders.map((sh, i) => (
                <div
                  key={i}
                  className="rounded-[9px] p-2.5 space-y-2"
                  style={{ border: '1px solid var(--border)' }}
                >
                  <div className="flex gap-2">
                    <select
                      className={field}
                      style={fieldStyle}
                      aria-label={tr(
                        `Partie prenante ${i + 1} : personne`,
                        `Stakeholder ${i + 1}: person`,
                      )}
                      value={sh.user_id ?? ''}
                      onChange={(e) =>
                        setStakeholders((list) =>
                          list.map((x, j) =>
                            j === i ? { ...x, user_id: e.target.value || undefined } : x,
                          ),
                        )
                      }
                    >
                      <option value="">{tr('Par rôle', 'By role')}</option>
                      {users.map((u) => (
                        <option key={u.user_id} value={u.user_id}>
                          {u.full_name || u.email}
                        </option>
                      ))}
                    </select>
                    <select
                      className={field}
                      style={fieldStyle}
                      aria-label={tr(
                        `Partie prenante ${i + 1} : rôle`,
                        `Stakeholder ${i + 1}: role`,
                      )}
                      value={sh.role ?? ''}
                      onChange={(e) =>
                        setStakeholders((list) =>
                          list.map((x, j) =>
                            j === i ? { ...x, role: e.target.value || undefined } : x,
                          ),
                        )
                      }
                    >
                      <option value="">{tr('Aucun rôle', 'No role')}</option>
                      {STAKEHOLDER_ROLES.map((r) => (
                        <option key={r} value={r}>
                          {roleLabel(t, r)}
                        </option>
                      ))}
                    </select>
                    <button
                      onClick={() => setStakeholders((list) => list.filter((_, j) => j !== i))}
                      className="w-9 h-9 rounded-[9px] flex items-center justify-center shrink-0"
                      style={{ background: 'var(--bg-hover)', color: 'var(--critical)' }}
                      aria-label={tr('Retirer', 'Remove')}
                    >
                      <Trash2 size={14} />
                    </button>
                  </div>
                  <div className="flex gap-2 flex-wrap">
                    {CHANNELS.map((ch) => {
                      const on = sh.channels?.includes(ch) ?? false;
                      return (
                        <button
                          key={ch}
                          onClick={() =>
                            setStakeholders((list) =>
                              list.map((x, j) => {
                                if (j !== i) return x;
                                const cur = x.channels ?? [];
                                return {
                                  ...x,
                                  channels: cur.includes(ch)
                                    ? cur.filter((c) => c !== ch)
                                    : [...cur, ch],
                                };
                              }),
                            )
                          }
                          className="h-7 px-2 rounded-[7px] text-[11.5px] font-semibold"
                          style={{
                            background: on
                              ? 'color-mix(in srgb, var(--accent) 14%, transparent)'
                              : 'var(--bg-hover)',
                            color: on ? 'var(--accent)' : 'var(--fg-secondary)',
                          }}
                        >
                          {channelLabel(t, ch)}
                        </button>
                      );
                    })}
                  </div>
                </div>
              ))}
              {stakeholders.length === 0 && (
                <p className="text-[12px]" style={{ color: 'var(--medium)' }}>
                  {tr(
                    'Sans partie prenante, l’alerte partira aux administrateurs.',
                    'With no stakeholder, the alert goes to the administrators.',
                  )}
                </p>
              )}
            </div>
          </div>
        </div>

        <div
          className="px-5 py-4 flex justify-end gap-2 shrink-0"
          style={{ borderTop: '1px solid var(--border)' }}
        >
          <Btn label={tr('Annuler', 'Cancel')} onClick={onClose} />
          <Btn
            label={saving ? tr('Déclaration…', 'Declaring…') : tr('Déclarer', 'Declare')}
            icon={Siren}
            primary
            onClick={submit}
            disabled={saving}
          />
        </div>
      </div>
    </div>
  );
}
