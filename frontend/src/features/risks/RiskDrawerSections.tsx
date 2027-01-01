// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The contents of the risk drawer's sections (#913, #1967): responsibilities and
// control mappings, lifecycle, score working, SmartScore, financial
// quantification, CTI, treatment plan and the audit timeline. RiskDrawer.tsx
// stacks them into its tabs and owns their spacing.

import { useFormat, useI18n, usePreferredDate } from '../../hooks/useI18n';
import { useState } from 'react';
import { Link, useNavigate } from 'react-router';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { z } from 'zod';
import { toast } from 'sonner';
import {
  X,
  ChevronDown,
  Route as RouteIcon,
  Calculator,
  SlidersHorizontal,
  Loader2,
  Bug,
  ListChecks,
} from 'lucide-react';
import { Btn, SkeletonRows, EmptyState, ErrorState } from '../../shared/ui';
import { ProgressState } from '../../shared/ProgressState';
import { HistoryTimeline } from '../../shared/HistoryTimeline';
import { useEntityTimeline } from '../entity-drawer/useEntityDrawer';
import { toHistoryEntries } from './riskTimelineEntries';
import { Collapse } from '../../shared/ds';
import { useUIStrings } from '../../shared/uiStrings';
import { useUIStore } from '../../store/uiStore';
import { useRiskStore, type RiskPhase } from '../../hooks/useRiskStore';
import { useAuthStore } from '../../hooks/useAuthStore';
import { relTime, type UiRisk } from './riskMap';
import { ScoreWorking } from './components/ScoreWorking';
import { useRiskFinancial } from '../financial/useFinancial';
import { useRiskSmartScore } from './useSmartScore';
import { SmartRiskFactors, SmartRiskHeadline, SmartRiskRadar } from './components/SmartRiskRadar';
import { useAIStatus, useTreatmentPlan } from '../ai/useAi';
import { ClosurePanel } from './ClosurePanel';
import { LifecycleStepper } from './LifecycleStepper';
import { useRiskMappings, useCreateMapping, useDeleteMapping } from './useTaxonomy';
import { ComplianceMappingField, type MappingDraft } from './ComplianceMappingField';
import { OwnershipFields } from '../../shared/UserPicker';
import { ownershipPatch, type OwnershipRole } from '../../services/ownershipService';
import { mappingHref, mappingLabel } from '../../services/taxonomyService';
import { ctiService } from '../cti/ctiService';
import { upgradeRequiredOf, useFeature } from '../billing/useEntitlements';
import type { LocaleCode } from '../../i18n/locales';
import { currencyLabel, rateLine, toDisplay } from '../financial/money';
import type { Amount, Methodology } from '../financial/financialService';
import { MethodologyModal } from '../financial/MethodologyModal';
import { FeatureGate } from '../../shared/FeatureGate';
import { useRegisterMoney } from './useRiskRegisterData';

// DrawerTimeline — the "Timeline" tab: who changed this risk, and when, from
// the merged entity timeline (GET /entities/risk/:id/timeline), rendered with the
// shared HistoryTimeline primitive (UX-25).
//
// Every entry comes from the audit trail with its author (#793): a person, a
// token's owner, or a job by name such as the Score Engine. That is the same
// answer the score working gives. It used to read GET /risks/:id/timeline,
// whose changed_by named the risk's creator for every change.
export function DrawerTimeline({ r }: { r: UiRisk }) {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const { data, isLoading, error, hasNextPage, isFetchingNextPage, fetchNextPage } =
    useEntityTimeline('risk', r.id, true);

  const entries = toHistoryEntries(
    (data?.pages ?? []).flatMap((p) => p.events),
    tr,
  );

  return (
    <div className="py-5 px-[22px]">
      {r.statusValue === 'closed' && <ClosurePanel riskId={r.id} className="mb-5" />}
      <HistoryTimeline
        entries={entries}
        isLoading={isLoading}
        error={!!error}
        emptyLabel={tr(
          'Aucun changement enregistré pour ce risque.',
          'No changes recorded for this risk yet.',
        )}
        errorLabel={tr('Chargement de l’historique impossible.', 'Could not load the history.')}
        formatDate={(iso) => relTime(iso, lang)}
      />
      {hasNextPage && (
        <div className="mt-3">
          <Btn
            label={
              isFetchingNextPage ? tr('Chargement…', 'Loading…') : tr('Afficher plus', 'Show more')
            }
            onClick={() => void fetchNextPage()}
          />
        </div>
      )}
    </div>
  );
}

