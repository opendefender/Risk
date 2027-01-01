// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The structured review, as a page of its own (/incidents/:id/post-mortem).
//
// An incident that closes without a post-mortem teaches nothing, and the same
// incident happens again. The form is deliberately opinionated: it asks WHY
// (root cause) separately from WHAT (summary), it insists on corrective
// actions, and publishing turns each of those actions into a real mitigation
// plan — because a decision that stays in a document is not a decision.
//
// It used to be an overlay (PostMortemPanel), which opened behind the incident
// drawer (#1937) and, even once in front, had no URL, lost the form on reload
// and saved nothing until a button was pressed. #1941 makes it a route: the
// draft autosaves, the incident's own timeline can be imported, and each
// corrective action names the risk its mitigation plan will hang off.

import { useCallback, useMemo, useState, type ReactNode } from 'react';
import { useParams } from 'react-router';
import { useAuthStore } from '../../hooks/useAuthStore';
import { useFormat, useI18n } from '../../hooks/useI18n';
import { toast } from 'sonner';
import {
  Plus,
  Trash2,
  CheckCircle2,
  AlertTriangle,
  Lock,
  ArrowRight,
  Download,
  Loader2,
  CloudOff,
} from 'lucide-react';
import { Btn, Card } from '../../shared/ui';
import { DetailPage } from '../../shared/DetailPage';
import { useUIStore } from '../../store/uiStore';
import {
  useIncident,
  useIncidentTimeline,
  useLinkedRisks,
  usePostMortem,
  usePostMortemAutosave,
  usePostMortemMutations,
  type AutosaveState,
} from './useIncidents';
import { closureBlockMessage, postMortemFieldLabel } from './incidentMeta';
import type { PostMortemInput, PostMortemTimelineEntry } from './incidentService';
import {
  firstPostMortemError,
  fromLocalInput,
  importTimelineEvents,
  isImported,
  newCorrectiveAction,
  toLocalInput,
  toPostMortemInput,
} from './postMortemForm';

type Tr = (fr: string, en: string) => string;

const FIELD = 'w-full px-3 py-2 rounded-[9px] text-[13px] outline-none';
const FIELD_STYLE = {
  border: '1px solid var(--border-strong)',
  background: 'var(--bg)',
  color: 'var(--fg-primary)',
} as const;

type TextKey =
  | 'summary'
  | 'root_cause'
  | 'contributing_factors'
  | 'impact'
  | 'detection'
  | 'what_went_well'
  | 'lessons_learned';

// Declared at module level, not inside the page: a component defined in a
// render body is a new type on every render, so React remounts the textarea
// and focus is lost after each keystroke.
function TextField({
  label,
  hint,
  value,
  rows = 3,
  disabled,
  onChange,
}: {
  label: string;
  hint: string;
  value: string;
  rows?: number;
  disabled: boolean;
  onChange: (v: string) => void;
}) {
  return (
    <label className="block">
      <span className="text-[12px] font-medium" style={{ color: 'var(--fg-secondary)' }}>
        {label}
      </span>
      <span className="block text-[11.5px] mb-1" style={{ color: 'var(--fg-secondary)' }}>
        {hint}
      </span>
      <textarea
        rows={rows}
        className={FIELD}
        style={FIELD_STYLE}
        disabled={disabled}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
    </label>
  );
}

function SectionTitle({ children, action }: { children: ReactNode; action?: ReactNode }) {
  return (
    <div className="flex items-center justify-between">
      <h2 className="text-[12px] font-medium" style={{ color: 'var(--fg-secondary)' }}>
        {children}
      </h2>
      {action}
    </div>
  );
}

