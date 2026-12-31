// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Lowering an incident's severity (#1964). An edit never does it: this asks for
// it with a reason, and somebody else approves or refuses. The post-mortem
// obligation follows the highest severity reached, so the section says so.

import { useState } from 'react';
import { toast } from 'sonner';
import { z } from 'zod';
import { ShieldAlert } from 'lucide-react';
import { useAuthStore } from '../../hooks/useAuthStore';
import { useI18n } from '../../hooks/useI18n';
import { useUIStore } from '../../store/uiStore';
import { relTime } from '../risks/riskMap';
import { incidentErrorMessage, sevMeta, severityRank } from './incidentMeta';
import { useSeverityDowngrade } from './useIncidents';
import type { Incident, IncidentSeverity } from './incidentService';

const MAX_TEXT = 2000;
const requiredText = z.string().trim().min(1).max(MAX_TEXT);

export function SeverityDowngradeSection({
  incident,
  wanted,
  canWrite,
  onSettled,
}: {
  incident: Incident;
  /** The lower severity picked in the sheet, or null. */
  wanted: IncidentSeverity | null;
  canWrite: boolean;
  /** The request was sent or dropped: the sheet goes back to the real severity. */
  onSettled: () => void;
}) {
  const { t } = useI18n();
  const lang = useUIStore((s) => s.lang);
  const me = useAuthStore((s) => s.user?.id);
  const { request, decide } = useSeverityDowngrade(incident.id);
  const [reason, setReason] = useState('');
  const [comment, setComment] = useState('');
  const [invalid, setInvalid] = useState(false);

  const name = (s: IncidentSeverity) => (lang === 'fr' ? sevMeta(s).fr : sevMeta(s).en);
  const pending = incident.downgrade_to || null;
  const peak = incident.peak_severity;
  const wasHigher = !!peak && severityRank(peak) > severityRank(incident.severity);
  if (!pending && !wanted && !wasHigher) return null;

  const failed = (err: unknown) =>
    toast.error(
      t('incidents.downgrade.failed', 'Votre action n’a pas pu être enregistrée. Réessayez.'),
      {
        description: incidentErrorMessage(err, t) || undefined,
      },
    );

  const send = () => {
    if (!wanted) return;
    const parsed = requiredText.safeParse(reason);
    setInvalid(!parsed.success);
    if (!parsed.success) return;
    request.mutate(
      { severity: wanted, reason: parsed.data },
      {
        onSuccess: () => {
          toast.success(t('incidents.downgrade.sent', 'Demande de déclassement envoyée'));
          setReason('');
          onSettled();
        },
        onError: failed,
      },
    );
  };

  const own = !!me && incident.downgrade_requested_by === me;
  const answer = (decision: 'approve' | 'reject') => {
    if (!pending) return;
    if (decision === 'reject' && !own && !requiredText.safeParse(comment).success) {
      setInvalid(true);
      return;
    }
    setInvalid(false);
    const done =
      decision === 'approve'
        ? t('incidents.downgrade.approved', 'Déclassement approuvé')
        : own
          ? t('incidents.downgrade.withdrawn', 'Demande retirée')
          : t('incidents.downgrade.refused', 'Déclassement refusé');
    decide.mutate(
      { decision, severity: pending, comment: comment.trim() || undefined },
      {
        onSuccess: () => {
          toast.success(done);
          setComment('');
        },
        onError: failed,
      },
    );
  };

  const busy = request.isPending || decide.isPending;
  const btn =
    'h-9 px-3.5 rounded-full text-[13px] font-medium text-ink disabled:opacity-50 hover:bg-hover transition-colors';
  const btnStyle = {
    border: '1px solid var(--border-strong)',
    background: 'var(--bg-elevated)',
  } as const;
  const field = (id: string, label: string, value: string, set: (v: string) => void) => (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={id} className="text-[11px] font-medium text-ink-muted">
        {label}
      </label>
      <textarea
        id={id}
        value={value}
        rows={2}
        maxLength={MAX_TEXT}
        aria-invalid={invalid}
        aria-describedby={invalid ? `${id}-error` : undefined}
        onChange={(e) => {
          set(e.target.value);
          setInvalid(false);
        }}
        className="w-full px-3.5 py-2.5 rounded-[10px] text-[13px] text-ink outline-none focus:border-accent transition-colors resize-none"
        style={btnStyle}
      />
      {invalid && (
        <p id={`${id}-error`} role="alert" className="m-0 text-[12px] text-ink">
          {t('incidents.downgrade.reasonRequired', 'Expliquez pourquoi, même en une phrase.')}
        </p>
      )}
    </div>
  );

  return (
    <section
      aria-labelledby="incident-downgrade-title"
      className="rounded-[10px] p-3 flex flex-col gap-2.5"
      style={{
        background: 'color-mix(in srgb, var(--high) 8%, transparent)',
        border: '1px solid color-mix(in srgb, var(--high) 30%, transparent)',
      }}
    >
      <h3
        id="incident-downgrade-title"
        className="m-0 text-[12.5px] font-medium text-ink flex items-center gap-2"
      >
        <ShieldAlert size={15} aria-hidden style={{ color: 'var(--high)' }} />
        {pending
          ? t('incidents.downgrade.pendingTitle', {
              from: name(incident.severity),
              to: name(pending),
            })
          : wanted
            ? t('incidents.downgrade.askTitle', {
                from: name(incident.severity),
                to: name(wanted),
              })
            : t('incidents.downgrade.peak', { severity: name(peak ?? incident.severity) })}
      </h3>

      {pending ? (
        <>
          <p className="m-0 text-[12.5px] text-ink whitespace-pre-wrap break-words">
            {incident.downgrade_reason}
          </p>
          <p className="m-0 text-[11.5px] text-ink-muted">
            {incident.downgrade_requested_by_name ||
              t('incidents.reporterDeleted', 'Utilisateur supprimé')}
            {incident.downgrade_requested_at
              ? ` · ${relTime(incident.downgrade_requested_at, lang)}`
              : ''}
          </p>
          {canWrite && own && (
            <>
              <p className="m-0 text-[12px] text-ink-muted">
                {t(
                  'incidents.downgrade.waiting',
                  'Une autre personne doit approuver ou refuser cette demande.',
                )}
              </p>
              <button
                type="button"
                disabled={busy}
                onClick={() => answer('reject')}
                className={`${btn} self-start`}
                style={btnStyle}
              >
                {t('incidents.downgrade.withdraw', 'Retirer la demande')}
              </button>
            </>
          )}
          {canWrite && !own && (
            <>
              {field(
                'incident-downgrade-comment',
                t('incidents.downgrade.comment', 'Commentaire (obligatoire pour refuser)'),
                comment,
                setComment,
              )}
              <div className="flex gap-2.5">
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => answer('approve')}
                  className={btn}
                  style={btnStyle}
                >
                  {t('incidents.downgrade.approve', 'Approuver')}
                </button>
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => answer('reject')}
                  className={btn}
                  style={btnStyle}
                >
                  {t('incidents.downgrade.refuse', 'Refuser')}
                </button>
              </div>
            </>
          )}
        </>
      ) : (
        wanted && (
          <>
            <p className="m-0 text-[12px] text-ink-muted">
              {t(
                'incidents.downgrade.rule',
                'Baisser la sévérité demande un motif et l’accord d’une autre personne.',
              )}
            </p>
            {field(
              'incident-downgrade-reason',
              t('incidents.downgrade.reason', 'Motif du déclassement'),
              reason,
              setReason,
            )}
            <div className="flex gap-2.5">
              <button type="button" disabled={busy} onClick={send} className={btn} style={btnStyle}>
                {t('incidents.downgrade.send', 'Demander le déclassement')}
              </button>
              <button
                type="button"
                disabled={busy}
                onClick={onSettled}
                className={btn}
                style={btnStyle}
              >
                {t('incidents.downgrade.cancel', 'Annuler')}
              </button>
            </div>
          </>
        )
      )}

      {(peak ?? incident.severity) === 'critical' && (
        <p className="m-0 text-[12px] text-ink-muted">
          {t(
            'incidents.downgrade.obligation',
            'Le post-mortem reste obligatoire avant la clôture, même après un déclassement.',
          )}
        </p>
      )}
    </section>
  );
}
