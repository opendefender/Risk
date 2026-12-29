// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The get-started row of the dashboard queue (#1333).
//
// THIS COMPONENT HAS NO ACTIVATION LOGIC. It renders what GET /activation/state
// returns — labels, hints, completion, deep links — and reports celebrations
// back. It does not count risks, does not read localStorage, and does not decide
// what "done" means.
//
// That is the whole fix. The previous version derived steps from client-side
// counts and persisted flags in localStorage, which produced: a checklist that
// never ticked (flag written on one device, read on another), confetti on
// re-render (the "is it done?" heuristic re-ran), and two rows struck through
// after a single import (two steps read the same count).

import { useId, useState } from 'react';
import { useNavigate } from 'react-router';
import { Check, ChevronDown, LifeBuoy, X } from 'lucide-react';

import { useUIStore } from '../../store/uiStore';
import { useI18n } from '../../hooks/useI18n';
import { i18n, type ActivationState, type ActivationStep } from '../../services/activationService';
import { nextActionableStep } from './useActivation';
import { Button } from '../../shared/ds';
import { QueueRow } from '../dashboard/console/QueueRow';
import type { LocaleCode } from '../../i18n/locales';

export function OnboardingQueueRow({ state }: { state: ActivationState }) {
  const navigate = useNavigate();
  const { t, locale } = useI18n();
  const setHidden = useUIStore((s) => s.setChecklistHidden);
  // #1848: folded unless asked for, and not persisted, so the figures stay on
  // the first screen on every visit.
  const [expanded, setExpanded] = useState(false);
  const stepsId = useId();

  const current = nextActionableStep(state);
  if (!current) return null;

  const done = state.steps.filter((s) => s.completed).length;
  const total = state.steps.length;
  const hideLabel = t('dashboard.queue.onboarding.hide');

  return (
    <>
      <QueueRow
        data-testid="checklist-next-step"
        tag={
          <span className="flex sm:flex-col gap-2 sm:gap-1">
            {t('dashboard.queue.tag.onboarding')}
            <span className="flex items-center gap-2 text-ink-muted">
              <span
                className="w-12 h-1 rounded-full overflow-hidden bg-surface-3"
                role="progressbar"
                aria-label={t('dashboard.queue.onboarding.progress')}
                aria-valuenow={state.percent}
                aria-valuemin={0}
                aria-valuemax={100}
              >
                <span className="block h-full bg-accent" style={{ width: `${state.percent}%` }} />
              </span>
              <span className="mono" aria-live="polite">
                {done}/{total}
              </span>
            </span>
          </span>
        }
        title={i18n(current.label_i18n, locale)}
        detail={i18n(current.hint_i18n, locale)}
        actions={
          <>
            <Button variant="soft" size="sm" onClick={() => navigate(current.deep_link)}>
              {t('dashboard.queue.onboarding.start')}
            </Button>
            <Button
              variant="ghost"
              size="sm"
              icon={ChevronDown}
              iconPosition="trailing"
              className="[&_svg]:transition-transform [&[aria-expanded=true]_svg]:rotate-180"
              onClick={() => setExpanded((v) => !v)}
              data-testid="checklist-toggle"
              aria-expanded={expanded}
              aria-controls={stepsId}
            >
              {t('dashboard.queue.onboarding.allSteps', { count: total })}
            </Button>
            <Button
              variant="ghost"
              size="sm"
              icon={X}
              onClick={() => setHidden(true)}
              data-testid="checklist-close"
              aria-label={hideLabel}
              title={hideLabel}
            />
          </>
        }
      />

      <div id={stepsId} hidden={!expanded} className={expanded ? 'or-dash-open' : undefined}>
        {expanded && (
          <div className="px-5 pb-3 sm:pl-33">
            <ul className="flex flex-col list-none p-0 m-0 divide-y divide-border-subtle">
              {state.steps.map((step) => (
                <StepRow
                  key={step.key}
                  step={step}
                  lang={locale}
                  isCurrent={step.key === current.key}
                  onGo={() => navigate(step.deep_link)}
                  ctaLabel={t('dashboard.queue.onboarding.start')}
                  nowLabel={t('dashboard.queue.onboarding.now')}
                />
              ))}
            </ul>

            {/* The tour lives here rather than as a permanent header button: it
                is a first-run aid, and someone who wants to replay it is already
                looking at the getting-started list. */}
            <Button
              variant="ghost"
              size="sm"
              icon={LifeBuoy}
              className="mt-2"
              onClick={() => window.dispatchEvent(new CustomEvent('openrisk:tour'))}
            >
              {t('dashboard.queue.onboarding.tour')}
            </Button>
          </div>
        )}
      </div>
    </>
  );
}

function StepRow({
  step,
  lang,
  isCurrent,
  onGo,
  ctaLabel,
  nowLabel,
}: {
  step: ActivationStep;
  lang: LocaleCode;
  isCurrent: boolean;
  onGo: () => void;
  ctaLabel: string;
  nowLabel: string;
}) {
  const label = i18n(step.label_i18n, lang);
  const hint = i18n(step.hint_i18n, lang);

  return (
    <li
      className="flex items-start gap-3 py-2"
      data-testid={`activation-step-${step.key}`}
      data-completed={step.completed ? 'true' : 'false'}
    >
      <span className="w-5 shrink-0 text-xs text-ink-muted pt-0.5" aria-hidden="true">
        {step.completed ? <Check size={14} className="text-ink-soft" /> : step.order}
      </span>

      <div className="flex-1 min-w-0">
        <div className="flex items-baseline gap-2 flex-wrap">
          <span
            className={`text-[13px] break-words ${
              step.completed ? 'line-through text-ink-muted' : 'font-medium text-ink'
            }`}
          >
            {label}
          </span>
          {isCurrent && <span className="text-xs text-ink-soft">{nowLabel}</span>}
        </div>
        {!step.completed && hint && <div className="text-xs text-ink-muted">{hint}</div>}
      </div>

      {!step.completed && (
        <Button variant="soft" size="sm" onClick={onGo}>
          {ctaLabel}
        </Button>
      )}
    </li>
  );
}
