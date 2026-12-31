// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Data hooks of the register that are not the list itself: the summary behind
// the subtitle, the tab counts and the band pills; the members behind the owner
// pickers; and the money display (tenant currency, never hard-coded).

import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { ownershipService, type Assignee } from '../../services/ownershipService';
import { useFeature } from '../billing/useEntitlements';
import { currencyLabel, toDisplay } from '../financial/money';
import { riskRegisterService, type RiskSummaryQuery } from './riskRegisterService';

export const RISK_SUMMARY_KEY = ['risks', 'summary'] as const;

export function useRiskSummary(query: RiskSummaryQuery) {
  return useQuery({
    queryKey: [...RISK_SUMMARY_KEY, query.view, query.q],
    queryFn: ({ signal }) => riskRegisterService.summary(query, signal),
    // Counts stay on screen while the next ones load: no flicker per keystroke.
    placeholderData: keepPreviousData,
    staleTime: 15_000,
  });
}

const WHOLE_REGISTER: RiskSummaryQuery = { view: 'all', q: '' };

const NO_MEMBERS: Assignee[] = [];

/** The tenant's members — the list the API validates ownership writes against. */
export function useRegisterMembers() {
  const q = useQuery({
    queryKey: ['ownership', 'assignable', 'risks'],
    queryFn: ({ signal }) => ownershipService.listAssignable({}, signal),
    staleTime: 60_000,
  });
  return { members: q.data?.users ?? NO_MEMBERS, isLoading: q.isLoading, isError: q.isError };
}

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

/**
 * The organisation's display currency and its rate come with the register's own
 * summary, on every plan, so this screen and its export never fall back to FCFA
 * for an organisation that uses another currency.
 */
export function useRegisterMoney(): RegisterMoney {
  const feature = useFeature('financial_quantification');
  const fx = useRiskSummary(WHOLE_REGISTER).data?.active?.fx;
  const rate = fx?.rate_xaf;
  return {
    entitled: !feature.loading && feature.enabled,
    currency: fx ? currencyLabel(fx.currency) : '—',
    code: fx?.currency || 'XAF',
    // Without the rate there is no honest amount: NaN prints "—", never FCFA.
    toDisplay: (xaf) => (rate ? toDisplay(xaf, rate) : Number.NaN),
    rate,
  };
}
