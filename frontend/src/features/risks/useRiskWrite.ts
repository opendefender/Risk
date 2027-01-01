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
import { ownershipPatch, type OwnershipRole } from '../../services/ownershipService';
import { impactLevel, probabilityLevel } from './riskLevels';
import type { UiRisk } from './riskMap';
import { scoreChangeText } from './scoreChange';
import { toStatusValue, type RiskStatusValue } from './riskViews';

/** The statuses a person sets directly. Accepting and closing are decisions of
 *  the lifecycle, with their own rules: the server refuses "accepted" here. */
export const PICKABLE_STATUSES: readonly RiskStatusValue[] = ['open', 'in_progress', 'mitigated'];

const UNDO_MS = 8000;

type Field =
  'title' | 'description' | 'status' | 'review' | 'probability' | 'impact' | 'edit' | OwnershipRole;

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
  /** Several fields at once, from the edit window, with what they were before. */
  saveEdit: (risk: Risk, patch: RiskPayload, before: RiskPayload) => Promise<boolean>;
}

export function useRiskWrite(onChanged: (riskIds: string[]) => void): RiskWriter {
  const { t, locale } = useI18n();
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
  /** Per risk, the last value the server is known to hold, while writes wait. */
  const confirmed = useRef(new Map<string, RiskPayload>());
  /**
   * Shows the change, sends it in its turn, and resolves to the saved risk and the
   * values the server held before it. A refusal puts those back: not what was on screen, which may
   * be an earlier change that was refused too.
   */
  const send = useCallback(
    async (
      id: string,
      patch: RiskPayload,
      onScreen: RiskPayload,
    ): Promise<{ before: RiskPayload; saved: Risk }> => {
      confirmed.current.set(id, { ...onScreen, ...confirmed.current.get(id) });
      const held = (): RiskPayload =>
        Object.fromEntries(Object.keys(patch).map((k) => [k, confirmed.current.get(id)?.[k]]));
      show(id, patch);
      waiting.current += 1;
      setSaving(true);
      const next = queue.current.then(() => updateRisk(id, patch));
      queue.current = next.catch(() => undefined);
      try {
        const saved = await next;
        const before = held();
        confirmed.current.set(id, { ...confirmed.current.get(id), ...patch });
        written.current.add(id);
        return { before, saved };
      } catch (err) {
        show(id, held());
        throw err;
      } finally {
        waiting.current -= 1;
        // Read again only after the last one: a reload in between would show the
        // old value of the changes still waiting.
        if (waiting.current === 0) {
          setSaving(false);
          confirmed.current.clear();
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
      r: Pick<UiRisk, 'id' | 'raw'>,
      field: Field,
      patch: RiskPayload,
      done: string,
      /** What puts the previous value back; null when that is not one's to do. */
      back: (before: RiskPayload) => RiskPayload | null = (before) => before,
      /** The values on screen, when the risk does not hold them under these names. */
      onScreen?: RiskPayload,
    ): Promise<boolean> => {
      // One message per field: a newer change replaces the older one's "Undo",
      // which would otherwise bring back a value from two changes ago.
      const id = `risk-${r.id}-${field}`;
      const shown = r.raw as Risk & Record<string, unknown>;
      const current =
        onScreen ?? Object.fromEntries(Object.keys(patch).map((k) => [k, shown[k] ?? null]));
      const undo = async (previous: RiskPayload) => {
        try {
          await send(r.id, previous, patch);
          // Not under `id`: pressing "Undo" is already closing that message.
          toast.success(t('riskRegister.bulk.undone'));
        } catch (err) {
          toast.error(t('riskRegister.bulk.undoFailed'), {
            description: apiErrorMessage(err) || undefined,
          });
        }
      };
      try {
        const { before, saved } = await send(r.id, patch, current);
        const previous = back(before);
        // The window and the cells write the same fields: the older "Undo" would
        // bring back a value from before this change.
        const older = field === 'edit' ? Object.keys(patch) : ['edit'];
        older.forEach((f) => toast.dismiss(`risk-${r.id}-${f}`));
        toast.success(done, {
          id,
          // What the change did to the score, when it moved (#1976).
          description: scoreChangeText(r.raw, saved, t, locale) ?? undefined,
          duration: previous ? UNDO_MS : undefined,
          action: previous
            ? { label: t('riskRegister.bulk.undo'), onClick: () => void undo(previous) }
            : undefined,
        });
        return true;
      } catch (err) {
        toast.error(t('riskRegister.drawer.saveFailed'), {
          id,
          description: apiErrorMessage(err) || undefined,
          duration: undefined,
          action: undefined,
        });
        return false;
      }
    },
    [send, t, locale],
  );

  return useMemo<RiskWriter>(() => {
    const setPerson: RiskWriter['setPerson'] = (r, role, userId) =>
      write(
        r,
        role,
        { ...ownershipPatch({ [role]: userId }) },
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
      saveEdit: (risk, patch, before) =>
        write(
          { id: risk.id, raw: risk },
          'edit',
          patch,
          t('risks.updated'),
          (held) => held,
          before,
        ),
      setTitle: (r, title) => write(r, 'title', { title }, t('riskRegister.drawer.titleSet')),
      setDescription: (r, description) =>
        write(
          r,
          'description',
          { description },
          t('riskRegister.drawer.scenarioSet'),
          (before) => ({ description: before.description ?? '' }),
        ),
      setStatus: (r, status) =>
        write(
          r,
          'status',
          { status },
          t('riskRegister.drawer.statusSet', { status: t(`riskRegister.status.${status}`) }),
          // The stored word, not its translation: older rows say DRAFT or ACTIVE.
          (before) =>
            PICKABLE_STATUSES.includes(toStatusValue(before.status ?? ''))
              ? { status: before.status || 'open' }
              : null,
        ),
      setPerson,
      setOwner: (r, ownerId) => setPerson(r, 'owner', ownerId),
      setReview: (r, at) =>
        write(
          r,
          'review',
          { next_review_at: at },
          t(at ? 'riskRegister.review.set' : 'riskRegister.review.cleared'),
        ),
      setProbability: (r, probability) =>
        write(
          r,
          'probability',
          { probability },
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
          t('riskRegister.drawer.levelSet', {
            field: t('riskRegister.drawer.impact'),
            level: impactLevel(impact),
          }),
        ),
    };
  }, [saving, write, t]);
}
