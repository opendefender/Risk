// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// <LinkedIncidents> (#1933): the incidents that name a risk or an asset, on
// that record's own sheet. A risk owner learns here that their risk has
// materialised; before, nothing on the risk said so.

import { Link } from 'react-router';
import { useQuery } from '@tanstack/react-query';
import { RotateCw, Siren } from 'lucide-react';
import { useAuthStore } from '../../hooks/useAuthStore';
import { useI18n } from '../../hooks/useI18n';
import { useUIStore } from '../../store/uiStore';
import { Skeleton } from '../../shared/ds/States';
import { incidentService, type IncidentListParams } from './incidentService';
import { incidentRef, sevMeta, statusMeta } from './incidentMeta';

/** One sheet shows at most this many; the register holds the rest. */
const LINKED_LIMIT = 20;

export function LinkedIncidents({
  filter,
  className = '',
}: {
  filter: Pick<IncidentListParams, 'risk_id' | 'asset_id'>;
  className?: string;
}) {
  const { t } = useI18n();
  const lang = useUIStore((s) => s.lang);
  const canRead = useAuthStore((s) => s.hasPermission('incidents:read'));
  const q = useQuery({
    queryKey: ['incidents', 'linked', filter],
    queryFn: () => incidentService.list({ ...filter, limit: LINKED_LIMIT }),
    enabled: canRead,
  });

  // The register needs incidents:read: without it the API refuses, and a retry
  // button would offer something that cannot work.
  if (!canRead) {
    return (
      <p className={`m-0 text-[12.5px] text-ink-muted ${className}`}>
        {t('incidents.linked.noAccess')}
      </p>
    );
  }

  if (q.isPending) {
    return (
      <div className={`flex flex-col gap-1.5 ${className}`} aria-busy="true">
        <span className="sr-only">
          {t('incidents.linked.loading', 'Chargement des incidents…')}
        </span>
        <Skeleton className="h-[26px] w-3/4 rounded-lg" />
        <Skeleton className="h-[26px] w-1/2 rounded-lg" />
      </div>
    );
  }
  if (q.isError) {
    return (
      <p role="alert" className={`m-0 text-[12.5px] text-ink-muted ${className}`}>
        {t('incidents.linked.error', 'Les incidents n’ont pas pu être chargés.')}{' '}
        <button
          type="button"
          onClick={() => void q.refetch()}
          className="inline-flex items-center gap-1 font-medium text-accent-strong hover:underline"
        >
          <RotateCw size={12} aria-hidden /> {t('incidents.declare.retry', 'Réessayer')}
        </button>
      </p>
    );
  }
  const incidents = q.data?.incidents ?? [];
  if (incidents.length === 0) {
    return (
      <p className={`m-0 text-[12.5px] text-ink-muted ${className}`}>
        {t('incidents.linked.empty', 'Aucun incident relié.')}
      </p>
    );
  }
  return (
    <ul
      className={`m-0 p-0 list-none flex flex-col gap-1.5 ${className}`}
      data-testid="linked-incidents"
    >
      {incidents.map((inc) => {
        const sev = sevMeta(inc.severity);
        const st = statusMeta(inc.status);
        const ref = incidentRef(inc.id);
        return (
          <li key={inc.id}>
            <Link
              to={`/incidents/${inc.id}/war-room`}
              aria-label={t('incidents.linked.open', { ref })}
              className="flex items-center gap-2 px-2.5 py-1.5 rounded-lg border border-border-default bg-surface-2 hover:border-border-strong"
            >
              <Siren size={13} aria-hidden style={{ color: sev.color }} />
              <span className="mono text-[11.5px] font-medium text-ink-muted">{ref}</span>
              <span className="flex-1 min-w-0 truncate text-[12.5px] text-ink">{inc.title}</span>
              <span className="text-[11px] font-medium" style={{ color: sev.color }}>
                {lang === 'fr' ? sev.fr : sev.en}
              </span>
              <span className="text-[11px] text-ink-soft">{lang === 'fr' ? st.fr : st.en}</span>
            </Link>
          </li>
        );
      })}
    </ul>
  );
}
