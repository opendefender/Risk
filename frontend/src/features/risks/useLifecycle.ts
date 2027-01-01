// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The risk lifecycle, read from the server.
//
// There is deliberately NO client-side copy of the state graph or of the
// guards. The last version had one, the server had another, and the two
// disagreed — which is how a risk reached "traité" with open sub-actions. The
// stepper renders exactly what GET /risks/:id/transitions says, including the
// blocked options and their reasons.

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '../../lib/api';
import { useUIStore } from '../../store/uiStore';

/** The single canonical lifecycle (backend domain.RiskState). */
export type RiskState =
  | 'draft'
  | 'identified'
  | 'assessed'
  | 'treatment_planned'
  | 'in_treatment'
  | 'residual_accepted'
  | 'mitigated'
  | 'closed'
  | 'reopened';

/** Which precondition a blocked transition failed. Drives the "way out" CTA. */
export type TransitionGuard =
  'active_mitigation' | 'subactions_complete' | 'governance_approval' | 'closure_agreement';

/** One thing a transition needs, met or not. */
export interface TransitionCondition {
  label: string;
  met: boolean;
}

export interface TransitionOption {
  to: RiskState;
  label: string;
  allowed: boolean;
  /** Empty when allowed; otherwise the concrete blocker, in the user's language. */
  reason?: string;
  guard?: TransitionGuard;
  conditions?: TransitionCondition[];
  is_forward: boolean;
}

export interface TransitionsView {
  current: RiskState;
  current_label: string;
  next?: RiskState;
  next_label?: string;
  blocked_reason?: string;
  step_index: number;
  step_count: number;
  options: TransitionOption[];
}

export const lifecycleKey = (riskId: string) => ['risks', riskId, 'transitions'] as const;

export function useRiskTransitions(riskId: string, enabled = true) {
  // The server words the reasons, so the language is part of the key.
  const locale = useUIStore((s) => s.lang);
  return useQuery({
    queryKey: [...lifecycleKey(riskId), locale],
    enabled: enabled && Boolean(riskId),
    queryFn: async (): Promise<TransitionsView> => {
      const { data } = await api.get<TransitionsView>(`/risks/${riskId}/transitions`, {
        params: { locale },
      });
      return data;
    },
  });
}

export interface TransitionInput {
  to: RiskState;
  comment?: string;
}

export function useTransitionRisk(riskId: string) {
  const locale = useUIStore((s) => s.lang);
  const refresh = useRefreshLifecycle(riskId);
  return useMutation({
    mutationFn: async (input: TransitionInput) => {
      const { data } = await api.post(`/risks/${riskId}/transition`, input, { params: { locale } });
      return data;
    },
    onSuccess: refresh,
  });
}

function useRefreshLifecycle(riskId: string) {
  const qc = useQueryClient();
  return () => {
    // The transition changes the risk, its available next steps, and the
    // register row. Invalidate all three rather than patching one and letting
    // the others go stale — a stale stepper is how the old one started lying.
    void qc.invalidateQueries({ queryKey: lifecycleKey(riskId) });
    void qc.invalidateQueries({ queryKey: ['risks'] });
    void qc.invalidateQueries({ queryKey: ['mitigations'] });
    void qc.invalidateQueries({ queryKey: ['score'] });
  };
}

/* ------------------------------------- closing an untreated risk (#1965) */

export interface ClosurePerson {
  user_id: string;
  name: string;
}

export interface ClosureRequest {
  id: string;
  status: 'pending' | 'approved' | 'rejected' | 'cancelled';
  reason: string;
  requested_by: ClosurePerson;
  requested_at: string;
  decided_by?: ClosurePerson;
  decided_at?: string;
  decision_comment?: string;
  score_at_closure?: number;
}

/** GET /risks/:id/closure: where the closure stands, for the person reading. */
export interface RiskClosure {
  required: boolean;
  blocker?: 'no_owner' | 'owner_cannot_act' | 'no_ciso';
  blocker_text?: string;
  needs_second_approver: boolean;
  candidates: ClosurePerson[];
  request?: ClosureRequest;
  approvers: ClosurePerson[];
  can_request: boolean;
  can_decide: boolean;
  can_withdraw: boolean;
}

export function useRiskClosure(riskId: string) {
  const locale = useUIStore((s) => s.lang);
  return useQuery({
    queryKey: ['risks', riskId, 'closure', locale],
    queryFn: async (): Promise<RiskClosure> => {
      const { data } = await api.get<RiskClosure>(`/risks/${riskId}/closure`, {
        params: { locale },
      });
      return data;
    },
  });
}

export interface ClosureRequestInput {
  reason: string;
  second_approver_id?: string;
}

export function useRequestClosure(riskId: string) {
  const locale = useUIStore((s) => s.lang);
  const refresh = useRefreshLifecycle(riskId);
  return useMutation({
    // A refusal does not change on a retry, and a request must not be sent twice.
    retry: false,
    mutationFn: async (input: ClosureRequestInput) => {
      const { data } = await api.post<RiskClosure>(`/risks/${riskId}/closure`, input, {
        params: { locale },
      });
      return data;
    },
    onSettled: refresh,
  });
}

export interface ClosureDecisionInput {
  request_id: string;
  decision: 'approve' | 'reject' | 'withdraw';
  comment?: string;
}

export function useDecideClosure(riskId: string) {
  const locale = useUIStore((s) => s.lang);
  const refresh = useRefreshLifecycle(riskId);
  return useMutation({
    retry: false,
    mutationFn: async (input: ClosureDecisionInput) => {
      const { data } = await api.post<RiskClosure>(`/risks/${riskId}/closure/decide`, input, {
        params: { locale },
      });
      return data;
    },
    onSettled: refresh,
  });
}
