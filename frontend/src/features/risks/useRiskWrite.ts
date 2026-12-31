// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Changing one field of one risk, from the table or from the panel (#1966).
//
// Optimistic (the new value shows at once, and the old one comes back if the
// server refuses), and reversible: the message offers "Undo", like the bulk
// actions do. A refusal shows the server's own reason.
//
// Requests go one after the other. The server reads the whole risk, changes it
// and saves it, so two changes sent together could lose the first. A change that
// waits for its turn is already on screen.

import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { useI18n } from '../../hooks/useI18n';
import { useRiskStore, type Risk, type RiskPayload } from '../../hooks/useRiskStore';
import { apiErrorMessage } from '../../lib/apiError';
import { ownershipPatch, slotOf, type OwnershipRole } from '../../services/ownershipService';
import { impactLevel, probabilityLevel } from './riskLevels';
import type { UiRisk } from './riskMap';
import { toStatusValue, type RiskStatusValue } from './riskViews';

/** The statuses a person sets directly. Accepting and closing are decisions of
 *  the lifecycle, with their own rules: the server refuses "accepted" here. */
export const PICKABLE_STATUSES: readonly RiskStatusValue[] = ['open', 'in_progress', 'mitigated'];

const UNDO_MS = 8000;

type Field =
  'title' | 'description' | 'status' | 'review' | 'probability' | 'impact' | OwnershipRole;

export interface RiskWriter {
  /** A write is on its way. */
  saving: boolean;
  /** Each resolves to false when the server refused. */
  setTitle: (r: UiRisk, title: string) => Promise<boolean>;
  setDescription: (r: UiRisk, description: string) => Promise<boolean>;
  setStatus: (r: UiRisk, status: RiskStatusValue) => Promise<boolean>;
  setOwner: (r: UiRisk, ownerId: string | null) => Promise<boolean>;
  /** Any of the three people on a risk: owner, assignee, reviewer. */
  setPerson: (r: UiRisk, role: OwnershipRole, userId: string | null) => Promise<boolean>;
  setReview: (r: UiRisk, at: string | null) => Promise<boolean>;
  setProbability: (r: UiRisk, probability: number) => Promise<boolean>;
  setImpact: (r: UiRisk, impact: number) => Promise<boolean>;
}