function AutosaveStatus({
  state,
  tr,
  onRetry,
}: {
  state: AutosaveState;
  tr: Tr;
  onRetry: () => void;
}) {
  const fmt = useFormat();
  const fmtTime = (d: Date) => fmt.time(d, { hour: '2-digit', minute: '2-digit' });
  let body: ReactNode = tr('Enregistrement automatique', 'Autosave on');
  let color = 'var(--fg-secondary)';
  if (state.kind === 'saving') {
    body = (
      <>
        <Loader2 size={12} className="animate-spin" /> {tr('Enregistrement…', 'Saving…')}
      </>
    );
  } else if (state.kind === 'saved') {
    const hhmm = fmtTime(state.at);
    body = (
      <>
        <CheckCircle2 size={12} /> {tr(`Enregistré à ${hhmm}`, `Saved at ${hhmm}`)}
      </>
    );
  } else if (state.kind === 'invalid') {
    color = 'var(--medium)';
    body = (
      <>
        <AlertTriangle size={12} /> {tr('Non enregistré : ', 'Not saved: ')}
        {state.message}
      </>
    );
  } else if (state.kind === 'error') {
    color = 'var(--critical)';
    body = (
      <>
        <CloudOff size={12} />
        {tr('Échec de l’enregistrement', 'Save failed')}
        {state.message ? tr(` : ${state.message}`, `: ${state.message}`) : ''}
        <button
          type="button"
          onClick={onRetry}
          className="font-medium underline ml-1"
          style={{ color: 'var(--accent-500)' }}
        >
          {tr('Réessayer', 'Retry')}
        </button>
      </>
    );
  }
  return (
    <span
      role="status"
      aria-live="polite"
      data-testid="pm-autosave"
      className="text-[12px] inline-flex items-center gap-1.5"
      style={{ color }}
    >
      {body}
    </span>
  );
}

function httpStatus(err: unknown): number | undefined {
  return (err as { response?: { status?: number } } | null)?.response?.status;
}

/**
 * The route element. Keyed by the incident id so that moving between two
 * reviews remounts the editor: a draft seeded from incident A must never be
 * autosaved onto incident B.
 */
export function PostMortemPage() {
  const { id } = useParams<{ id: string }>();
  return <PostMortemEditor key={id ?? ''} id={id} />;
}

