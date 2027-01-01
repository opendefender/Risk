// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Asking for a risk to be accepted (#1985). The server says whether it can be
// asked for now, who signs, and which request is already waiting.

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '../../lib/api';
import { useUIStore } from '../../store/uiStore';
import type { RiskState } from './useLifecycle';

export type AcceptanceBlocker =
  'not_in_treatment' | 'no_workflow' | 'no_owner' | 'owner_inactive' | 'no_approver';

export interface AcceptancePerson {
  user_id: string;
  name: string;
}

export interface PendingAcceptance {
  id: string;
  requested_by: AcceptancePerson;
  requested_at: string;
  reason: string;
  months?: number;
  compensating_measures?: string;
  waiting_for: AcceptancePerson[];
  can_cancel: boolean;
}

export interface RiskAcceptance {
  blocker?: AcceptanceBlocker;
  state: RiskState;
  max_months: number;
  default_months: number;
  /** Who signs, step after step. */
  circuit: AcceptancePerson[][];
  /** Who can be proposed for the last step. */
  candidates: AcceptancePerson[];
  pending?: PendingAcceptance;
}

export interface AcceptanceInput {
  reason: string;
  months: number;
  compensating_measures?: string;
  proposed_approver_id?: string;
}

/** Under ['risks'], so a lifecycle change refreshes it too. */
const acceptanceKey = (riskId: string) => ['risks', riskId, 'acceptance'] as const;

export function useRiskAcceptance(riskId: string, enabled = true) {
  return useQuery({
    queryKey: acceptanceKey(riskId),
    enabled,
    queryFn: async () => (await api.get<RiskAcceptance>(`/risks/${riskId}/acceptance`)).data,
  });
}

function useRefresh() {
  const qc = useQueryClient();
  return () => {
    void qc.invalidateQueries({ queryKey: ['risks'] });
    void qc.invalidateQueries({ queryKey: ['governance'] });
  };
}

export function useRequestAcceptance(riskId: string) {
  const locale = useUIStore((s) => s.lang);
  const refresh = useRefresh();
  return useMutation({
    mutationFn: (input: AcceptanceInput) =>
      api.post(`/risks/${riskId}/acceptance`, input, { params: { locale } }),
    // A refusal too: somebody else may have asked first.
    onSettled: refresh,
  });
}

export function useCancelAcceptance() {
  const refresh = useRefresh();
  return useMutation({
    mutationFn: (requestId: string) => api.post(`/governance/approvals/${requestId}/cancel`, {}),
    onSettled: refresh,
  });
}