export function useRiskWrite(onChanged: (riskIds: string[]) => void): RiskWriter {
  const { t } = useI18n();
  const updateRisk = useRiskStore((s) => s.updateRisk);
  const patchRisks = useRiskStore((s) => s.patchRisks);
  const qc = useQueryClient();
  const [saving, setSaving] = useState(false);

  // "Undo" is pressed later: it must reload the view of that moment, and none
  // once the register has been left.
  const changed = useRef<((riskIds: string[]) => void) | null>(onChanged);
  useEffect(() => {
    changed.current = onChanged;
    return () => {
      changed.current = null;
    };
  }, [onChanged]);

  /** Puts values on screen: the list, and the risk the panel read on its own. */
  const show = useCallback(
    (id: string, patch: RiskPayload) => {
      patchRisks([id], patch);
      qc.setQueryData<Risk>(['risks', 'detail', id], (old) => (old ? { ...old, ...patch } : old));
    },
    [patchRisks, qc],
  );

  const queue = useRef<Promise<unknown>>(Promise.resolve());
  const waiting = useRef(0);
  const written = useRef(new Set<string>());
  const send = useCallback(
    async (id: string, patch: RiskPayload): Promise<void> => {
      show(id, patch);
      waiting.current += 1;
      setSaving(true);
      const next = queue.current.then(() => updateRisk(id, patch));
      queue.current = next.catch(() => undefined);
      try {
        await next;
        written.current.add(id);
      } finally {
        waiting.current -= 1;
        // Read again only after the last one: a reload in between would show the
        // old value of the changes still waiting.
        if (waiting.current === 0) {
          setSaving(false);
          const ids = [...written.current];
          written.current.clear();
          if (ids.length > 0) changed.current?.(ids);
        }
      }
    },
    [show, updateRisk],
  );

  const write = useCallback(
    async (
      r: UiRisk,
      field: Field,
      patch: RiskPayload,
      /** What puts the previous value back; null when that is not one's to do. */
      previous: RiskPayload | null,
      done: string,
    ): Promise<boolean> => {
      // One message per field: a newer change replaces the older one's "Undo",
      // which would otherwise bring back a value from two changes ago.
      const id = `risk-${r.id}-${field}`;
      const shown = r.raw as Risk & Record<string, unknown>;
      const before = Object.fromEntries(Object.keys(patch).map((k) => [k, shown[k]]));
      const undo = async () => {
        try {
          await send(r.id, previous ?? {});
          // Not under `id`: pressing "Undo" is already closing that message.
          toast.success(t('riskRegister.bulk.undone'));
        } catch (err) {
          show(r.id, patch);
          toast.error(t('riskRegister.bulk.undoFailed'), {
            description: apiErrorMessage(err) || undefined,
          });
        }
      };
      try {
        await send(r.id, patch);
        toast.success(done, {
          id,
          description: undefined,
          duration: previous ? UNDO_MS : undefined,
          action: previous
            ? { label: t('riskRegister.bulk.undo'), onClick: () => void undo() }
            : undefined,
        });
        return true;
      } catch (err) {
        show(r.id, before);
        toast.error(t('riskRegister.drawer.saveFailed'), {
          id,
          description: apiErrorMessage(err) || undefined,
          duration: undefined,
          action: undefined,
        });
        return false;
      }
    },
    [send, show, t],
  );

  return useMemo<RiskWriter>(() => {
    const setPerson: RiskWriter['setPerson'] = (r, role, userId) =>
      write(
        r,
        role,
        { ...ownershipPatch({ [role]: userId }) },
        { ...ownershipPatch({ [role]: slotOf(r.raw, role) }) },
        t(
          role === 'owner'
            ? 'riskRegister.drawer.ownerSet'
            : userId
              ? 'riskRegister.drawer.personSet'
              : 'riskRegister.drawer.personRemoved',
        ),
      );
    return {
      saving,
      setTitle: (r, title) =>
        write(r, 'title', { title }, { title: r.name }, t('riskRegister.drawer.titleSet')),
      setDescription: (r, description) =>
        write(
          r,
          'description',
          { description },
          { description: r.raw.description ?? '' },
          t('riskRegister.drawer.scenarioSet'),
        ),
      setStatus: (r, status) =>
        write(
          r,
          'status',
          { status },
          // The stored word, not its translation: older rows say DRAFT or ACTIVE.
          PICKABLE_STATUSES.includes(toStatusValue(r.raw.status))
            ? { status: r.raw.status || 'open' }
            : null,
          t('riskRegister.drawer.statusSet', { status: t(`riskRegister.status.${status}`) }),
        ),
      setPerson,
      setOwner: (r, ownerId) => setPerson(r, 'owner', ownerId),
      setReview: (r, at) =>
        write(
          r,
          'review',
          { next_review_at: at },
          { next_review_at: r.nextReviewAt },
          t(at ? 'riskRegister.review.set' : 'riskRegister.review.cleared'),
        ),
      setProbability: (r, probability) =>
        write(
          r,
          'probability',
          { probability },
          { probability: r.prob },
          t('riskRegister.drawer.levelSet', {
            field: t('riskRegister.drawer.probability'),
            level: probabilityLevel(probability),
          }),
        ),
      setImpact: (r, impact) =>
        write(
          r,
          'impact',
          { impact },
          { impact: r.impact },
          t('riskRegister.drawer.levelSet', {
            field: t('riskRegister.drawer.impact'),
            level: impactLevel(impact),
          }),
        ),
    };
  }, [saving, write, t]);
}
