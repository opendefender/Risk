// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The risk drawer on the October 2026 redesign (#913): 560 px, a header with
// id · category, copy-link and close, the title, band and status pills, then five
// tabs that all fit (#1967), one per question: Aperçu (how bad, whose), Traitement
// (what is being done), Score (where the figure comes from), Contexte (what it is
// tied to), Historique (who changed what). Each tab but the first and the last is
// a stack of sections, and a deep link may name one.
//
// Aperçu edits in place and saves as you go: P and I through the 5-level
// pickers (level k writes the midpoint of its bucket), status and owner through
// listboxes. The three figures are labelled for what they are — inherent score,
// inherent ALE, residual score — in the one display format of the register.
// "Accepter le risque" and "Clore le risque" go through the lifecycle
// transitions endpoint, so they are enabled only when the server offers them.

import { useRef, useState, type ReactNode } from 'react';
import { createPortal } from 'react-dom';
import { Link } from 'react-router';
import { toast } from 'sonner';
import { Database, Download, Link2, Pencil, Plus, X } from 'lucide-react';
import { apiErrorMessage } from '../../lib/apiError';
import { useI18n } from '../../hooks/useI18n';
import { useAuthStore } from '../../hooks/useAuthStore';
import { useRiskStore } from '../../hooks/useRiskStore';
import { formatDate } from '../../i18n/format';
import {
  Badge,
  Button,
  Listbox,
  TabPanel,
  Tabs,
  severityIntent,
  useDismissableLayer,
  type ListboxOption,
  type TabItem,
  type MatrixBucket,
  useExitGhost,
} from '../../shared/ds';
import { bandTextColor } from '../../services/scoreService';
import { ownershipPatch, type Assignee } from '../../services/ownershipService';
import { millions } from '../financial/money';
import { UserAvatar } from '../../shared/UserAvatar';
import { memberName } from './riskMembers';
import { TabLabel } from './RegisterToolbar';
import { AcceptRiskDialog } from './AcceptRisk';
import { useRiskAcceptance } from './useAcceptance';
import { LevelPicker } from './LevelPicker';
import {
  DrawerAI,
  DrawerCTI,
  DrawerControls,
  DrawerFinancial,
  DrawerLifecycle,
  DrawerOwnership,
  DrawerScore,
  DrawerSmart,
  DrawerTimeline,
} from './RiskDrawerSections';
import { LinkedIncidents } from '../incidents/LinkedIncidents';
import { DrawerSectionBlock } from './DrawerSectionBlock';
import { useSectionInView } from './useSectionInView';
import {
  DRAWER_TABS,
  drawerSectionId,
  type DrawerSection,
  type DrawerTab,
  type DrawerTarget,
} from './riskDrawerTarget';
import { formatImpact, formatProbability, formatScoreOf30 } from './riskFormat';
import {
  LEVELS,
  impactForLevel,
  impactLevel,
  probabilityForLevel,
  probabilityLevel,
} from './riskLevels';
import type { UiRisk } from './riskMap';
import {
  registerStatusIntent,
  reviewState,
  RISK_STATUSES,
  type RiskStatusValue,
} from './riskViews';
import type { RegisterMoney } from './useRiskRegisterData';
import { useRiskTransitions, useTransitionRisk, type RiskState } from './useLifecycle';

/** The statuses a person may pick; "closed" goes through the lifecycle. */
const PICKABLE: readonly RiskStatusValue[] = ['open', 'in_progress', 'mitigated', 'accepted'];
const NO_OWNER = 'none';

interface RiskDrawerProps {
  r: UiRisk;
  /** The tab, and maybe the section, the drawer opens on (a deep link names one). */
  initialTarget: DrawerTarget;
  members: readonly Assignee[];
  money: RegisterMoney;
  onClose: () => void;
  onEdit: () => void;
  onExport: () => void;
  onCreateMiti: () => void;
  /** A write the list does not mirror (a transition): reload list and counts. */
  onChanged: () => void;
}

