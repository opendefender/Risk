// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).
//
// SmartRiskRadar — the visual for the multifactor smart risk score (spec §8):
// its headline, a radar chart of the eight factor risk-contributions and a ranked
// breakdown bar list, which the drawer places separately (#1967). Pure presentation; the caller supplies the computed SmartRiskScore.

import { RadarChart } from '../../../shared/ds/charts';
import type { FactorKey, SmartRiskScore } from '../smartScoreService';
import { factorDetail } from './factorDetail';
import { riskLevelLabel } from '../../../shared/labels';
import { critColor } from '../../../shared/riskColors';
import type { LocaleCode } from '../../../i18n/locales';
import { useI18n } from '../../../hooks/useI18n';

// Bilingual short labels for the radar spokes, keyed by the stable FactorKey.
const FACTOR_LABELS: Record<FactorKey, [string, string]> = {
  business_criticality: ['Criticité métier', 'Business criticality'],
  internet_exposure: ['Exposition Internet', 'Internet exposure'],
  vulnerabilities: ['Vulnérabilités', 'Vulnerabilities'],
  control_maturity: ['Maturité contrôles', 'Control maturity'],
  incident_history: ['Historique incidents', 'Incident history'],
  exploitability: ['Exploitabilité', 'Exploitability'],
  financial_value: ['Valeur financière', 'Financial value'],
  threat_intel: ['Menaces actives', 'Active threats'],
};

function factorLabel(key: FactorKey, lang: LocaleCode): string {
  const l = FACTOR_LABELS[key];
  return l ? l[lang === 'fr' ? 0 : 1] : key;
}

// The smart model returns its OWN criticality band alongside its score. Use it.
// Re-deriving the band from the number here would be a second threshold table
// that drifts the first time the backend re-tunes a boundary — the exact defect
// this codebase carried in four places. See docs/scoring/SCORE_MODEL.md.
function smartColor(criticality: SmartRiskScore['criticality']): string {
  return critColor[criticality] ?? 'var(--fg-muted)';
}

interface SmartProps {
  data: SmartRiskScore;
  lang: LocaleCode;
}

/**
 * What weighs most in the score, as a sentence. The server sends one in
 * English only; the same three factors are named here from the same figures.
 */
function explain(
  data: SmartRiskScore,
  lang: LocaleCode,
  t: ReturnType<typeof useI18n>['t'],
  fmt: ReturnType<typeof useI18n>['fmt'],
): string {
  const score = fmt.fixed(data.score, 1);
  const drivers = data.factors
    .filter((f) => f.contribution > 0)
    .sort((a, b) => b.contribution - a.contribution)
    .slice(0, 3)
    .map((f) =>
      t('smartScore.driver', {
        factor: factorLabel(f.key, lang),
        weight: Math.round(f.weight * 100),
      }),
    );
  return drivers.length === 0
    ? t('smartScore.none', { score })
    : t('smartScore.drivers', { score, drivers: drivers.join(', ') });
}

/** The score, its band and the sentence that explains it. */
export function SmartRiskHeadline({ data, lang }: SmartProps) {
  const { t, fmt } = useI18n();
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const accent = smartColor(data.criticality);
  return (
    <div className="flex items-center gap-4 mb-4">
      <div
        className="w-[74px] h-[74px] rounded-full flex flex-col items-center justify-center shrink-0"
        style={{ background: 'var(--bg-hover)', border: `3px solid ${accent}` }}
      >
        <span
          className="tabular-nums text-[22px] font-medium leading-none"
          style={{ color: accent }}
        >
          {data.score.toFixed(0)}
        </span>
        <span className="text-[11px] text-ink-muted mt-0.5">/ 100</span>
      </div>
      <div className="min-w-0">
        <h3 className="m-0 text-[14px] font-medium text-ink mb-1">
          {tr('Priorité (SmartScore)', 'Priority (SmartScore)')}
        </h3>
        <div className="text-[13px] font-medium" style={{ color: accent }}>
          {riskLevelLabel(t, data.criticality)}
        </div>
        <div className="text-[11.5px] text-ink-soft mt-0.5 leading-snug">
          {explain(data, lang, t, fmt)}
        </div>
        {data.previous && Math.round(data.previous.score) !== Math.round(data.score) && (
          <div className="text-[11.5px] text-ink-muted mt-1" data-testid="smart-previous">
            {t('riskRegister.smart.previous', { previous: fmt.fixed(data.previous.score, 0) })}
          </div>
        )}
      </div>
    </div>
  );
}

