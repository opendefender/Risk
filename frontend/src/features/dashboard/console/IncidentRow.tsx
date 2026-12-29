// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The incident line of the "To do" queue (#901, #1333): the most severe
// critical or high incident still open, how long it has been running, and the
// way into its war room. ActionQueue decides who may see it.

import { useEffect, useState } from 'react';
import { Link } from 'react-router';
import { useI18n } from '../../../hooks/useI18n';
import { PRIORITY_CODE, incidentRef } from '../../incidents/incidentMeta';
import type { Incident } from '../../incidents/incidentService';
import { QueueRow } from './QueueRow';

export function IncidentRow({ incident }: { incident: Incident }) {
  const { t } = useI18n();
  const [now, setNow] = useState(() => Date.now());

  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 30_000);
    return () => clearInterval(timer);
  }, []);

  const mins = Math.max(0, Math.floor((now - new Date(incident.created_at).getTime()) / 60_000));
  const elapsed =
    mins < 60
      ? t('dashboard.incident.elapsedMin', { m: mins })
      : t('dashboard.incident.elapsed', {
          h: Math.floor(mins / 60),
          m: String(mins % 60).padStart(2, '0'),
        });

  return (
    <QueueRow
      data-testid="dash-incident-banner"
      tag={t('dashboard.queue.tag.incident')}
      tagClassName="text-danger-text"
      title={incident.title}
      detail={`${incidentRef(incident.id)} · ${PRIORITY_CODE[incident.severity]} · ${t(
        'dashboard.incident.running',
        { elapsed },
      )}`}
      actions={
        <Link
          to={`/incidents/${incident.id}/war-room`}
          className="inline-flex items-center h-(--control-h-sm) px-(--control-px-sm) rounded-full text-xs font-medium bg-accent-soft text-accent-strong transition hover:bg-surface-3 active:scale-[0.97] whitespace-nowrap"
        >
          {t('dashboard.incident.join')}
        </Link>
      }
    />
  );
}
