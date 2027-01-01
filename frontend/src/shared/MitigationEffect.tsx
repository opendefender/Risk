// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// <MitigationEffect> (#2037): what the finished mitigations took off the score,
// beside what the score would be once every expected reduction is achieved.
//
// The two are never merged. An expected reduction shown as achieved credits work
// nobody did, and hides the work that was. Every score here is the server's.

import { useI18n } from '../hooks/useI18n';
import { formatPercent } from '../i18n/format';
import { bandTextColor, type Score, type ScoreBand } from '../services/scoreService';

type Translate = ReturnType<typeof useI18n>['t'];

/** The sentence for the state of the plans: none, none finished, some, all. */
function progressSentence(score: Score, t: Translate): string {
  const m = score.mitigation;
  if (!m) return t('common.scoreMitigation.unknown');
  if (m.total_plans === 0) return t('common.scoreMitigation.noPlan');
  if (m.finished_plans === 0) {
    return t('common.scoreMitigation.noneFinished', { count: m.total_plans });
  }
  if (m.finished_plans === m.total_plans) {
    return t('common.scoreMitigation.allFinished', { count: m.total_plans });
  }
  return t('common.scoreMitigation.someFinished', {
    count: m.finished_plans,
    total: m.total_plans,
  });
}

export function MitigationEffect({ score, className = '' }: { score: Score; className?: string }) {
  const { t, locale } = useI18n();
  const m = score.mitigation;
  const showAchieved = !!m && m.finished_plans > 0;
  // Nothing left to gain: a second line would repeat the first.
  const showPlanned = !!m && m.planned_residual < score.residual;

  return (
    <section className={className} data-testid="mitigation-effect">
      <h3 className="m-0 text-[12.5px] font-medium text-ink">
        {t('common.scoreMitigation.title')}
      </h3>
      <p className="m-0 mt-1 text-[12.5px] text-ink-soft leading-snug">
        {progressSentence(score, t)}
      </p>
      {(showAchieved || showPlanned) && (
        <dl className="m-0 mt-3 grid gap-2.5">
          {showAchieved && (
            <EffectRow
              testId="mitigation-achieved"
              label={t('common.scoreMitigation.achieved')}
              hint={t('common.scoreMitigation.achievedHint')}
              inherent={score.inherent}
              after={score.residual}
              band={score.residual_band}
            />
          )}
          {showPlanned && (
            <EffectRow
              testId="mitigation-planned"
              label={t('common.scoreMitigation.planned')}
              hint={
                m.unplanned_risks > 0
                  ? t('common.scoreMitigation.unplannedHint', { count: m.unplanned_risks })
                  : t('common.scoreMitigation.plannedHint')
              }
              inherent={score.inherent}
              after={m.planned_residual}
              band={m.planned_residual_band}
              muted
            />
          )}
        </dl>
      )}
      {!!m && m.undeclared_risks > 0 && (
        <p className="m-0 mt-3 text-[11.5px] text-ink-muted leading-snug">
          {t('common.scoreMitigation.assumed', {
            count: m.undeclared_risks,
            percent: formatPercent(locale, m.assumed_effectiveness),
          })}
        </p>
      )}
    </section>
  );
}

function EffectRow({
  label,
  hint,
  inherent,
  after,
  band,
  muted,
  testId,
}: {
  label: string;
  hint: string;
  inherent: number;
  after: number;
  band: ScoreBand;
  muted?: boolean;
  testId: string;
}) {
  const { t, fmt } = useI18n();
  const removed = inherent - after;
  const points = `${removed >= 0.05 ? '−' : ''}${fmt.fixed(removed, 1)}`;
  return (
    <div
      className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-0.5"
      data-testid={testId}
    >
      <dt className="min-w-0">
        <span className={`block text-[13px] ${muted ? 'text-ink-soft' : 'font-medium text-ink'}`}>
          {label}
        </span>
        <span className="block text-[11.5px] text-ink-muted">{hint}</span>
      </dt>
      <dd className="m-0 flex items-baseline gap-2 tabular-nums whitespace-nowrap">
        <span className={`text-[15px] ${muted ? 'text-ink-soft' : 'font-medium text-ink'}`}>
          {t('common.scoreMitigation.points', { points })}
        </span>
        <span className="text-[12px]" style={{ color: bandTextColor(band) }}>
          {t('common.scoreMitigation.scoreAt', { score: fmt.fixed(after, 1) })}
        </span>
      </dd>
    </div>
  );
}
