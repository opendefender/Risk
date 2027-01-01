// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The entity timeline (W1-02 §17-§22).
//
// Newest first, cursor-paginated, and made of real events: the canonical audit
// trail plus the domain journals it cannot see (a score the worker recomputed
// outside any request, an incident's own log). Nothing here is derived from a
// timestamp on the record — "updated 2 hours ago" rendered from `updated_at` is
// exactly the fabricated history §17 forbids.

import {
  Clock,
  MessageSquare,
  Pencil,
  Plus,
  ShieldCheck,
  Trash2,
  UserCheck,
  Wrench,
} from 'lucide-react';
import type { LucideIcon } from 'lucide-react';
import { Button, ErrorState, SkeletonRows } from '../../../shared/ds';
import { EmptyState } from '../../../shared/EmptyState';
import { shortId } from './SummarySection';
import { useUIStrings } from '../../../shared/uiStrings';
import { useI18n, usePreferredDate } from '../../../hooks/useI18n';
import { auditSentence } from '../../governance/auditLabels';
import { timelineMessage } from '../../incidents/incidentMeta';
import type { EntityType, TimelineEvent, TimelineSourceName } from '../types';

const KIND_ICON: Record<string, { icon: LucideIcon; tone: string }> = {
  create: { icon: Plus, tone: 'var(--low)' },
  update: { icon: Pencil, tone: 'var(--text-soft)' },
  delete: { icon: Trash2, tone: 'var(--critical)' },
  mitigate: { icon: Wrench, tone: 'var(--accent)' },
  approve: { icon: ShieldCheck, tone: 'var(--low)' },
  reject: { icon: Trash2, tone: 'var(--critical)' },
  comment: { icon: MessageSquare, tone: 'var(--text-soft)' },
  assign: { icon: UserCheck, tone: 'var(--accent)' },
};

function iconFor(kind: string) {
  return KIND_ICON[kind] ?? { icon: Clock, tone: 'var(--fg-muted)' };
}

/** Where an event came from, said plainly. A reader who sees a score change with
 *  no actor should be able to tell it was a worker, not a missing name. */
const SOURCES: readonly TimelineSourceName[] = [
  'audit',
  'risk_history',
  'incident_timeline',
  'asset_snapshot',
];

interface Props {
  events: TimelineEvent[];
  isLoading: boolean;
  error: unknown;
  hasMore: boolean;
  isLoadingMore: boolean;
  onLoadMore: () => void;
  onRetry: () => void;
  /** Present on the tenant-wide feed, where an event's subject is not the
   *  entity you are already looking at. */
  onOpenTarget?: (type: EntityType, id: string) => void;
}

export function TimelineSection({
  events,
  isLoading,
  error,
  hasMore,
  isLoadingMore,
  onLoadMore,
  onRetry,
  onOpenTarget,
}: Props) {
  const L = useUIStrings();
  const { t, locale } = useI18n();
  const when = usePreferredDate();
  const sentence = (ev: TimelineEvent) =>
    ev.source === 'incident_timeline'
      ? timelineMessage(ev.summary, t)
      : auditSentence({ summary: ev.summary, action: ev.kind }, locale);
  if (isLoading) return <SkeletonRows rows={5} />;

  if (error) {
    return (
      <ErrorState
        title={L.ed_historyFailed}
        description={L.ed_restReadable}
        retryLabel={L.ed_retry}
        onRetry={onRetry}
      />
    );
  }

  if (events.length === 0) {
    return (
      <EmptyState
        variant="first-use"
        title={t('entityDrawer.activityEmpty')}
        description={t('entityDrawer.activityEmptyBody')}
      />
    );
  }

  return (
    <div className="flex flex-col gap-3">
      <ol className="relative flex flex-col gap-0" aria-label={t('entityDrawer.activityLabel')}>
        {events.map((ev, i) => {
          const { icon: Icon, tone } = iconFor(ev.kind);
          const last = i === events.length - 1;
          return (
            <li key={ev.id} className="relative flex gap-3 pb-4 last:pb-0">
              {/* The rail is decorative; the list semantics carry the order. */}
              {!last && (
                <span
                  aria-hidden
                  className="absolute left-[11px] top-6 bottom-0 w-px"
                  style={{ background: 'var(--border-subtle)' }}
                />
              )}
              <span
                aria-hidden
                className="relative z-1 mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-full border border-subtle bg-surface-2"
                style={{ color: tone }}
              >
                <Icon size={12} />
              </span>
              <div className="min-w-0 flex-1">
                <p className="text-sm text-fg-primary">{sentence(ev)}</p>
                <p className="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-2xs text-fg-muted">
                  <time dateTime={ev.occurred_at} className="font-mono tabular-nums">
                    {when.dateTime(ev.occurred_at)}
                  </time>
                  <span aria-hidden>·</span>
                  <span>
                    {ev.actor
                      ? ev.actor.email || ev.actor.label || shortId(ev.actor.id)
                      : t('entityDrawer.system')}
                  </span>
                  <span aria-hidden>·</span>
                  <span>
                    {SOURCES.includes(ev.source)
                      ? t(`entityDrawer.source.${ev.source}`)
                      : ev.source}
                  </span>
                </p>
                {ev.changes && ev.changes.length > 0 && (
                  <p className="mt-1 flex flex-wrap gap-1">
                    {ev.changes.map((c) => (
                      <span
                        key={c.field}
                        className="rounded-xs bg-surface-3 px-1.5 py-0.5 font-mono text-2xs text-fg-secondary"
                      >
                        {c.field}
                        {c.from || c.to ? `: ${c.from || '—'} → ${c.to || '—'}` : ''}
                      </span>
                    ))}
                  </p>
                )}
                {onOpenTarget && ev.target.type && (
                  <button
                    type="button"
                    onClick={() => onOpenTarget(ev.target.type as EntityType, ev.target.id)}
                    className="mt-1 text-2xs text-accent underline underline-offset-2 hover:opacity-80"
                  >
                    {t('entityDrawer.open')}
                  </button>
                )}
              </div>
            </li>
          );
        })}
      </ol>

      {hasMore && (
        <Button variant="secondary" size="sm" onClick={onLoadMore} loading={isLoadingMore}>
          {t('entityDrawer.more')}
        </Button>
      )}
    </div>
  );
}