/**
 * Every measured factor's normalised risk contribution (0–100%), one per spoke.
 * A factor without data has no spoke: 0 % would read as "no risk".
 */
export function SmartRiskRadar({ data, lang }: SmartProps) {
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const radarData = data.factors
    .filter((f) => f.measured)
    .map((f) => ({
      factor: factorLabel(f.key, lang),
      value: Math.round(f.value * 100),
    }));
  return (
    <RadarChart
      axes={radarData.map((r) => ({ key: r.factor, label: r.factor }))}
      series={[
        {
          key: 'contribution',
          label: tr('Contribution au risque', 'Risk contribution'),
          values: radarData.map((r) => r.value),
          /* The band the smart model itself returned — see smartColor above.
               Passing the band rather than a colour keeps the one threshold
               table on the server, which is the whole point of that note. */
          band: data.criticality,
        },
      ]}
      max={100}
      size={240}
      formatValue={(v) => `${v}%`}
      ariaLabel={tr(
        'Contribution de chaque facteur à la priorité (SmartScore), en pourcentage',
        'Each factor\u2019s contribution to the priority (SmartScore), as a percentage',
      )}
    />
  );
}

/**
 * The factors from the biggest contributor down, or a slice of that ranking.
 * Those without data come last and say so.
 */
export function SmartRiskFactors({
  data,
  lang,
  from = 0,
  to,
}: SmartProps & { from?: number; to?: number }) {
  const { fmt: nf, t } = useI18n();
  const ranked = [...data.factors].sort(
    (a, b) => Number(b.measured) - Number(a.measured) || b.contribution - a.contribution,
  );
  // Against the whole ranking, so the bars of two slices compare.
  const maxContribution = Math.max(...data.factors.map((f) => f.contribution), 1);
  return (
    <div className="space-y-2.5">
      {ranked.slice(from, to).map((f) =>
        !f.measured ? (
          <div key={f.key} data-testid={`smart-unmeasured-${f.key}`}>
            <div className="flex items-center justify-between text-[12.5px]">
              <span className="text-ink-soft">{factorLabel(f.key, lang)}</span>
              <span className="text-ink-muted">{t('riskRegister.smart.unmeasured')}</span>
            </div>
            <div className="text-[11px] text-ink-muted mt-0.5">
              {t('riskRegister.smart.unmeasuredHint')}
            </div>
          </div>
        ) : (
          <div key={f.key}>
            <div className="flex items-center justify-between text-[12.5px] mb-1">
              <span className="text-ink font-medium">{factorLabel(f.key, lang)}</span>
              <span className="mono text-ink-soft">
                +{nf.fixed(f.contribution, 1)}
                <span className="text-ink-muted"> · {Math.round(f.weight * 100)}%</span>
              </span>
            </div>
            <div
              className="h-1.5 rounded-full overflow-hidden"
              style={{ background: 'var(--bg-hover)' }}
            >
              <div
                className="h-full rounded-full"
                style={{
                  width: `${(f.contribution / maxContribution) * 100}%`,
                  // The smart model ships its own 0–1 factor values; tint by
                  // magnitude with the accent ramp rather than by a band, so no
                  // second set of thresholds is introduced here.
                  background: 'var(--accent)',
                }}
              />
            </div>
            {f.detail && (
              <div className="text-[11px] text-ink-muted mt-0.5">
                {factorDetail(f.detail, lang)}
              </div>
            )}
          </div>
        ),
      )}
    </div>
  );
}

export default SmartRiskRadar;