function PostMortemEditor({ id }: { id: string | undefined }) {
  const parsed = Number(id);
  const incidentId = Number.isInteger(parsed) && parsed > 0 ? parsed : undefined;
  const lang = useUIStore((s) => s.lang);
  const { t } = useI18n();
  const fmt = useFormat();
  // Saving and publishing need incidents:update server-side; without it the
  // review is shown read-only rather than as a form that can only fail.
  const canUpdate = useAuthStore((s) => s.hasPermission('incidents:update'));
  const tr: Tr = useCallback((fr, en) => (lang === 'fr' ? fr : en), [lang]);

  const incidentQ = useIncident(incidentId);
  const pmQ = usePostMortem(incidentId ?? null);
  const {
    data: events = [],
    isLoading: eventsLoading,
    isError: eventsError,
    refetch: refetchEvents,
  } = useIncidentTimeline(incidentId);
  const { publish } = usePostMortemMutations(incidentId ?? null);

  const incident = incidentQ.data;
  const view = pmQ.data;
  const riskIds = useMemo(() => incident?.risk_ids ?? [], [incident?.risk_ids]);
  const risks = useLinkedRisks(riskIds);

  // Seeded once from the stored draft, then owned by the page: a refetch must
  // never overwrite what is being typed. Set during render (React's pattern for
  // state derived from a first load), not in an effect.
  const [form, setForm] = useState<PostMortemInput | null>(null);
  if (view && !form) setForm(toPostMortemInput(view.post_mortem));

  const published = view?.post_mortem.status === 'published';
  const locked = published || !canUpdate;
  // A published review is shown as stored — with the mitigation plans its
  // actions became — and never sent again.
  const shown = published && view ? toPostMortemInput(view.post_mortem) : form;
  const missing = view?.missing ?? [];
  const closureBlock = view ? closureBlockMessage(view, t, lang) : null;

  const validate = useCallback(
    (f: PostMortemInput) => firstPostMortemError(f, tr, riskIds),
    [tr, riskIds],
  );
  const { state: autosave, saveNow } = usePostMortemAutosave(
    incidentId ?? 0,
    form,
    // Not before the incident is known: its risks are what risk_id is
    // validated against.
    !!incidentId && !!view && !!incident && !locked,
    validate,
    () =>
      toast.error(tr('Brouillon non enregistré', 'Draft not saved'), {
        description: tr(
          'La dernière modification n’a pas pu être enregistrée en quittant la page.',
          'The last edit could not be saved when leaving the page.',
        ),
      }),
  );

  const set = <K extends keyof PostMortemInput>(k: K, v: PostMortemInput[K]) =>
    setForm((f) => (f ? { ...f, [k]: v } : f));

  const doPublish = async () => {
    if (!(await saveNow())) {
      toast.error(
        tr('Enregistrez le brouillon avant de publier', 'Save the draft before publishing'),
      );
      return;
    }
    try {
      const res = await publish.mutateAsync();
      if (res.mitigations_created > 0) {
        toast.success(
          tr(
            `Publié. ${res.mitigations_created} action(s) corrective(s) sont devenues des plans de traitement suivis.`,
            `Published. ${res.mitigations_created} corrective action(s) became tracked mitigation plans.`,
          ),
        );
      } else {
        toast.success(tr('Post-mortem publié', 'Post-mortem published'));
      }
      (res.not_converted ?? []).forEach((r) => toast.warning(r));
    } catch (e) {
      const msg = (e as { response?: { data?: { error?: string } } })?.response?.data?.error;
      toast.error(msg || tr('Publication impossible', 'Could not publish'));
    }
  };

  const notFound =
    incidentId === undefined ||
    httpStatus(incidentQ.error) === 404 ||
    httpStatus(pmQ.error) === 404;
  const loadError = notFound ? null : (incidentQ.error ?? pmQ.error);

  const riskLabel = (rid: string) => {
    const r = risks.find((x) => x.id === rid);
    return r?.title ?? `${tr('Risque', 'Risk')} ${rid.slice(0, 8)}`;
  };

  const timeline = shown?.timeline ?? [];
  const actions = shown?.corrective_actions ?? [];
  const pendingEvents = events.filter((ev) => !isImported(timeline, ev));

  const updateMoment = (i: number, patch: Partial<PostMortemTimelineEntry>) =>
    form &&
    set(
      'timeline',
      form.timeline.map((x, j) => (j === i ? { ...x, ...patch } : x)),
    );
  const updateAction = (i: number, patch: Partial<PostMortemInput['corrective_actions'][number]>) =>
    form &&
    set(
      'corrective_actions',
      form.corrective_actions.map((x, j) => (j === i ? { ...x, ...patch } : x)),
    );

  const text = (k: TextKey, label: string, hint: string, rows?: number) => (
    <TextField
      label={label}
      hint={hint}
      rows={rows}
      disabled={locked}
      value={(shown?.[k] as string | undefined) ?? ''}
      onChange={(v) => set(k, v)}
    />
  );

  return (
    <DetailPage
      title={
        incident
          ? `${tr('Post-mortem', 'Post-mortem')} INC-${incident.id} · ${incident.title}`
          : null
      }
      subtitle={
        published
          ? tr(
              'Publié. Le compte rendu ne peut plus être modifié.',
              'Published. The record can no longer be edited.',
            )
          : tr(
              'Brouillon enregistré automatiquement. Publier fige le compte rendu et crée les plans de traitement.',
              'Draft, saved automatically. Publishing freezes the record and creates the mitigation plans.',
            )
      }
      actions={
        !locked && view ? (
          <AutosaveStatus state={autosave} tr={tr} onRetry={() => void saveNow()} />
        ) : undefined
      }
      loading={incidentQ.isLoading || pmQ.isLoading}
      notFound={notFound}
      error={loadError}
      backLabel={tr('War Room', 'War Room')}
    >
      {shown && view && (
        <div className="grid gap-5 lg:grid-cols-[minmax(0,1fr)_320px]">
          <div className="space-y-4 min-w-0">
            {closureBlock && (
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
                <span>{closureBlock}</span>
              </div>
            )}

            {published && (
              <div
                className="rounded-[10px] p-3 flex items-start gap-2.5 text-[12.5px]"
                style={{ background: 'var(--bg-hover)', color: 'var(--fg-secondary)' }}
              >
                <Lock size={15} className="shrink-0 mt-0.5" />
                <span>
                  {tr(
                    'Un post-mortem publié n’est plus modifiable : c’est le compte rendu de ce que l’organisation a conclu.',
                    'A published post-mortem can no longer be edited: it is the record of what the organisation concluded.',
                  )}
                </span>
              </div>
            )}

            {!published && !canUpdate && (
              <div
                data-testid="pm-readonly"
                className="rounded-[10px] p-3 flex items-start gap-2.5 text-[12.5px]"
                style={{ background: 'var(--bg-hover)', color: 'var(--fg-secondary)' }}
              >
                <Lock size={15} className="shrink-0 mt-0.5" />
                <span>
                  {tr(
                    'Lecture seule : modifier ou publier ce post-mortem demande la permission de mettre à jour les incidents.',
                    'Read-only: editing or publishing this post-mortem needs the permission to update incidents.',
                  )}
                </span>
              </div>
            )}

            {text(
              'summary',
              tr('Résumé', 'Summary'),
              tr(
                'Ce qui s’est passé, en trois phrases, pour quelqu’un qui n’était pas là.',
                'What happened, in three sentences, for somebody who was not there.',
              ),
            )}
            {text(
              'root_cause',
              tr('Cause racine', 'Root cause'),
              tr(
                'Expliquez pourquoi c’est arrivé. Remontez jusqu’à la décision en cause, ou à celle que personne n’a prise.',
                'Explain why it happened. Go back to the decision behind it, or the one nobody made.',
              ),
            )}
            {text(
              'contributing_factors',
              tr('Facteurs aggravants', 'Contributing factors'),
              tr(
                'Les conditions sans lesquelles la cause racine n’aurait pas provoqué cet incident.',
                'The conditions without which the root cause would not have led to this incident.',
              ),
              2,
            )}
            {text(
              'impact',
              tr('Impact', 'Impact'),
              tr(
                'Ce que ça a coûté : utilisateurs, données, indisponibilité, argent, obligations.',
                'What it cost: users, data, downtime, money, obligations.',
              ),
              2,
            )}
            {text(
              'detection',
              tr('Détection', 'Detection'),
              tr(
                'Comment vous l’avez appris, même si c’est un client qui vous a prévenus.',
                'How you found out, even if a customer told you.',
              ),
              2,
            )}
            {text(
              'what_went_well',
              tr('Ce qui a bien fonctionné', 'What went well'),
              tr(
                'Notez aussi ce que l’équipe a bien fait pendant l’incident.',
                'Also note what the team did well during the incident.',
              ),
              2,
            )}

            {/* Timeline */}
            <section aria-labelledby="pm-timeline">
              <SectionTitle
                action={
                  !locked && (
                    <button
                      type="button"
                      onClick={() =>
                        set('timeline', [
                          ...(form?.timeline ?? []),
                          { at: new Date().toISOString(), title: '', kind: 'note' },
                        ])
                      }
                      className="text-[12px] font-medium inline-flex items-center gap-1"
                      style={{ color: 'var(--accent-500)' }}
                    >
                      <Plus size={13} /> {tr('Ajouter un moment', 'Add a moment')}
                    </button>
                  )
                }
              >
                <span id="pm-timeline">{tr('Chronologie', 'Timeline')}</span>
              </SectionTitle>
              <div className="mt-1.5 space-y-2">
                {timeline.map((e, i) => (
                  <div key={i} className="flex gap-2">
                    <input
                      type="datetime-local"
                      aria-label={tr('Date du moment', 'Moment date')}
                      className={FIELD}
                      style={{ ...FIELD_STYLE, maxWidth: 210 }}
                      disabled={locked}
                      value={toLocalInput(e.at)}
                      onChange={(ev) => {
                        const at = fromLocalInput(ev.target.value);
                        if (at) updateMoment(i, { at });
                      }}
                    />
                    <input
                      aria-label={tr('Que s’est-il passé ?', 'What happened?')}
                      className={FIELD}
                      style={FIELD_STYLE}
                      disabled={locked}
                      placeholder={tr('Que s’est-il passé ?', 'What happened?')}
                      value={e.title}
                      onChange={(ev) => updateMoment(i, { title: ev.target.value })}
                    />
                    {!locked && (
                      <button
                        type="button"
                        aria-label={tr('Retirer ce moment', 'Remove this moment')}
                        onClick={() =>
                          form &&
                          set(
                            'timeline',
                            form.timeline.filter((_, j) => j !== i),
                          )
                        }
                        className="w-9 h-9 rounded-[9px] flex items-center justify-center shrink-0"
                        style={{ background: 'var(--bg-hover)', color: 'var(--critical)' }}
                      >
                        <Trash2 size={14} />
                      </button>
                    )}
                  </div>
                ))}
                {timeline.length === 0 && (
                  <p className="text-[12px]" style={{ color: 'var(--fg-secondary)' }}>
                    {tr(
                      'Reconstituez la séquence : détection, escalade, confinement, résolution.',
                      'Reconstruct the sequence: detection, escalation, mitigation, resolution.',
                    )}
                  </p>
                )}
              </div>
            </section>

            {/* Corrective actions — the part that leaves the document. */}
            <section aria-labelledby="pm-actions">
              <SectionTitle
                action={
                  !locked && (
                    <button
                      type="button"
                      onClick={() =>
                        set('corrective_actions', [
                          ...(form?.corrective_actions ?? []),
                          newCorrectiveAction(),
                        ])
                      }
                      className="text-[12px] font-medium inline-flex items-center gap-1"
                      style={{ color: 'var(--accent-500)' }}
                    >
                      <Plus size={13} /> {tr('Ajouter une action', 'Add an action')}
                    </button>
                  )
                }
              >
                <span id="pm-actions">{tr('Actions correctives', 'Corrective actions')}</span>
              </SectionTitle>
              <p className="text-[11.5px] mb-1.5" style={{ color: 'var(--fg-secondary)' }}>
                {riskIds.length > 0
                  ? tr(
                      'À la publication, chacune devient un plan de traitement sur le risque choisi (par défaut, le premier risque lié à l’incident).',
                      'On publication, each becomes a mitigation plan on the chosen risk (by default, the first risk linked to the incident).',
                    )
                  : tr(
                      'Cet incident n’est lié à aucun risque : les actions seront conservées, mais aucun plan de traitement ne pourra être créé à la publication.',
                      'This incident is linked to no risk: the actions will be kept, but no mitigation plan can be created on publication.',
                    )}
              </p>
              <div className="space-y-2">
                {actions.map((a, i) => (
                  <Card key={i} style={{ padding: '10px 12px' }}>
                    <div className="flex gap-2 items-start">
                      <div className="flex-1 space-y-2 min-w-0">
                        <input
                          aria-label={tr('Action corrective', 'Corrective action')}
                          className={FIELD}
                          style={FIELD_STYLE}
                          disabled={locked}
                          placeholder={tr('Ce qu’il faut faire', 'What has to be done')}
                          value={a.title}
                          onChange={(ev) => updateAction(i, { title: ev.target.value })}
                        />
                        <div className="flex gap-2 flex-wrap">
                          <select
                            aria-label={tr('Priorité', 'Priority')}
                            className={FIELD}
                            style={{ ...FIELD_STYLE, maxWidth: 150 }}
                            disabled={locked}
                            value={a.priority ?? 'medium'}
                            onChange={(ev) => updateAction(i, { priority: ev.target.value })}
                          >
                            <option value="critical">{tr('Critique', 'Critical')}</option>
                            <option value="high">{tr('Élevée', 'High')}</option>
                            <option value="medium">{tr('Moyenne', 'Medium')}</option>
                            <option value="low">{tr('Faible', 'Low')}</option>
                          </select>
                          <input
                            type="date"
                            aria-label={tr('Échéance', 'Due date')}
                            className={FIELD}
                            style={{ ...FIELD_STYLE, maxWidth: 170 }}
                            disabled={locked}
                            value={a.due_date ? a.due_date.slice(0, 10) : ''}
                            onChange={(ev) =>
                              updateAction(i, {
                                due_date: ev.target.value
                                  ? new Date(ev.target.value).toISOString()
                                  : null,
                              })
                            }
                          />
                          {riskIds.length > 0 && (
                            <select
                              aria-label={tr('Risque traité', 'Risk addressed')}
                              className={FIELD}
                              style={{ ...FIELD_STYLE, maxWidth: 280 }}
                              disabled={locked}
                              value={a.risk_id ?? ''}
                              onChange={(ev) =>
                                updateAction(i, { risk_id: ev.target.value || undefined })
                              }
                            >
                              <option value="">
                                {tr('Risque par défaut de l’incident', 'Incident’s default risk')}
                              </option>
                              {riskIds.map((rid) => (
                                <option key={rid} value={rid}>
                                  {riskLabel(rid)}
                                </option>
                              ))}
                              {a.risk_id && !riskIds.includes(a.risk_id) && (
                                <option value={a.risk_id}>
                                  {tr(
                                    `${a.risk_id.slice(0, 8)} n’est plus lié à l’incident`,
                                    `${a.risk_id.slice(0, 8)} is no longer linked to the incident`,
                                  )}
                                </option>
                              )}
                            </select>
                          )}
                        </div>
                        {a.mitigation_id && (
                          <p
                            className="text-[11.5px] inline-flex items-center gap-1 flex-wrap"
                            style={{ color: 'var(--low)' }}
                          >
                            <CheckCircle2 size={12} />
                            {tr('Suivi comme plan de traitement', 'Tracked as a mitigation plan')}
                            {a.risk_id && <> · {riskLabel(a.risk_id)}</>}
                            <a
                              href={`/mitigations?focus=${a.mitigation_id}`}
                              className="inline-flex items-center gap-0.5 font-medium"
                              style={{ color: 'var(--accent-500)' }}
                            >
                              {tr('ouvrir', 'open')} <ArrowRight size={11} />
                            </a>
                          </p>
                        )}
                      </div>
                      {!locked && (
                        <button
                          type="button"
                          aria-label={tr('Retirer cette action', 'Remove this action')}
                          onClick={() =>
                            form &&
                            set(
                              'corrective_actions',
                              form.corrective_actions.filter((_, j) => j !== i),
                            )
                          }
                          className="w-9 h-9 rounded-[9px] flex items-center justify-center shrink-0"
                          style={{ background: 'var(--bg-hover)', color: 'var(--critical)' }}
                        >
                          <Trash2 size={14} />
                        </button>
                      )}
                    </div>
                  </Card>
                ))}
                {actions.length === 0 && (
                  <p className="text-[12px]" style={{ color: 'var(--medium)' }}>
                    {tr(
                      'Ajoutez ce qu’il faut changer pour que cet incident ne se reproduise pas.',
                      'Add what has to change so that this incident does not happen again.',
                    )}
                  </p>
                )}
              </div>
            </section>

            {/* The checklist — a reviewer sees the remaining fields, not a wall. */}
            {!locked && missing.length > 0 && (
              <div
                data-testid="pm-missing"
                className="rounded-[10px] p-3 text-[12.5px]"
                style={{ background: 'var(--bg-hover)', color: 'var(--fg-secondary)' }}
              >
                {tr('Reste à remplir avant publication : ', 'Still to fill in before publishing: ')}
                <strong style={{ color: 'var(--fg-primary)' }}>
                  {missing.map((m) => postMortemFieldLabel(m, lang)).join(' · ')}
                </strong>
              </div>
            )}

            {!locked && (
              <div className="flex justify-end gap-2 pt-1">
                <Btn
                  label={tr('Publier', 'Publish')}
                  icon={CheckCircle2}
                  primary
                  onClick={doPublish}
                  disabled={publish.isPending || missing.length > 0}
                />
              </div>
            )}
          </div>

          {/* The incident's own record, to import from rather than retype. */}
          <aside aria-labelledby="pm-incident-timeline" className="min-w-0">
            <Card style={{ padding: '12px 14px' }}>
              <SectionTitle
                action={
                  !locked &&
                  pendingEvents.length > 0 && (
                    <button
                      type="button"
                      onClick={() =>
                        form && set('timeline', importTimelineEvents(form.timeline, events))
                      }
                      className="text-[12px] font-medium inline-flex items-center gap-1"
                      style={{ color: 'var(--accent-500)' }}
                    >
                      <Download size={13} /> {tr('Tout importer', 'Import all')}
                    </button>
                  )
                }
              >
                <span id="pm-incident-timeline">
                  {tr('Chronologie de l’incident', 'Incident timeline')}
                </span>
              </SectionTitle>
              <p className="text-[11.5px] mt-0.5 mb-2" style={{ color: 'var(--fg-secondary)' }}>
                {tr(
                  'Ce que la plateforme a enregistré pendant l’incident.',
                  'What the platform recorded during the incident.',
                )}
              </p>
              {eventsLoading ? (
                <div className="space-y-2" aria-hidden>
                  {[0, 1, 2].map((k) => (
                    <div key={k} className="h-9 rounded-[8px] or-skeleton" />
                  ))}
                </div>
              ) : eventsError ? (
                <p className="text-[12px]" style={{ color: 'var(--critical)' }}>
                  {tr('Chronologie indisponible. ', 'Timeline unavailable. ')}
                  <button
                    type="button"
                    onClick={() => void refetchEvents()}
                    className="font-medium underline"
                    style={{ color: 'var(--accent-500)' }}
                  >
                    {tr('Réessayer', 'Retry')}
                  </button>
                </p>
              ) : events.length === 0 ? (
                <p className="text-[12px]" style={{ color: 'var(--fg-secondary)' }}>
                  {tr('Aucun événement enregistré.', 'No event recorded.')}
                </p>
              ) : (
                <ol className="space-y-2" data-testid="pm-incident-events">
                  {events.map((ev) => {
                    const done = isImported(timeline, ev);
                    return (
                      <li key={ev.id} className="text-[12px] flex items-start gap-2">
                        <div className="flex-1 min-w-0">
                          <div style={{ color: 'var(--fg-primary)' }}>{ev.message}</div>
                          <div className="text-[11px]" style={{ color: 'var(--fg-secondary)' }}>
                            {fmt.dateTime(ev.created_at)}
                          </div>
                        </div>
                        {done ? (
                          <span
                            className="text-[11px] inline-flex items-center gap-1 shrink-0"
                            style={{ color: 'var(--low)' }}
                          >
                            <CheckCircle2 size={11} /> {tr('Importé', 'Imported')}
                          </span>
                        ) : (
                          !locked && (
                            <button
                              type="button"
                              aria-label={tr(
                                `Importer « ${ev.message} »`,
                                `Import "${ev.message}"`,
                              )}
                              onClick={() =>
                                form && set('timeline', importTimelineEvents(form.timeline, [ev]))
                              }
                              className="text-[11.5px] font-medium shrink-0"
                              style={{ color: 'var(--accent-500)' }}
                            >
                              {tr('Importer', 'Import')}
                            </button>
                          )
                        )}
                      </li>
                    );
                  })}
                </ol>
              )}
            </Card>
          </aside>
        </div>
      )}
    </DetailPage>
  );
}