// DrawerCTI — the "CTI" tab.
//
// This tab rendered the string "Coming soon" for every risk, including risks the
// CTI engine itself created. Those carry `source_cve_id`, and /cti/vulnerabilities/:cve
// returns the real NVD + CISA-KEV record for it, so the data was one call away
// (W0-05 / D10).
//
// Two honest outcomes, and which one you get depends on the risk rather than on
// the release:
//
//   - the risk names a CVE  → its real advisory: CVSS, CISA-KEV status and due
//     date, MITRE tactics/techniques, remediation, with a link into Threat Intel;
//   - the risk names none   → says so, and explains what would populate it,
//     instead of implying the whole tab is unbuilt.
export function DrawerCTI({ r }: { r: UiRisk }) {
  const { fmt: nf } = useI18n();
  const lang = useUIStore((s) => s.lang);
  const when = usePreferredDate();
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const navigate = useNavigate();
  const cve = r.raw.source_cve_id ?? '';
  // The advisory comes from the CTI routes, which open at Business (#783). On a
  // plan without them the tab names the CVE and says what would show it.
  const cti = useFeature('cti');

  const { data, isLoading, isError } = useQuery({
    queryKey: ['cti', 'vulnerability', cve],
    queryFn: () => ctiService.get(cve),
    enabled: !!cve && !cti.loading && !cti.locked,
  });

  if (!cve) {
    return (
      <div>
        <p className="m-0 text-[13px] text-ink">{tr('Aucune CVE associée', 'No CVE linked')}</p>
        <p className="m-0 mt-1 mb-3 text-[12.5px] text-ink-muted leading-relaxed">
          {tr(
            'Ce risque n’est rattaché à aucune vulnérabilité publique. Les risques créés par le renseignement sur les menaces (CTI), ou rattachés à une CVE, affichent ici leur avis complet (CVSS, CISA KEV, MITRE ATT&CK).',
            'This risk is not linked to a public vulnerability. Risks raised by threat intelligence (CTI), or linked to a CVE, show the full advisory here (CVSS, CISA KEV, MITRE ATT&CK).',
          )}
        </p>
        <Btn
          label={tr('Ouvrir Threat Intel', 'Open Threat Intel')}
          onClick={() => navigate('/threat-map')}
        />
      </div>
    );
  }

  if (cti.locked) {
    const plan = cti.requiredPlan.charAt(0).toUpperCase() + cti.requiredPlan.slice(1);
    return (
      <div>
        <EmptyState
          icon={Bug}
          title={cve}
          description={tr(
            `Ce risque est rattaché à ${cve}. L’avis complet (CVSS, CISA KEV, MITRE ATT&CK) vient du renseignement sur les menaces, disponible à partir du plan ${plan}.`,
            `This risk is linked to ${cve}. The full advisory (CVSS, CISA KEV, MITRE ATT&CK) comes from threat intelligence, available from the ${plan} plan.`,
          )}
          primaryAction={
            <Btn
              label={tr('Voir les plans', 'See plans')}
              onClick={() => navigate('/settings?tab=billing')}
            />
          }
        />
      </div>
    );
  }

  if (isLoading || cti.loading)
    return (
      <div>
        <SkeletonRows rows={4} />
      </div>
    );

  if (isError || !data) {
    // Not an empty state: the risk DOES name a CVE, so "nothing here" would be
    // a different and wrong claim.
    return (
      <div>
        <ErrorState
          title={tr('Avis indisponible', 'Advisory unavailable')}
          description={tr(
            `L’avis sur ${cve} n’a pas pu être chargé. Le flux de menaces n’a peut-être pas encore été synchronisé.`,
            `The advisory for ${cve} could not be loaded. The threat feed may not have been synchronised yet.`,
          )}
          onRetry={() => navigate('/threat-map')}
          retryLabel={tr('Ouvrir Threat Intel', 'Open Threat Intel')}
        />
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex items-center gap-2.5 flex-wrap">
        <span className="mono text-[13px] font-medium text-ink">{data.cve_id}</span>
        {data.cvss_v3 > 0 && (
          <span
            className="mono text-[12px] font-medium px-2 py-0.5 rounded"
            style={{ background: 'var(--bg-hover)', color: 'var(--fg-secondary)' }}
          >
            CVSS {nf.fixed(data.cvss_v3, 1)}
          </span>
        )}
        {data.cisa_known && (
          <span
            className="text-[11px] font-medium px-2 py-0.5 rounded-full"
            style={{
              color: 'var(--critical)',
              background: 'color-mix(in srgb,var(--critical) 14%,transparent)',
            }}
          >
            CISA KEV
          </span>
        )}
      </div>

      {data.description && (
        <div className="text-[13px] text-ink-soft leading-relaxed">{data.description}</div>
      )}

      {data.cisa_known && data.cisa_due_date && (
        <Fact
          label={tr('Échéance CISA', 'CISA due date')}
          value={when.calendarDate(data.cisa_due_date)}
        />
      )}
      {!!data.mitre_tactics?.length && (
        <Fact
          label={tr('Tactiques MITRE', 'MITRE tactics')}
          value={data.mitre_tactics.join(', ')}
        />
      )}
      {!!data.mitre_techniques?.length && (
        <Fact
          label={tr('Techniques MITRE', 'MITRE techniques')}
          value={data.mitre_techniques.join(', ')}
        />
      )}
      {data.remediation && (
        <Fact label={tr('Remédiation', 'Remediation')} value={data.remediation} />
      )}

      <Btn
        label={tr('Voir dans Threat Intel', 'View in Threat Intel')}
        onClick={() => navigate(`/threat-map?q=${encodeURIComponent(data.cve_id)}`)}
      />
    </div>
  );
}

function Fact({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <div className="text-[11.5px] font-medium text-ink-muted mb-1">{label}</div>
      <div className="text-[13px] text-ink leading-relaxed">{value}</div>
    </div>
  );
}

// DrawerAI — the "IA" tab: generates a synthesis + suggested treatment plan for
// this risk via the live /ai/risks/:id/treatment-plan endpoint (spec §12.1). Claude
// when configured, deterministic template otherwise (shown in the provenance line).
export function DrawerAI({ r }: { r: UiRisk }) {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const locale = lang === 'fr' ? 'fr' : 'en';
  const plan = useTreatmentPlan();
  const res = plan.data;
  // "IA" is promised only when a generative model actually answers (#1863).
  // Without one the local rule-based template writes the plan, and the copy
  // says so instead of calling it AI.
  const llm = useAIStatus().data?.llm_enabled === true;

  const stratLabel: Record<string, string> = {
    mitigate: tr('Atténuer', 'Mitigate'),
    accept: tr('Accepter', 'Accept'),
    transfer: tr('Transférer', 'Transfer'),
    avoid: tr('Éviter', 'Avoid'),
  };
  const prioColor: Record<string, string> = {
    high: 'var(--critical)',
    medium: 'var(--high)',
    low: 'var(--accent)',
  };
  // The plan carries lowercase enums; an unknown one is shown capitalised.
  const L = useUIStrings();
  const priorityLabel = (value: string) => {
    const labels: Record<string, string> = { high: L.high, medium: L.medium, low: L.low };
    const key = value.toLowerCase();
    return labels[key] ?? key.charAt(0).toUpperCase() + key.slice(1);
  };

  return (
    <div>
      <div className="flex items-start gap-2 mb-4">
        <div className="flex-1">
          <h3 className="m-0 text-[14px] font-medium text-ink mb-1">
            {llm
              ? tr('Plan de traitement assisté par IA', 'AI-assisted treatment plan')
              : tr('Plan de traitement suggéré', 'Suggested treatment plan')}
          </h3>
          <div className="text-[12.5px] text-ink-soft leading-relaxed">
            {llm
              ? tr(
                  "L'IA synthétise ce risque et propose une stratégie et un plan d'actions, à partir de son score, sa criticité et l'actif lié.",
                  'The AI synthesises this risk and proposes a strategy and action plan from its score, criticality and linked asset.',
                )
              : tr(
                  "Une stratégie et un plan d'actions proposés à partir du titre, de la description, du score et de la criticité du risque, par des règles locales.",
                  "A strategy and action plan proposed from the risk's title, description, score and criticality, by local rules.",
                )}
          </div>
        </div>
      </div>

      <button
        onClick={() => plan.mutate({ riskId: r.id, locale })}
        disabled={plan.isPending}
        className="w-full h-11 rounded-full flex items-center justify-center gap-2 text-fg-primary text-[13.5px] font-medium disabled:opacity-60"
        style={{ background: 'var(--accent-solid)', color: 'var(--fg-on-solid)' }}
      >
        {plan.isPending ? <Loader2 size={17} className="animate-spin" /> : <ListChecks size={17} />}
        {plan.isPending
          ? tr('Génération…', 'Generating…')
          : res
            ? tr('Régénérer', 'Regenerate')
            : llm
              ? tr('Générer avec l’IA', 'Generate with AI')
              : tr('Proposer un plan', 'Propose a plan')}
      </button>

      {plan.isPending && (
        // Informative wait (UX-09): the LLM call takes a few seconds — surface the
        // conceptual steps + the risk being analysed instead of a bare spinner.
        <ProgressState
          title={tr('Analyse en cours…', 'Analysing…')}
          stat={tr(`Risque : ${r.name}`, `Risk: ${r.name}`)}
          steps={[
            tr('Analyse du risque et de l’actif lié', 'Analysing the risk and linked asset'),
            tr('Choix de la stratégie de traitement', 'Choosing the treatment strategy'),
            tr('Priorisation du plan d’actions', 'Prioritising the action plan'),
          ]}
        />
      )}

      {plan.isError && (
        <div className="mt-4 text-[12.5px]" style={{ color: 'var(--critical)' }}>
          {tr(
            'Le plan n’a pas pu être généré. Réessayez.',
            'The plan could not be generated. Please try again.',
          )}
        </div>
      )}

      {res && (
        <div
          className="mt-5 space-y-4"
          style={{ animation: 'or-fadeup var(--dur-slow) var(--ease-out)' }}
        >
          <div>
            <div className="text-xs font-medium text-ink-muted mb-1.5">
              {tr('Synthèse', 'Summary')}
            </div>
            <div className="text-[13px] text-ink leading-relaxed">{res.plan.summary}</div>
          </div>

          <div className="flex items-center gap-2">
            <span className="text-xs font-medium text-ink-muted">
              {tr('Stratégie', 'Strategy')}
            </span>
            <span
              className="text-[12px] font-medium px-2.5 py-1 rounded-full"
              style={{
                background: 'var(--accent-soft)',
                color: 'var(--accent-500)',
                border: '1px solid var(--accent-line)',
              }}
            >
              {stratLabel[res.plan.recommended_strategy] ?? res.plan.recommended_strategy}
            </span>
          </div>

          <div>
            <div className="text-xs font-medium text-ink-muted mb-2">
              {tr('Plan d’actions', 'Action plan')}
            </div>
            <div className="space-y-2.5">
              {res.plan.actions.map((a, i) => (
                <div
                  key={i}
                  className="p-3 rounded-[11px]"
                  style={{ background: 'var(--bg-elevated)', border: '1px solid var(--border)' }}
                >
                  <div className="flex items-center gap-2 mb-1">
                    <span
                      className="w-5 h-5 rounded-full flex items-center justify-center text-[11px] font-medium text-fg-primary shrink-0"
                      style={{ background: prioColor[a.priority] ?? 'var(--accent)' }}
                    >
                      {i + 1}
                    </span>
                    <span className="text-[13px] font-medium text-ink flex-1">{a.title}</span>
                    <span
                      className="text-xs font-medium"
                      style={{ color: prioColor[a.priority] ?? 'var(--accent)' }}
                    >
                      {priorityLabel(a.priority)}
                    </span>
                  </div>
                  <div className="text-[12.5px] text-ink-soft leading-relaxed pl-7">
                    {a.description}
                  </div>
                </div>
              ))}
            </div>
          </div>

          {res.plan.rationale && (
            <div className="text-[12px] text-ink-soft italic leading-relaxed">
              {res.plan.rationale}
            </div>
          )}

          <div
            className="text-[11px] text-ink-muted pt-1"
            style={{ borderTop: '1px solid var(--border)' }}
          >
            {/* Said in the user's terms (#1863). It used to read "template ·
                local mode (set ANTHROPIC_API_KEY for Claude)": an environment
                variable shown to someone who cannot set it, under a heading
                that promised AI. */}
            <span className="pt-2 inline-block" data-testid="treatment-plan-source">
              {tr('Généré par', 'Generated by')} :{' '}
              <span className="font-medium">
                {res.generated_by === 'template'
                  ? tr(
                      'modèle local à base de règles, sans IA générative',
                      'local template built on rules, no generative AI',
                    )
                  : res.generated_by}
              </span>
            </span>
          </div>
        </div>
      )}
    </div>
  );
}

/** The three slots of who answers for the risk, assigned in place. */
export function DrawerOwnership({ r }: { r: UiRisk }) {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const canUpdate = useAuthStore((s) => s.hasPermission('risks:update'));
  const updateRisk = useRiskStore((s) => s.updateRisk);
  const [savingOwner, setSavingOwner] = useState(false);

  // Assignment saves immediately. It is a one-field decision with an obvious
  // undo (pick someone else), so a Save button would only add a step people
  // forget — which is how "j'ai assigné mais rien ne s'est passé" happens.
  const assign = async (role: OwnershipRole, userId: string | null) => {
    setSavingOwner(true);
    try {
      await updateRisk(r.id, ownershipPatch({ [role]: userId }));
      toast.success(
        userId
          ? tr('Affectation enregistrée', 'Assignment saved')
          : tr('Affectation retirée', 'Assignment removed'),
      );
    } catch {
      toast.error(
        tr(
          'L’affectation n’a pas pu être modifiée. Réessayez.',
          'The assignment could not be changed. Try again.',
        ),
      );
    } finally {
      setSavingOwner(false);
    }
  };

  return (
    <OwnershipFields
      value={r.raw}
      onChange={assign}
      permission="risks:update"
      disabled={!canUpdate || savingOwner}
    />
  );
}

/** Compliance references: real controls, each one clickable through. */
export function DrawerControls({ r }: { r: UiRisk }) {
  const { t } = useI18n();
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const navigate = useNavigate();
  const canUpdate = useAuthStore((s) => s.hasPermission('risks:update'));
  const { data, isLoading, isError, refetch } = useRiskMappings(r.id);
  const deleteMapping = useDeleteMapping(r.id);
  const createMapping = useCreateMapping(r.id);
  const [mappingDrafts, setMappingDrafts] = useState<MappingDraft[]>([]);

  const addMappings = async () => {
    for (const d of mappingDrafts) {
      try {
        await createMapping.mutateAsync({
          framework_id: d.framework_id,
          control_id: d.control_id ?? null,
        });
      } catch {
        toast.error(
          tr(
            `Impossible de rattacher ${d.label}. Ajoutez-le à nouveau.`,
            `Could not map ${d.label}. Add it again.`,
          ),
        );
      }
    }
    setMappingDrafts([]);
  };

  if (isLoading) {
    return (
      <div className="flex gap-1.5" aria-busy="true">
        <span className="or-skeleton h-[26px] w-24 rounded-lg" />
        <span className="or-skeleton h-[26px] w-20 rounded-lg" />
      </div>
    );
  }
  if (isError) {
    return (
      <p className="m-0 text-[12.5px] text-ink-muted">
        {t('riskRegister.drawer.controlsError')}{' '}
        <button
          type="button"
          onClick={() => void refetch()}
          className="font-medium text-accent-strong hover:underline"
        >
          {t('riskRegister.retry')}
        </button>
      </p>
    );
  }
  const mappings = data ?? [];
  return (
    <div>
      {mappings.length === 0 ? (
        <p className="m-0 text-[12.5px] text-ink-muted">{t('riskRegister.drawer.noControls')}</p>
      ) : (
        <div className="flex flex-wrap gap-1.5">
          {mappings.map((m) => (
            <span
              key={m.id}
              className="inline-flex items-center gap-1.5 min-h-[26px] px-2.5 rounded-lg bg-surface-3 text-[12px] text-ink-soft"
            >
              <Link to={mappingHref(m)} className="mono hover:text-ink hover:underline">
                {mappingLabel(m)}
              </Link>
              {canUpdate ? (
                <button
                  type="button"
                  onClick={() => deleteMapping.mutate(m.id)}
                  aria-label={`${tr('Retirer', 'Remove')} ${mappingLabel(m)}`}
                  className="-mr-1.5 size-6 inline-flex items-center justify-center hover:text-ink"
                >
                  <X size={12} aria-hidden="true" />
                </button>
              ) : null}
            </span>
          ))}
        </div>
      )}
      {canUpdate ? (
        <div className="mt-3">
          <ComplianceMappingField
            value={mappingDrafts}
            onChange={setMappingDrafts}
            onImportFramework={() => navigate('/compliance')}
            disabled={createMapping.isPending}
          />
          {mappingDrafts.length > 0 ? (
            <button
              type="button"
              onClick={addMappings}
              className="mt-2 rounded-full px-3 py-1.5 text-[12px] font-medium"
              style={{ background: 'var(--accent-solid)', color: 'var(--fg-on-solid)' }}
            >
              {tr('Rattacher', 'Map')}
            </button>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}

/** The trigger of an on-demand part; pair it with the Collapse it controls. */
function MoreToggle({
  controls,
  open,
  onToggle,
  label,
}: {
  controls: string;
  open: boolean;
  onToggle: () => void;
  label: string;
}) {
  return (
    <button
      type="button"
      aria-expanded={open}
      aria-controls={controls}
      onClick={onToggle}
      className="mt-3 inline-flex items-center gap-1.5 min-h-8 text-[13px] font-medium text-accent-strong hover:underline"
    >
      {label}
      <ChevronDown
        size={15}
        aria-hidden="true"
        className={`transition-transform duration-fast ${open ? 'rotate-180' : ''}`}
      />
    </button>
  );
}

export function DrawerScore({ r }: { r: UiRisk }) {
  // The working comes from the server (#486). The three gauges that stood here
  // were computed client-side from the mapped row, and the asset-criticality one
  // could contradict the factor the Score Engine actually used — directly above
  // the verified working. The terms and their ranges are in the working itself.
  return (
    <div>
      <ScoreWorking riskId={r.id} storedScore={r.score} />
    </div>
  );
}

/* ---------------- smart score (multifactor, spec §8) ---------------- */
/** Shown at once; the other factors, the radar and the weights open on demand. */
const TOP_FACTORS = 3;

export function DrawerSmart({ r }: { r: UiRisk }) {
  const { t } = useI18n();
  const [more, setMore] = useState(false);
  const moreId = `risk-${r.id}-smart-more`;
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const navigate = useNavigate();
  const { data, isLoading, isError, refetch } = useRiskSmartScore(r.id);

  // The headline carries the title once the score is there.
  const title = (
    <h3 className="m-0 mb-2.5 text-[14px] font-medium text-ink">
      {t('riskRegister.drawer.section.smart')}
    </h3>
  );

  if (isLoading) {
    return (
      <div>
        {title}
        <SkeletonRows rows={5} />
      </div>
    );
  }
  if (isError || !data) {
    return (
      <div className="text-[13px] text-ink-soft">
        {title}
        {tr(
          'Impossible de calculer la priorité (SmartScore).',
          'Could not compute the priority (SmartScore).',
        )}{' '}
        <button
          type="button"
          onClick={() => void refetch()}
          className="font-medium text-accent-strong hover:underline"
        >
          {t('riskRegister.retry')}
        </button>
      </div>
    );
  }
  return (
    <div>
      <SmartRiskHeadline data={data} lang={lang} />
      <SmartRiskFactors data={data} lang={lang} to={TOP_FACTORS} />
      <MoreToggle
        controls={moreId}
        open={more}
        onToggle={() => setMore((o) => !o)}
        label={t(more ? 'riskRegister.drawer.smartLess' : 'riskRegister.drawer.smartMore', {
          count: data.factors.length,
        })}
      />
      <Collapse id={moreId} open={more} className="pt-3">
        <SmartRiskFactors data={data} lang={lang} from={TOP_FACTORS} />
        <div className="mt-4">
          <SmartRiskRadar data={data} lang={lang} />
        </div>
        <button
          onClick={() => navigate('/risks/weighting')}
          className="mt-4 w-full h-9 rounded-full flex items-center justify-center gap-2 text-[12.5px] font-medium transition hover:bg-hover"
          style={{ border: '1px solid var(--border-strong)', color: 'var(--fg-secondary)' }}
        >
          <SlidersHorizontal size={15} /> {tr('Configurer les pondérations', 'Configure weights')}
        </button>
        <p className="mt-3 text-[11px] text-ink-muted leading-snug">
          {tr(
            'Priorité multifactorielle, sur 100 : criticité métier, exposition Internet, vulnérabilités, maturité des contrôles, historique d’incidents, exploitabilité, valeur financière et menaces actives (CTI). Elle ordonne le traitement ; le score P×I×C, sur 30, reste la mesure du risque et ne change pas.',
            'Multifactor priority, out of 100: business criticality, internet exposure, vulnerabilities, control maturity, incident history, exploitability, financial value and active threats (CTI). It orders the treatment; the P×I×C score, out of 30, remains the risk measure and does not change.',
          )}
        </p>
      </Collapse>
    </div>
  );
}

/* ---------------- lifecycle ---------------- */
//
// There is no client-side copy of the state graph any more. This used to hold a
// `canTransition` that "mirrors the backend" — and mirrors drift: the button the
// UI offered and the transition the server would accept stopped agreeing, which
// is how a risk reached "traité" with open sub-actions. <LifecycleStepper>
// renders GET /risks/:id/transitions verbatim, blockers included.

/** State pill for the register row, from the single canonical lifecycle. */
export function PhasePill({ phase, lang }: { phase: RiskPhase; lang: LocaleCode }) {
  const closed = phase === 'closed';
  // The text step on the accent's own tint: --accent is the mark step and
  // measured 4.43:1 here on the azure variant (#793).
  const col = closed ? 'var(--fg-secondary)' : 'var(--accent-500)';
  const labels: Record<RiskPhase, [string, string]> = {
    identified: ['Identifié', 'Identified'],
    analyzed: ['Évalué', 'Assessed'],
    evaluated: ['Traitement planifié', 'Treatment planned'],
    treated: ['En traitement', 'In treatment'],
    monitored: ['Traité', 'Mitigated'],
    closed: ['Clôturé', 'Closed'],
  };
  return (
    <span
      className="inline-flex items-center gap-1.5 h-[22px] px-2.5 rounded-full text-[11.5px] font-medium"
      style={{ color: col, background: 'var(--accent-soft)' }}
    >
      <RouteIcon size={12} /> {labels[phase]?.[lang === 'fr' ? 0 : 1] ?? phase}
    </span>
  );
}

export function DrawerLifecycle({
  r,
  onOpenMitigations,
  onChanged,
  revealClosure,
  onRequestAcceptance,
}: {
  r: UiRisk;
  onOpenMitigations?: () => void;
  onChanged?: () => void;
  revealClosure?: number;
  onRequestAcceptance?: () => void;
}) {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  return (
    <div>
      <div className="text-[13px] text-ink-soft mb-4">
        {tr(
          'Le cycle de vie suit le plan de mitigation : une étape se débloque quand le travail correspondant est fait.',
          'The lifecycle follows the mitigation plan: a step unlocks once the matching work is done.',
        )}
      </div>
      <LifecycleStepper
        riskId={r.id}
        onOpenMitigations={onOpenMitigations}
        onChanged={onChanged}
        revealClosure={revealClosure}
        onRequestAcceptance={onRequestAcceptance}
      />
    </div>
  );
}

/* ---------------- financial (CRQ) ---------------- */
const FINANCIAL_FIELDS = [
  'sle_xaf',
  'aro',
  'downtime_hours',
  'hourly_downtime_cost_xaf',
  'data_loss_cost_xaf',
  'fines_xaf',
  'other_direct_cost_xaf',
  'remediation_cost_xaf',
] as const;
type FinancialField = (typeof FINANCIAL_FIELDS)[number];
/** Stored in XAF, typed and shown in the organisation's currency. */
const MONEY_FIELDS: ReadonlySet<FinancialField> = new Set(
  FINANCIAL_FIELDS.filter((k) => k.endsWith('_xaf')),
);
/** A cleared field is sent as 0, which the API reads as "no amount". */
const financialEditsSchema = z.partialRecord(
  z.enum(FINANCIAL_FIELDS),
  z.string().transform(Number).pipe(z.number().min(0)),
);

export function DrawerFinancial({ r, formOpen = false }: { r: UiRisk; formOpen?: boolean }) {
  // Without an amount the form is all there is to do here, so it starts open.
  const [editing, setEditing] = useState(formOpen || r.raw.ale_xaf == null);
  const formId = `risk-${r.id}-financial-form`;
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const updateRisk = useRiskStore((s) => s.updateRisk);
  const canUpdate = useAuthStore((s) => s.hasPermission('risks:update'));
  const qc = useQueryClient();
  const navigate = useNavigate();
  const raw = r.raw;
  // Live full assessment from the backend (SLE, downtime, worst/avg, ROSI).
  const finQ = useRiskFinancial(r.id);
  const fin = finQ.data;
  // No financial grant at all: the server's 402 is the upsell, not a failure.
  const refused = upgradeRequiredOf(finQ.error);
  const [methodology, setMethodology] = useState<Methodology | null>(null);

  // The organisation's currency and its dated rate come with the assessment;
  // the register's summary carries the same ones, for a plan the assessment
  // refuses.
  const register = useRegisterMoney();
  const rate = fin?.fx?.rate_xaf ?? register.rate;
  const code = fin?.fx?.currency ?? register.code;
  const currency = currencyLabel(code);
  const quantified = fin ? fin.quantified : raw.ale_xaf != null;

  // What the user has typed, in the display currency. A field left alone shows
  // the stored value and is not sent, so a rate change never rewrites it.
  const [edits, setEdits] = useState<Partial<Record<FinancialField, string>>>({});
  const [effEdit, setEffEdit] = useState<number | null>(null);
  const eff = effEdit ?? Number(raw.mitigation_effectiveness ?? 0);
  const [invalid, setInvalid] = useState(false);
  const [busy, setBusy] = useState(false);
  const fmt = useFormat();
  const { t, locale } = useI18n();

  const stored = (k: FinancialField): string => {
    const v = raw[k];
    // A stored zero is not a loss figure: it is how a cleared field is kept.
    if (v == null || v === 0) return '';
    if (!MONEY_FIELDS.has(k)) return String(v);
    return rate ? String(Math.round(toDisplay(v, rate) * 100) / 100) : '';
  };
  const has = (k: FinancialField) => (raw[k] ?? 0) > 0;
  const hasAmount =
    has('sle_xaf') ||
    has('fines_xaf') ||
    has('data_loss_cost_xaf') ||
    has('other_direct_cost_xaf') ||
    (has('downtime_hours') && has('hourly_downtime_cost_xaf'));
  const missing = hasAmount ? 'frequency' : has('aro') ? 'amount' : 'both';

  // Money goes through `Intl` in the reader's locale ("15 245 €", "FCFA").
  const fmtXAF = (v: number | null | undefined) =>
    v == null || !rate
      ? '—'
      : fmt.currency(Math.round(toDisplay(v, rate)), { currency: code, fractionDigits: 0 });
  // A presented amount, in the currency the backend presented it in.
  const fmtAmount = (a: Amount | undefined, xafFallback?: number | null) =>
    a
      ? fmt.currency(Math.round(a.value), { currency: a.currency, fractionDigits: 0 })
      : fmtXAF(xafFallback);
  const display = fin?.display;
  const fmtUSD = (v: number | null | undefined) =>
    v == null ? '—' : fmt.currency(v, { currency: 'USD', fractionDigits: 0 });
  const fmtPct = (ratio: number) => `${ratio >= 0 ? '+' : ''}${Math.round(ratio * 100)}%`;

  const save = async () => {
    const parsed = financialEditsSchema.safeParse(edits);
    setInvalid(!parsed.success);
    if (!parsed.success) return;
    const payload: Partial<Record<FinancialField | 'mitigation_effectiveness', number>> = {};
    for (const k of FINANCIAL_FIELDS) {
      const v = parsed.data[k];
      if (v === undefined || edits[k] === stored(k)) continue;
      if (MONEY_FIELDS.has(k)) {
        if (!rate) return;
        payload[k] = v * rate;
      } else payload[k] = v;
    }
    if (effEdit !== null) payload.mitigation_effectiveness = effEdit;
    if (Object.keys(payload).length === 0) return;
    setBusy(true);
    try {
      await updateRisk(r.id, payload);
      await Promise.all([
        qc.invalidateQueries({ queryKey: ['financial'] }),
        qc.invalidateQueries({ queryKey: ['risks'] }),
        qc.invalidateQueries({ queryKey: ['smart-score', 'risk', r.id] }),
      ]);
      setEdits({});
      setEffEdit(null);
      toast.success(tr('Exposition recalculée', 'Exposure recalculated'));
    } catch {
      toast.error(
        tr(
          'L’exposition n’a pas pu être recalculée. Réessayez.',
          'The exposure could not be recalculated. Try again.',
        ),
      );
    } finally {
      setBusy(false);
    }
  };

  const stat = (label: string, value: string, tone?: string) => (
    <div
      className="rounded-[10px] p-2.5"
      style={{ border: '1px solid var(--border)', background: 'var(--bg-hover)' }}
    >
      <div className="text-xs text-ink-muted">{label}</div>
      <div className="mono text-[14px] font-medium mt-0.5" style={{ color: tone ?? 'var(--ink)' }}>
        {value}
      </div>
    </div>
  );
  const field = (label: string, k: FinancialField, step?: string) => (
    <label className="block">
      <span className="text-xs font-medium text-ink-muted">{label}</span>
      <input
        value={edits[k] ?? stored(k)}
        onChange={(e) => setEdits((d) => ({ ...d, [k]: e.target.value }))}
        type="number"
        step={step ?? 'any'}
        min={0}
        disabled={MONEY_FIELDS.has(k) && !rate}
        data-testid={`fin-input-${k}`}
        className="mt-1.5 w-full rounded-[10px] px-3 py-2 text-[13px] text-ink outline-none disabled:opacity-60"
        style={{ background: 'var(--bg-secondary)', border: '1px solid var(--border)' }}
      />
    </label>
  );

  return (
    <div>
      <div className="text-[13px] text-ink-soft mb-4">
        {tr(
          'Quantification financière (FAIR/CRQ) : ALE (perte annuelle attendue) = SLE (perte par incident) × ARO (occurrences par an) ; ROSI (retour sur l’investissement de sécurité) = (ALE − ALE résiduel − remédiation) / remédiation.',
          'Financial quantification (FAIR/CRQ): ALE (annual loss expectancy) = SLE (single loss expectancy) × ARO (annual rate of occurrence); ROSI (return on security investment) = (ALE − residual ALE − remediation) / remediation.',
        )}
      </div>

      {/* Headline ALE, or what is missing to have one */}
      {quantified ? (
        <div className="grid grid-cols-2 gap-3 mb-3">
          <div
            className="rounded-[12px] p-4"
            style={{
              border: '1px solid color-mix(in srgb,var(--accent) 30%,transparent)',
              background: 'color-mix(in srgb,var(--accent) 6%,transparent)',
            }}
          >
            <div className="text-xs text-ink-muted">ALE ({currency})</div>
            <div
              className="tabular-nums text-[20px] font-medium text-ink mt-1"
              data-testid="fin-drawer-ale"
            >
              {fmtAmount(display?.ale, fin?.ale.xaf ?? raw.ale_xaf)}
            </div>
          </div>
          {code !== 'USD' && (
            <div
              className="rounded-[12px] p-4"
              style={{ border: '1px solid var(--border)', background: 'var(--bg-hover)' }}
            >
              <div className="text-xs text-ink-muted">ALE (USD)</div>
              <div className="tabular-nums text-[20px] font-medium text-ink mt-1">
                {fmtUSD(fin?.ale.usd ?? raw.ale_usd)}
              </div>
            </div>
          )}
        </div>
      ) : finQ.isLoading ? null : (
        <div
          className="rounded-[12px] p-4 mb-3"
          style={{ border: '1px dashed var(--border)', background: 'var(--bg-hover)' }}
          data-testid="fin-drawer-unquantified"
        >
          <div className="text-[15px] font-medium text-ink">{t('financial.notQuantified')}</div>
          <p className="m-0 mt-1 text-[12.5px] text-ink-soft">
            {t(`riskRegister.drawer.financialMissing.${missing}`)}
          </p>
        </div>
      )}

      {/* Full assessment breakdown */}
      {finQ.isLoading ? (
        <div className="mb-3" data-testid="fin-drawer-loading">
          <SkeletonRows rows={2} />
        </div>
      ) : refused ? (
        <div className="mb-3">
          <FeatureGate feature="financial_quantification" refusedPlan={refused.requiredPlan}>
            <SkeletonRows rows={2} />
          </FeatureGate>
        </div>
      ) : finQ.isError ? (
        <div className="mb-3">
          <ErrorState
            title={t('riskRegister.drawer.financialErrorTitle')}
            description={t('riskRegister.drawer.financialErrorBody')}
            onRetry={() => void finQ.refetch()}
            retryLabel={t('riskRegister.drawer.financialRetry')}
          />
        </div>
      ) : fin?.quantified ? (
        <>
          <div className="grid grid-cols-2 sm:grid-cols-3 gap-2 mb-3">
            {stat('SLE', fmtAmount(display?.sle, fin.sle.xaf))}
            {stat(
              t('riskRegister.drawer.financialFields.downtimeCost'),
              fmtXAF(fin.downtime_cost.xaf || null),
            )}
            {stat(
              t('riskRegister.drawer.financialFields.worstAle'),
              fmtAmount(display?.ale_worst, fin.ale_worst.xaf),
              'var(--critical)',
            )}
            {stat(t('riskRegister.drawer.financialFields.averageAle'), fmtXAF(fin.ale_average.xaf))}
            {stat(
              t('riskRegister.drawer.financialFields.residualAle'),
              fmtAmount(display?.ale_after, fin.ale_after.xaf),
              'var(--low)',
            )}
            {stat(
              'ROSI',
              fin.rosi_computable ? fmtPct(fin.rosi) : '—',
              fin.rosi_computable ? (fin.rosi >= 0 ? 'var(--low)' : 'var(--critical)') : undefined,
            )}
          </div>
          {fin.distribution ? (
            <div
              className="rounded-[10px] p-2.5 mb-3"
              style={{ border: '1px solid var(--border)' }}
              data-testid="fin-drawer-band"
            >
              <div className="flex items-center justify-between mb-1.5">
                <span className="text-xs text-ink-muted">
                  {t('riskRegister.drawer.financialBand')}
                </span>
                {fin.methodology && (
                  <button
                    type="button"
                    onClick={() => setMethodology(fin.methodology ?? null)}
                    className="text-[11.5px] underline decoration-dotted underline-offset-2 text-ink-soft hover:text-ink"
                  >
                    {t('riskRegister.drawer.financialMethodology')}
                  </button>
                )}
              </div>
              <div className="mono text-[13px] font-medium text-ink">
                {fmtAmount(fin.distribution.p10)} · {fmtAmount(fin.distribution.p50)} ·{' '}
                {fmtAmount(fin.distribution.p90)}
              </div>
              <div className="text-[11px] text-ink-muted mt-0.5">
                {t('riskRegister.drawer.financialBandLegend')}
              </div>
            </div>
          ) : (
            <div
              className="rounded-[10px] p-3 mb-3 text-[12px] text-ink-soft"
              style={{ border: '1px dashed var(--border)', background: 'var(--bg-hover)' }}
              data-testid="fin-drawer-band-locked"
            >
              <p className="m-0">{t('riskRegister.drawer.financialBandLocked')}</p>
              <button
                type="button"
                onClick={() => navigate('/settings?tab=billing')}
                className="mt-1.5 text-[12px] font-medium text-accent-strong hover:underline"
              >
                {t('riskRegister.drawer.financialBandUnlock', { plan: 'Pro' })}
              </button>
            </div>
          )}
        </>
      ) : null}
      {quantified && (
        <div className="text-[11.5px] text-ink-muted mb-4 grid gap-1">
          {fin && fin.sle_basis !== 'none' && (
            <span>
              {t('riskRegister.drawer.financialFields.sleBasis', {
                basis:
                  fin.sle_basis === 'explicit'
                    ? t('riskRegister.drawer.financialFields.basisExplicit')
                    : t('riskRegister.drawer.financialFields.basisComposed'),
              })}
            </span>
          )}
          {fin?.fx && currency !== 'FCFA' && (
            <span data-testid="fin-drawer-rate">{rateLine(t, locale, fin.fx)}</span>
          )}
        </div>
      )}

      {canUpdate && (
        <>
          <MoreToggle
            controls={formId}
            open={editing}
            onToggle={() => setEditing((o) => !o)}
            label={t('riskRegister.drawer.financialEdit')}
          />
          <Collapse id={formId} open={editing} className="pt-2">
            <div
              className="rounded-[12px] p-3.5"
              style={{ border: '1px solid var(--border)', background: 'var(--bg-hover)' }}
            >
              <div className="text-xs font-medium text-ink-muted mb-2">
                {t('riskRegister.drawer.financialFields.losses')}
              </div>
              {!rate && !finQ.isLoading && (
                <p className="m-0 mb-2 text-[11.5px] text-warning-text">
                  {t('riskRegister.drawer.financialNoRate')}
                </p>
              )}
              <div className="grid grid-cols-2 gap-3 mb-3">
                {field(t('riskRegister.drawer.financialFields.sle', { currency }), 'sle_xaf')}
                {field(t('riskRegister.drawer.financialFields.aro'), 'aro')}
                {field(t('riskRegister.drawer.financialFields.downtimeHours'), 'downtime_hours')}
                {field(
                  t('riskRegister.drawer.financialFields.hourlyCost', { currency }),
                  'hourly_downtime_cost_xaf',
                )}
                {field(
                  t('riskRegister.drawer.financialFields.dataLoss', { currency }),
                  'data_loss_cost_xaf',
                )}
                {field(t('riskRegister.drawer.financialFields.fines', { currency }), 'fines_xaf')}
                {field(
                  t('riskRegister.drawer.financialFields.otherCost', { currency }),
                  'other_direct_cost_xaf',
                )}
              </div>
              <div className="text-xs font-medium text-ink-muted mb-2">
                {t('riskRegister.drawer.financialFields.remediation')}
              </div>
              <div className="grid grid-cols-2 gap-3 mb-3 items-end">
                {field(
                  t('riskRegister.drawer.financialFields.remediationCost', { currency }),
                  'remediation_cost_xaf',
                )}
                <label className="block">
                  <span className="flex items-center justify-between text-xs font-medium text-ink-muted">
                    {t('riskRegister.drawer.financialFields.effectiveness')}
                    <span className="mono text-ink">{Math.round(eff * 100)}%</span>
                  </span>
                  <input
                    value={eff}
                    onChange={(e) => setEffEdit(Number(e.target.value))}
                    type="range"
                    min={0}
                    max={1}
                    step={0.05}
                    className="mt-3 w-full accent-(--accent)"
                  />
                </label>
              </div>
              {invalid && (
                <p role="alert" className="m-0 mb-2 text-[12px] text-danger-text">
                  {t('riskRegister.drawer.financialInvalid')}
                </p>
              )}
              <button
                disabled={busy}
                onClick={save}
                className="w-full h-10 rounded-full flex items-center justify-center gap-2 text-[13px] font-medium text-fg-on-solid disabled:opacity-60"
                style={{ background: 'var(--accent-solid)', color: 'var(--fg-on-solid)' }}
              >
                <Calculator size={16} /> {t('riskRegister.drawer.financialFields.recalculate')}
              </button>
              <div className="text-[11px] text-ink-muted mt-2">
                {t('riskRegister.drawer.financialPrecedence')}
              </div>
            </div>
          </Collapse>
        </>
      )}
      {methodology && <MethodologyModal m={methodology} onClose={() => setMethodology(null)} />}
    </div>
  );
}
