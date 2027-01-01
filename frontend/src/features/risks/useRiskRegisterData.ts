// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Data hooks of the register that are not the list itself: the summary behind
// the subtitle, the tab counts and the band pills; the members behind the owner
// pickers; and the money display (tenant currency, never hard-coded).

import { keepPreviousData, useQuery, type QueryClient } from '@tanstack/react-query';
import { entitlementService } from '../../services/entitlementService';
import { useDirectory } from '../../shared/people/useDirectory';
import { ENTITLEMENTS_KEY, ENTITLEMENTS_STALE_MS, useFeature } from '../billing/useEntitlements';
import { currencyLabel, toDisplay } from '../financial/money';
import {
  riskRegisterService,
  type RiskSummary,
  type RiskSummaryQuery,
} from './riskRegisterService';

export const RISK_SUMMARY_KEY = ['risks', 'summary'] as const;
const SUMMARY_STALE_MS = 15_000;

export function useRiskSummary(query: RiskSummaryQuery) {
  return useQuery({
    queryKey: [...RISK_SUMMARY_KEY, query.view, query.q],
    queryFn: ({ signal }) => riskRegisterService.summary(query, signal),
    // Counts stay on screen while the next ones load: no flicker per keystroke.
    placeholderData: keepPreviousData,
    staleTime: SUMMARY_STALE_MS,
  });
}

const WHOLE_REGISTER: RiskSummaryQuery = { view: 'all', q: '' };
const FINANCIAL = 'financial_quantification';

/** The tenant's members — the list the API validates ownership writes against. */
export const useRegisterMembers = useDirectory;

export interface RegisterMoney {
  /** The ALE column and cards exist only with the financial entitlement. */
  entitled: boolean;
  /** Label of the currency amounts are shown in ("FCFA", "EUR"…). */
  currency: string;
  /** ISO code of that currency, for `Intl`. */
  code: string;
  /** XAF (canonical) → display currency. */
  toDisplay: (xaf: number) => number;
  /** XAF per one unit of the currency; undefined until it is known. */
  rate: number | undefined;
}

type Fx = NonNullable<RiskSummary['active']>['fx'];

function toRegisterMoney(fx: Fx | undefined, entitled: boolean): RegisterMoney {
  const rate = fx?.rate_xaf;
  return {
    entitled,
    currency: fx ? currencyLabel(fx.currency) : '—',
    code: fx?.currency || 'XAF',
    // Without the rate there is no honest amount: NaN prints "—", never FCFA.
    toDisplay: (xaf) => (rate ? toDisplay(xaf, rate) : Number.NaN),
    rate,
  };
}

/**
 * The organisation's display currency and its rate come with the register's own
 * summary, on every plan, so this screen and its export never fall back to FCFA
 * for an organisation that uses another currency.
 */
export function useRegisterMoney(): RegisterMoney {
  const feature = useFeature(FINANCIAL);
  const fx = useRiskSummary(WHOLE_REGISTER).data?.active?.fx;
  return toRegisterMoney(fx, !feature.loading && feature.enabled);
}

/**
 * The same, awaited: an export started before the currency or the plan is known
 * must wait for them, not write a file with blank amounts (#2017). A stale or
 * invalidated answer is read again. Rejects when either cannot be read.
 */
export async function loadRegisterMoney(qc: QueryClient): Promise<RegisterMoney> {
  const [summary, plan] = await Promise.all([
    qc.fetchQuery({
      queryKey: [...RISK_SUMMARY_KEY, WHOLE_REGISTER.view, WHOLE_REGISTER.q],
      queryFn: ({ signal }) => riskRegisterService.summary(WHOLE_REGISTER, signal),
      staleTime: SUMMARY_STALE_MS,
    }),
    qc.fetchQuery({
      queryKey: ENTITLEMENTS_KEY,
      queryFn: entitlementService.get,
      staleTime: ENTITLEMENTS_STALE_MS,
    }),
  ]);
  return toRegisterMoney(summary.active?.fx, plan.features?.[FINANCIAL]?.enabled ?? false);
}