export function RiskDrawer({
  r,
  initialTarget,
  members,
  money,
  onClose,
  onEdit,
  onExport,
  onCreateMiti,
  onChanged,
}: RiskDrawerProps) {
  const { t, locale } = useI18n();
  const canUpdate = useAuthStore((s) => s.hasPermission('risks:update'));
  const [tab, setTab] = useState<DrawerTab>(initialTarget.tab);
  const [accepting, setAccepting] = useState(false);
  const [revealClosure, setRevealClosure] = useState(0);
  const panelRef = useRef<HTMLDivElement>(null);
  // Escape closes, focus moves in on open and back to the row on close, and Tab
  // stays inside, as for every shared overlay.
  useDismissableLayer(panelRef, { open: true, onClose });
  const rootRef = useRef<HTMLDivElement>(null);
  useExitGhost(rootRef, true);

  const mitiCount = r.raw.mitigations_count ?? r.raw.mitigations?.length ?? 0;
  const tabsId = `risk-drawer-${r.id}`;
  const tabItems: TabItem<DrawerTab>[] = DRAWER_TABS.map((id) => ({
    id,
    label:
      id === 'treatment' ? (
        <TabLabel text={t(`riskRegister.drawer.tab.${id}`)} count={mitiCount} />
      ) : (
        t(`riskRegister.drawer.tab.${id}`)
      ),
    testId: `risk-tab-${id}`,
  }));
  const contentRef = useRef<HTMLDivElement>(null);
  const [target, setTarget] = useState(() =>
    initialTarget.section ? { id: drawerSectionId(r.id, initialTarget.section) } : null,
  );
  useSectionInView(contentRef, target);
  const changeTab = (next: DrawerTab) => {
    setTarget(null);
    setTab(next);
  };
  const goToMitigations = () => {
    const id = drawerSectionId(r.id, 'miti');
    setTarget({ id });
    document.getElementById(id)?.focus({ preventScroll: true });
  };

  const section = (id: DrawerSection, children: ReactNode, ownHeading = false) => (
    <DrawerSectionBlock
      riskId={r.id}
      section={id}
      label={t(`riskRegister.drawer.section.${id}`)}
      ownHeading={ownHeading}
    >
      {children}
    </DrawerSectionBlock>
  );

  const copyLink = async () => {
    const url = `${window.location.origin}/risks?focus=${encodeURIComponent(r.id)}`;
    try {
      await navigator.clipboard.writeText(url);
      toast.success(t('riskRegister.drawer.linkCopied'));
    } catch {
      toast.error(t('riskRegister.drawer.linkCopyFailed'));
    }
  };

  const iconBtn = 'size-[30px] rounded-full inline-flex items-center justify-center text-ink-muted';

  // Portalled to document.body: the page frame carries a transform (animation
  // fill-mode), and a transformed ancestor would become the containing block of
  // this `position: fixed` panel and anchor it to the page instead of the screen.
  return createPortal(
    <div
      ref={rootRef}
      data-state="open"
      className="or-scrim fixed inset-0 z-70 flex justify-end"
      style={{
        background: 'var(--surface-overlay)',
        animation: 'or-fadein var(--motion-enter)',
      }}
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div
        ref={panelRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby="risk-drawer-title"
        tabIndex={-1}
        data-testid="risk-drawer"
        data-state="open"
        className="or-drawer-panel h-full flex flex-col bg-surface-1 border-l border-border-default outline-none"
        style={{
          width: 'min(100vw, 560px)',
          boxShadow: 'var(--shadow-lg)',
          animation: 'or-slidein var(--motion-panel)',
        }}
      >
        <div className="px-5 pt-[18px] shrink-0">
          <div className="flex items-center gap-2">
            <span className="mono text-[12px] text-ink-muted">{r.id.slice(0, 8)}</span>
            {r.categoryName && (
              <>
                <span aria-hidden="true" className="text-ink-muted">
                  ·
                </span>
                <span className="text-[12px] text-ink-muted truncate">{r.categoryName}</span>
              </>
            )}
            <span className="flex-1" />
            {canUpdate && (
              <button
                type="button"
                onClick={onEdit}
                aria-label={t('riskRegister.drawer.edit')}
                title={t('riskRegister.drawer.edit')}
                className={`${iconBtn} hover:bg-surface-3 hover:text-ink`}
              >
                <Pencil size={15} aria-hidden="true" />
              </button>
            )}
            <button
              type="button"
              onClick={onExport}
              aria-label={t('riskRegister.drawer.export')}
              title={t('riskRegister.drawer.export')}
              className={`${iconBtn} hover:bg-surface-3 hover:text-ink`}
            >
              <Download size={15} aria-hidden="true" />
            </button>
            <button
              type="button"
              onClick={() => void copyLink()}
              aria-label={t('riskRegister.drawer.copyLink')}
              title={t('riskRegister.drawer.copyLink')}
              className={`${iconBtn} hover:bg-surface-3 hover:text-ink`}
            >
              <Link2 size={15} aria-hidden="true" />
            </button>
            <button
              type="button"
              onClick={onClose}
              aria-label={t('riskRegister.drawer.close')}
              title={t('riskRegister.drawer.closeHint')}
              className={`${iconBtn} hover:bg-surface-3 hover:text-ink`}
            >
              <X size={17} aria-hidden="true" />
            </button>
          </div>
          <h2
            id="risk-drawer-title"
            className="disp m-0 mt-2 mb-2.5 text-[21px] font-medium leading-tight tracking-[-0.01em] text-ink"
          >
            {r.name}
          </h2>
          <div className="flex gap-1.5 flex-wrap">
            <Badge intent={r.bandKnown ? (severityIntent[r.crit] ?? 'neutral') : 'neutral'} dot>
              {r.bandKnown ? t(`risks.band.${r.crit}`) : t('risks.band.unknown')}
            </Badge>
            {/* Named and scaled (#1664), so it is not read against the 0–100
                SmartScore of the Priority tab or the organisation exposure. */}
            <Badge intent="neutral">
              <span data-testid="risk-drawer-score">
                {t('risks.scoreName')}{' '}
                <span className="mono">{formatScoreOf30(locale, r.score)}</span>
              </span>
            </Badge>
            <Badge intent={registerStatusIntent[r.statusValue] ?? 'neutral'}>
              {t(`riskRegister.status.${r.statusValue}`)}
            </Badge>
          </div>
          {/* All five fit the 560 px panel, and a 360 px phone with the tighter
              padding. Larger text still scrolls inside the strip. */}
          <Tabs<DrawerTab>
            id={tabsId}
            label={t('riskRegister.drawer.sections')}
            className="mt-4 justify-between gap-0 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden max-sm:[&_[role=tab]]:px-0.5 max-sm:[&_[role=tab]]:gap-1 max-sm:[&_[role=tab]]:text-[13px]"
            value={tab}
            onChange={changeTab}
            items={tabItems}
          />
        </div>

        <TabPanel
          // One scroller per tab, so a tab never opens at the last one's position.
          key={tab}
          tabsId={tabsId}
          id={tab}
          active
          className="flex-1 min-h-0 overflow-y-auto"
        >
          <div ref={contentRef}>
            {tab === 'overview' && (
              <Overview r={r} members={members} money={money} onChanged={onChanged} />
            )}
            {tab === 'treatment' && (
              <>
                {section(
                  'lifecycle',
                  <DrawerLifecycle
                    r={r}
                    onOpenMitigations={goToMitigations}
                    onChanged={onChanged}
                    revealClosure={revealClosure}
                    onRequestAcceptance={() => setAccepting(true)}
                  />,
                )}
                {section('miti', <Mitigations r={r} onCreateMiti={onCreateMiti} />)}
                {section('ai', <DrawerAI r={r} />, true)}
              </>
            )}
            {tab === 'score' && (
              <>
                {section('score', <DrawerScore r={r} />, true)}
                {section('smart', <DrawerSmart r={r} />, true)}
                {section(
                  'financial',
                  <DrawerFinancial r={r} formOpen={initialTarget.section === 'financial'} />,
                )}
              </>
            )}
            {tab === 'context' && (
              <>
                {section('ownership', <DrawerOwnership r={r} />)}
                {section('assets', <Assets r={r} />)}
                {section('controls', <DrawerControls r={r} />)}
                {/* #1933: the incidents in which this risk materialised. */}
                {section('incidents', <LinkedIncidents filter={{ risk_id: r.id }} />)}
                {section('cti', <DrawerCTI r={r} />)}
              </>
            )}
            {tab === 'history' && <DrawerTimeline r={r} />}
          </div>
        </TabPanel>

        <Footer
          r={r}
          onChanged={onChanged}
          onClose={onClose}
          onOpenLifecycle={() => {
            changeTab('treatment');
            setRevealClosure((n) => n + 1);
          }}
          onAccept={() => setAccepting(true)}
          onSeeAcceptance={() => {
            changeTab('treatment');
            setTarget({ id: drawerSectionId(r.id, 'lifecycle') });
          }}
        />
        <AcceptRiskDialog
          riskId={r.id}
          riskName={r.name}
          open={accepting}
          onClose={() => setAccepting(false)}
        />
      </div>
    </div>,
    document.body,
  );
}

/* ------------------------------------------------------------------ footer */

function Footer({
  r,
  onChanged,
  onClose,
  onOpenLifecycle,
  onAccept,
  onSeeAcceptance,
}: {
  r: UiRisk;
  onChanged: () => void;
  onClose: () => void;
  onOpenLifecycle: () => void;
  onAccept: () => void;
  onSeeAcceptance: () => void;
}) {
  const { t } = useI18n();
  const canUpdate = useAuthStore((s) => s.hasPermission('risks:update'));
  const transitions = useRiskTransitions(r.id);
  const transition = useTransitionRisk(r.id);
  const [pending, setPending] = useState<RiskState | null>(null);

  const option = (to: RiskState) => transitions.data?.options.find((o) => o.to === to);
  const accept = option('residual_accepted');
  const close = option('closed');

  // Accepting takes an approval: the button asks for it, or shows the request.
  const needsApproval = accept?.allowed === false && accept.guard === 'governance_approval';
  const acceptance = useRiskAcceptance(r.id, canUpdate && needsApproval);
  const requested = needsApproval && Boolean(acceptance.data?.pending);

  if (!canUpdate) return null;

  const run = async (to: RiskState, doneKey: string, closeAfter: boolean) => {
    setPending(to);
    try {
      await transition.mutateAsync({ to });
      toast.success(t(doneKey));
      onChanged();
      if (closeAfter) onClose();
    } catch (err) {
      // The server's refusal is the explanation; a generic message would drop it.
      const message = (err as { response?: { data?: { error?: string } } })?.response?.data?.error;
      toast.error(message ?? t('riskRegister.drawer.transitionRefused'));
    } finally {
      setPending(null);
    }
  };

  const reasonOf = (o: ReturnType<typeof option>): string | undefined => {
    if (transitions.isError) return t('riskRegister.drawer.transitionsError');
    if (!o) return transitions.isLoading ? undefined : t('riskRegister.drawer.transitionNone');
    return o.allowed ? undefined : o.reason || t('riskRegister.drawer.transitionBlocked');
  };

  const current = transitions.data;
  const acceptReason = needsApproval
    ? undefined
    : current && !accept
      ? current.current === 'residual_accepted'
        ? t('riskAcceptance.already')
        : t('riskAcceptance.onlyInTreatment', { state: current.current_label })
      : reasonOf(accept);
  const closeReason = reasonOf(close);
  const busy = pending !== null;
  // Closing takes a reason and two people: the lifecycle section holds the request.
  const needsAgreement = close?.allowed === false && close.guard === 'closure_agreement';

  return (
    <div className="shrink-0 flex flex-wrap items-center gap-2 px-5 py-3.5 border-t border-border-subtle">
      <span title={acceptReason}>
        <Button
          variant="secondary"
          disabled={!(accept?.allowed || needsApproval) || busy}
          loading={pending === 'residual_accepted'}
          onClick={() =>
            requested
              ? onSeeAcceptance()
              : needsApproval
                ? onAccept()
                : void run('residual_accepted', 'riskAcceptance.accepted', false)
          }
          data-testid="risk-accept"
        >
          {t(requested ? 'riskAcceptance.viewRequest' : 'riskAcceptance.request')}
        </Button>
      </span>
      {transitions.isError && (
        <button
          type="button"
          onClick={() => void transitions.refetch()}
          className="text-[12px] font-medium text-accent-strong hover:underline"
        >
          {t('riskRegister.retry')}
        </button>
      )}
      <span className="flex-1" />
      <span title={closeReason}>
        <Button
          variant="primary"
          disabled={!(close?.allowed || needsAgreement) || busy}
          loading={pending === 'closed'}
          onClick={() =>
            needsAgreement
              ? onOpenLifecycle()
              : void run('closed', 'riskRegister.drawer.closed', true)
          }
          data-testid="risk-close"
        >
          {t(needsAgreement ? 'riskClosure.open' : 'riskRegister.drawer.closeRisk')}
        </Button>
      </span>
      {(acceptReason || closeReason) && (
        <p
          className="basis-full m-0 text-[11.5px] text-ink-muted"
          data-testid="risk-transition-hint"
        >
          {acceptReason && closeReason && acceptReason !== closeReason
            ? `${t('riskAcceptance.request')} : ${acceptReason} · ${t('riskRegister.drawer.closeRisk')} : ${closeReason}`
            : (acceptReason ?? closeReason)}
        </p>
      )}
    </div>
  );
}

/* ---------------------------------------------------------------- overview */

const sectionLabel = 'text-[12px] font-medium text-ink-soft';

function Overview({
  r,
  members,
  money,
  onChanged,
}: {
  r: UiRisk;
  members: readonly Assignee[];
  money: RegisterMoney;
  onChanged: () => void;
}) {
  const { t, locale } = useI18n();
  const canUpdate = useAuthStore((s) => s.hasPermission('risks:update'));
  const updateRisk = useRiskStore((s) => s.updateRisk);
  const [saving, setSaving] = useState<'p' | 'i' | 'status' | 'owner' | null>(null);
  // The review is judged against the moment the drawer opened.
  const [now] = useState(() => new Date());

  const pNames = LEVELS.map((k) => t(`risks.level.probability.${k}`));
  const iNames = LEVELS.map((k) => t(`risks.level.impact.${k}`));

  const write = async (
    field: NonNullable<typeof saving>,
    patch: Record<string, string | number | null>,
    okMessage: string,
  ) => {
    setSaving(field);
    try {
      await updateRisk(r.id, patch);
      toast.success(okMessage);
      // The PATCH answer carries neither the trend nor the ALE: re-read the page.
      onChanged();
    } catch (err) {
      // A refused status says what is missing (#1965).
      const refusal = field === 'status' ? apiErrorMessage(err) : '';
      toast.error(refusal || t('riskRegister.drawer.saveFailed'));
    } finally {
      setSaving(null);
    }
  };

  const statusOptions: ListboxOption[] = RISK_STATUSES.map((s) => ({
    value: s,
    label: t(`riskRegister.status.${s}`),
    disabled: !PICKABLE.includes(s),
  }));
  const ownerOptions: ListboxOption[] = [
    { value: NO_OWNER, label: t('riskRegister.drawer.unassigned') },
    ...members.map((m) => ({
      value: m.user_id,
      label: memberName(m),
      leading: (
        <UserAvatar userId={m.user_id} name={memberName(m)} hasAvatar={m.has_avatar} size={20} />
      ),
    })),
  ];

  const review = reviewState(r.nextReviewAt, r.statusValue, now);
  const reviewText =
    review.kind === 'closed'
      ? t('riskRegister.review.closed')
      : review.kind === 'none' || !r.nextReviewAt
        ? t('riskRegister.review.none')
        : formatDate(locale, r.nextReviewAt, { day: 'numeric', month: 'short', year: 'numeric' });
  const reviewTone =
    review.kind === 'overdue'
      ? 'text-danger-text'
      : review.kind === 'soon'
        ? 'text-warning-text'
        : 'text-ink';

  // The figure big, its unit small beside it: a long unit never truncates the number.
  const ale = !money.entitled ? (
    '—'
  ) : r.ale !== null ? (
    <>
      {millions(money.toDisplay(r.ale), locale)}
      <span className="text-[11px] font-medium text-ink-muted"> M {money.currency}</span>
    </>
  ) : (
    <span className="text-[14px] text-ink-muted">{t('financial.exposureNotQuantified')}</span>
  );

  const figure = (label: string, value: ReactNode, tone?: string, hint?: string) => (
    <div className="px-3.5 py-3 min-w-0" title={hint}>
      <div className="text-xs font-medium text-ink-muted">{label}</div>
      <div
        className="tabular-nums mt-1 flex flex-wrap items-baseline gap-x-1 text-[22px] font-medium leading-tight"
        style={tone ? { color: tone } : undefined}
      >
        {value}
      </div>
    </div>
  );

  return (
    <div className="px-5 py-[18px]" data-testid="risk-overview">
      <div className="grid grid-cols-2 gap-3 mb-4">
        <LevelPicker
          label={t('riskRegister.drawer.probability')}
          level={probabilityLevel(r.prob)}
          levelNames={pNames}
          exact={formatProbability(locale, r.prob)}
          disabled={!canUpdate || saving !== null}
          testId="risk-pick-p"
          onPick={(k: MatrixBucket) =>
            void write(
              'p',
              { probability: probabilityForLevel(k) },
              t('riskRegister.drawer.levelSet', {
                field: t('riskRegister.drawer.probability'),
                level: k,
              }),
            )
          }
        />
        <LevelPicker
          label={t('riskRegister.drawer.impact')}
          level={impactLevel(r.impact)}
          levelNames={iNames}
          exact={formatImpact(locale, r.impact)}
          disabled={!canUpdate || saving !== null}
          testId="risk-pick-i"
          onPick={(k: MatrixBucket) =>
            void write(
              'i',
              { impact: impactForLevel(k) },
              t('riskRegister.drawer.levelSet', {
                field: t('riskRegister.drawer.impact'),
                level: k,
              }),
            )
          }
        />
      </div>

      <div
        className="grid grid-cols-3 border border-border-subtle rounded-xl mb-[18px] divide-x divide-border-subtle"
        data-testid="risk-figures"
      >
        {figure(
          t('riskRegister.drawer.inherentScore'),
          formatScoreOf30(locale, r.score),
          r.bandKnown ? bandTextColor(r.crit) : undefined,
        )}
        {figure(
          t('riskRegister.drawer.inherentAle'),
          ale,
          undefined,
          money.entitled ? undefined : t('riskRegister.ale.locked'),
        )}
        {figure(t('riskRegister.drawer.residualScore'), formatScoreOf30(locale, r.residual))}
      </div>

      <div className="grid grid-cols-2 gap-3 mb-[18px]">
        <label className="grid gap-1.5 min-w-0">
          <span className={sectionLabel}>{t('riskRegister.drawer.status')}</span>
          <Listbox
            size="sm"
            value={r.statusValue}
            options={statusOptions}
            disabled={!canUpdate || saving !== null}
            onChange={(v) =>
              void write(
                'status',
                { status: v },
                t('riskRegister.drawer.statusSet', { status: t(`riskRegister.status.${v}`) }),
              )
            }
            data-testid="risk-drawer-status"
          />
        </label>
        <label className="grid gap-1.5 min-w-0">
          <span className={sectionLabel}>{t('riskRegister.drawer.owner')}</span>
          <Listbox
            size="sm"
            value={r.ownerId ?? NO_OWNER}
            options={ownerOptions}
            disabled={!canUpdate || saving !== null}
            onChange={(v) =>
              void write(
                'owner',
                ownershipPatch({ owner: v === NO_OWNER ? null : v }),
                t('riskRegister.drawer.ownerSet'),
              )
            }
            data-testid="risk-drawer-owner"
          />
        </label>
      </div>

      <div className={`${sectionLabel} mb-1.5`}>{t('riskRegister.drawer.scenario')}</div>
      <p className="m-0 mb-[18px] text-[13.5px] leading-relaxed text-ink">
        {r.desc && r.desc !== '—' ? r.desc : t('riskRegister.drawer.noScenario')}
      </p>

      <div className="flex justify-between text-[12.5px] pt-3.5 border-t border-border-subtle">
        <span className="text-ink-soft">{t('riskRegister.drawer.nextReview')}</span>
        <span className={`font-medium ${reviewTone}`} data-testid="risk-next-review">
          {reviewText}
        </span>
      </div>
    </div>
  );
}

/* ------------------------------------------------------------------ assets */

function Assets({ r }: { r: UiRisk }) {
  const { t } = useI18n();
  const fact = (label: string, value: string) => (
    <div className="min-w-0">
      <div className={`${sectionLabel} mb-1`}>{label}</div>
      <div className="text-[13px] text-ink break-words">{value}</div>
    </div>
  );
  return (
    <>
      <div className="flex gap-1.5 flex-wrap">
        {r.assetRefs.length === 0 ? (
          <span className="text-[12.5px] text-ink-muted">{t('riskRegister.drawer.noAssets')}</span>
        ) : (
          r.assetRefs.map((a) => (
            <Link
              key={a.id}
              to={`/assets?focus=${encodeURIComponent(a.id)}`}
              className="inline-flex items-center gap-1.5 min-h-[26px] px-2.5 rounded-lg border border-border-default bg-surface-2 text-[12.5px] text-ink hover:border-border-strong"
            >
              <Database size={13} aria-hidden="true" className="text-ink-muted" />
              {a.name}
            </Link>
          ))
        )}
      </div>
      <div className="grid grid-cols-2 gap-3 mt-4">
        {fact(t('riskRegister.drawer.tags'), r.tags.length ? r.tags.join(', ') : '—')}
        {fact(t('riskRegister.drawer.modified'), r.mod)}
      </div>
    </>
  );
}

/* ------------------------------------------------------------- mitigations */

function Mitigations({ r, onCreateMiti }: { r: UiRisk; onCreateMiti: () => void }) {
  const { t } = useI18n();
  // The permission the server route asks for, not the one to edit the risk.
  const canCreate = useAuthStore((s) => s.hasPermission('mitigations:create'));
  const linked = r.raw.mitigations ?? [];

  const statusLabel = (status: string): string => {
    switch ((status ?? '').toLowerCase()) {
      case 'done':
        return t('riskRegister.drawer.miti.done');
      case 'in_progress':
        return t('riskRegister.drawer.miti.inProgress');
      case 'planned':
        return t('riskRegister.drawer.miti.planned');
      case 'cancelled':
        return t('mitigationCancel.cancelled');
      default:
        return status;
    }
  };

  return (
    <div data-testid="risk-mitigations">
      {linked.length === 0 ? (
        <div className="mb-2.5 p-6 text-center border border-dashed border-border-default rounded-xl text-[13px] text-ink-muted">
          {t('riskRegister.drawer.miti.empty')}
        </div>
      ) : (
        linked.map((m) => (
          <Link
            key={m.id}
            to={`/risks/mitigations?risk_id=${encodeURIComponent(r.id)}`}
            className="block p-3.5 border border-border-subtle rounded-xl mb-2.5 hover:border-border-strong"
          >
            <div className="flex justify-between gap-2.5">
              <span className="text-[13.5px] font-medium text-ink">{m.title}</span>
              <span className="mono text-[12px] text-ink-muted shrink-0">{m.id.slice(0, 8)}</span>
            </div>
            <div className="flex items-center gap-2.5 mt-2.5">
              <span
                className="flex-1 h-1.5 rounded-md overflow-hidden"
                style={{ background: 'var(--chart-track)' }}
                role="progressbar"
                aria-valuemin={0}
                aria-valuemax={100}
                aria-valuenow={m.progress ?? 0}
                aria-label={m.title}
              >
                <span
                  className="block h-full bg-accent"
                  style={{ width: `${Math.min(100, Math.max(0, m.progress ?? 0))}%` }}
                />
              </span>
              <span className="mono text-[12px] text-ink">{m.progress ?? 0} %</span>
            </div>
            <div className="text-[12px] text-ink-muted mt-2">{statusLabel(m.status)}</div>
          </Link>
        ))
      )}
      {canCreate && (
        <Button variant="secondary" icon={Plus} onClick={onCreateMiti} data-testid="risk-add-miti">
          {t('riskRegister.drawer.miti.add')}
        </Button>
      )}
    </div>
  );
}

/* ------------------------------------------------- loading / error of a deep link */

/**
 * The drawer's own loading and error states: a deep link to a risk that is not
 * on the loaded page fetches it, and the panel shows that is happening (or that
 * it failed, with the way out) instead of nothing.
 */
export function DrawerStatus({
  error,
  onRetry,
  onClose,
}: {
  error: boolean;
  onRetry: () => void;
  onClose: () => void;
}) {
  const { t } = useI18n();
  const panelRef = useRef<HTMLDivElement>(null);
  useDismissableLayer(panelRef, { open: true, onClose });
  return createPortal(
    <div
      className="fixed inset-0 z-70 flex justify-end"
      style={{ background: 'var(--surface-overlay)' }}
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div
        ref={panelRef}
        role="dialog"
        aria-modal="true"
        aria-label={t('riskRegister.drawer.sections')}
        aria-busy={!error}
        tabIndex={-1}
        data-testid="risk-drawer-status"
        className="h-full flex flex-col bg-surface-1 border-l border-border-default outline-none"
        style={{ width: 'min(100vw, 560px)', boxShadow: 'var(--shadow-lg)' }}
      >
        <div className="flex justify-end px-5 pt-[18px]">
          <button
            type="button"
            onClick={onClose}
            aria-label={t('riskRegister.drawer.close')}
            className="size-[30px] rounded-full inline-flex items-center justify-center text-ink-muted hover:bg-surface-3 hover:text-ink"
          >
            <X size={17} aria-hidden="true" />
          </button>
        </div>
        {error ? (
          <div className="px-5 py-8 text-center">
            <p className="m-0 text-[14px] font-medium text-ink">
              {t('riskRegister.drawer.loadFailedTitle')}
            </p>
            <p className="m-0 mt-1 mb-4 text-[13px] text-ink-muted">
              {t('riskRegister.drawer.loadFailedBody')}
            </p>
            <Button variant="secondary" onClick={onRetry}>
              {t('riskRegister.retry')}
            </Button>
          </div>
        ) : (
          <div className="px-5 py-4 grid gap-3" aria-hidden="true">
            <span className="or-skeleton h-3 w-24 rounded-md" />
            <span className="or-skeleton h-7 w-3/4 rounded-md" />
            <span className="or-skeleton h-5 w-40 rounded-md" />
            <span className="or-skeleton h-32 w-full rounded-xl" />
          </div>
        )}
      </div>
    </div>,
    document.body,
  );
}
