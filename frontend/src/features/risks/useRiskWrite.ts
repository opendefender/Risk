// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Changing one field of one risk, from the table or from the panel (#1966).
//
// Optimistic (the store shows the new value at once and puts the old one back if
// the server refuses), and reversible: the message offers "Undo", like the bulk
// actions do. A refusal shows the server's own reason.
//
// Writes go one after the other. The server reads the whole risk, changes it and
// saves it, so two changes sent together could lose the first.

import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { toast } from 'sonner';
import { useI18n } from '../../hooks/useI18n';
import { useRiskStore, type RiskPayload } from '../../hooks/useRiskStore';
import { apiErrorMessage } from '../../lib/apiError';
import { ownershipPatch } from '../../services/ownershipService';
import { impactLevel, probabilityLevel } from './riskLevels';
import type { UiRisk } from './riskMap';
import { toStatusValue, type RiskStatusValue } from './riskViews';

/** The statuses a person sets directly. Accepting and closing are decisions of
 *  the lifecycle, with their own rules: the server refuses "accepted" here. */
export const PICKABLE_STATUSES: readonly RiskStatusValue[] = ['open', 'in_progress', 'mitigated'];

const UNDO_MS = 8000;

type Field = 'title' | 'description' | 'status' | 'owner' | 'review' | 'probability' | 'impact';

export interface RiskWriter {
  /** A write is on its way. */
  saving: boolean;
  /** Each resolves to false when the server refused. */
  setTitle: (r: UiRisk, title: string) => Promise<boolean>;
  setDescription: (r: UiRisk, description: string) => Promise<boolean>;
  setStatus: (r: UiRisk, status: RiskStatusValue) => Promise<boolean>;
  setOwner: (r: UiRisk, ownerId: string | null) => Promise<boolean>;
  setReview: (r: UiRisk, at: string | null) => Promise<boolean>;
  setProbability: (r: UiRisk, probability: number) => Promise<boolean>;
  setImpact: (r: UiRisk, impact: number) => Promise<boolean>;
}

export function useRiskWrite(onChanged: (riskId: string) => void): RiskWriter {
  const { t } = useI18n();
  const updateRisk = useRiskStore((s) => s.updateRisk);
  const [pending, setPending] = useState(0);

  // "Undo" is pressed later: it must reload the view of that moment, and none
  // once the register has been left.
  const changed = useRef<((riskId: string) => void) | null>(onChanged);
  useEffect(() => {
    changed.current = onChanged;
    return () => {
      changed.current = null;
    };
  }, [onChanged]);

  const queue = useRef<Promise<unknown>>(Promise.resolve());
  const send = useCallback(
    (id: string, patch: RiskPayload): Promise<void> => {
      const next = queue.current.then(() => updateRisk(id, patch));
      queue.current = next.catch(() => undefined);
      return next;
    },
    [updateRisk],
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
      const undo = async () => {
        try {
          await send(r.id, previous ?? {});
          // Not under `id`: pressing "Undo" is already closing that message.
          toast.success(t('riskRegister.bulk.undone'));
        } catch (err) {
          toast.error(t('riskRegister.bulk.undoFailed'), {
            description: apiErrorMessage(err) || undefined,
          });
        }
        changed.current?.(r.id);
      };
      setPending((n) => n + 1);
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
        // The answer carries neither the trend nor the ALE: re-read the page.
        changed.current?.(r.id);
        return true;
      } catch (err) {
        toast.error(t('riskRegister.drawer.saveFailed'), {
          id,
          description: apiErrorMessage(err) || undefined,
          duration: undefined,
          action: undefined,
        });
        return false;
      } finally {
        setPending((n) => n - 1);
      }
    },
    [send, t],
  );

  return useMemo<RiskWriter>(
    () => ({
      saving: pending > 0,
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
      setOwner: (r, ownerId) =>
        write(
          r,
          'owner',
          { ...ownershipPatch({ owner: ownerId }) },
          { ...ownershipPatch({ owner: r.ownerId }) },
          t('riskRegister.drawer.ownerSet'),
        ),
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
    }),
    [pending, write, t],
  );
}
