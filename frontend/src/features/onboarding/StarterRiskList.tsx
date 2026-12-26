// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The risk model as a list to tick (#1781), shared by the onboarding tunnel and
// the register's "Start from a model" screen.
//
// Grouped by scope, most specific first, in the server's order. A statement the
// register already has is shown ticked and locked, so the reader sees the whole
// model and understands why it cannot be added twice.

import { useI18n } from '../../hooks/useI18n';
import { i18n, type StarterRiskOffer } from '../../services/activationService';
import { Button, Checkbox } from '../../shared/ds';
import { openStarterKeys } from './starterSelection';

const SCOPES = ['sector', 'region', 'generic'] as const;

export function StarterRiskList({
  offer,
  loading,
  selected,
  onChange,
  onRetry,
}: {
  offer: StarterRiskOffer | undefined;
  loading: boolean;
  selected: string[];
  onChange: (keys: string[]) => void;
  onRetry?: () => void;
}) {
  const { t, locale, fmt } = useI18n();

  if (loading) {
    return (
      <div className="flex flex-col gap-2" aria-busy="true" data-testid="risk-model-loading">
        {[0, 1, 2, 3, 4].map((i) => (
          <div key={i} className="h-16 rounded-lg or-skeleton" />
        ))}
      </div>
    );
  }

  // The server never answers an empty model, so no offer means a failure.
  if (!offer || offer.risks.length === 0) {
    return (
      <div className="flex items-center gap-3 text-[13px] text-ink-soft" role="alert">
        {t('riskModel.loadFailed')}
        {onRetry && (
          <Button variant="secondary" size="sm" onClick={onRetry}>
            {t('riskModel.retry')}
          </Button>
        )}
      </div>
    );
  }

  const open = openStarterKeys(offer);
  const allTicked = selected.length === open.length;
  const toggle = (key: string) =>
    onChange(
      selected.includes(key)
        ? selected.filter((k) => k !== key)
        : open.filter((k) => k === key || selected.includes(k)),
    );

  return (
    <div>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className="m-0 text-[14px] font-bold text-ink">{t('riskModel.listTitle')}</h2>
        {open.length > 0 && (
          <div className="flex items-center gap-3">
            <span className="text-[12.5px] text-ink-soft" aria-live="polite">
              {t('riskModel.selected', { selected: selected.length, total: open.length })}
            </span>
            <Button variant="ghost" size="sm" onClick={() => onChange(allTicked ? [] : open)}>
              {allTicked ? t('riskModel.untickAll') : t('riskModel.tickAll')}
            </Button>
          </div>
        )}
      </div>
      <p className="mb-1 mt-1 max-w-[72ch] text-[12.5px] text-ink-soft">{t('riskModel.notice')}</p>

      {SCOPES.map((scope) => {
        const risks = offer.risks.filter((r) => r.scope === scope);
        if (risks.length === 0) return null;
        return (
          <section key={scope} aria-labelledby={`risk-model-${scope}`}>
            <h3
              id={`risk-model-${scope}`}
              className="mb-1.5 mt-4 text-[12.5px] font-semibold text-ink-soft"
            >
              {t(`riskModel.scope.${scope}`)}
            </h3>
            <ul className="m-0 flex list-none flex-col gap-2 p-0">
              {risks.map((r) => (
                <li
                  key={r.key}
                  className="rounded-lg border border-border-subtle bg-surface-1 px-3.5 py-2.5"
                >
                  <Checkbox
                    data-testid={`starter-${r.key}`}
                    checked={r.already_added || selected.includes(r.key)}
                    disabled={r.already_added}
                    onChange={() => toggle(r.key)}
                    label={<span className="font-semibold">{i18n(r.title_i18n, locale)}</span>}
                    description={
                      <>
                        {i18n(r.description_i18n, locale)}
                        <span className="mt-1 block">
                          {r.already_added
                            ? t('riskModel.alreadyAdded')
                            : t('riskModel.values', {
                                probability: fmt.number(r.probability),
                                impact: fmt.number(r.impact),
                              })}
                        </span>
                      </>
                    }
                  />
                </li>
              ))}
            </ul>
          </section>
        );
      })}
    </div>
  );
}
