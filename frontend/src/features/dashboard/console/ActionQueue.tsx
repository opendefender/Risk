// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// "To do" (#1333): everything on the dashboard that asks the member to act, in
// one short list above the figures, in a fixed order: the incident in progress,
// account security, then onboarding. An attack outranks a setup reminder.
//
// Each source fails alone: its rows are missing, the others stay, and one line
// inside the queue says what could not be read. With nothing to do and nothing
// failed, the queue is not rendered at all.

import { useI18n } from '../../../hooks/useI18n';
import { usePermissions } from '../../../hooks/usePermissions';
import { MFAQueueRow } from '../../auth/MFAEnrollmentBanner';
import { useIncidents } from '../../incidents/useIncidents';
import type { Incident } from '../../incidents/incidentService';
import { OnboardingQueueRow } from '../../onboarding/OnboardingChecklist';
import { bannerIncident } from './incidentPick';
import { IncidentRow } from './IncidentRow';
import { BlockSkeleton, Panel, PanelTitle } from './Panel';
import { useMfaQueueItem } from './useMfaQueueItem';
import { useOnboardingQueueItem } from './useOnboardingQueueItem';

interface IncidentSource {
  incident: Incident | undefined;
  isLoading: boolean;
  isError: boolean;
  retry: () => void;
}

const NO_INCIDENT_SOURCE: IncidentSource = {
  incident: undefined,
  isLoading: false,
  isError: false,
  retry: () => undefined,
};

export function ActionQueue() {
  const { can } = usePermissions();
  // A member who may not read incidents never requests them, so never sees an
  // error about them either.
  return can('incidents:read') ? <QueueWithIncidents /> : <Queue incidents={NO_INCIDENT_SOURCE} />;
}

function QueueWithIncidents() {
  const { incidents, isLoading, isError, refetch } = useIncidents({ limit: 50 });
  return (
    <Queue
      incidents={{
        incident: bannerIncident(incidents),
        isLoading,
        isError,
        retry: () => void refetch(),
      }}
    />
  );
}

function Queue({ incidents }: { incidents: IncidentSource }) {
  const { t } = useI18n();
  const mfa = useMfaQueueItem();
  const onboarding = useOnboardingQueueItem();

  // A dismissed reminder still collapsing out is on screen but no longer an item.
  const mfaListed = mfa.copy !== null && mfa.mounted;
  const count = [incidents.incident, mfa.copy && !mfa.closing, onboarding.state].filter(
    Boolean,
  ).length;

  const failed = [
    incidents.isError && { name: t('dashboard.queue.source.incidents'), retry: incidents.retry },
    mfa.isError && { name: t('dashboard.queue.source.mfa'), retry: mfa.retry },
    onboarding.isError && {
      name: t('dashboard.queue.source.onboarding'),
      retry: onboarding.retry,
    },
  ].filter((source) => source !== false);

  const loading = count === 0 && (incidents.isLoading || mfa.isLoading || onboarding.isLoading);
  const open = count > 0 || failed.length > 0 || loading;

  if (!open && !mfaListed) return null;

  return (
    // Collapses as a whole when the last item is dismissed, so no titled empty
    // box is left behind while that row animates out.
    <div className="or-collapse mb-4" data-open={open}>
      <Panel testId="dash-queue" className="overflow-hidden">
        <PanelTitle
          className="px-5 pt-3 pb-1"
          title={t('dashboard.queue.title')}
          aside={
            count > 0 ? (
              <span className="text-xs text-ink-muted">
                {t('dashboard.queue.count', { count })}
              </span>
            ) : undefined
          }
        />
        {loading && (
          <div className="px-5 pb-3" data-testid="dash-queue-loading">
            <BlockSkeleton lines={2} />
          </div>
        )}
        {(incidents.incident || mfaListed || onboarding.state) && (
          <ul className="list-none m-0 p-0 pb-1 [&>li]:relative [&>li+li]:before:absolute [&>li+li]:before:inset-x-5 [&>li+li]:before:top-0 [&>li+li]:before:h-px [&>li+li]:before:bg-border-subtle">
            {incidents.incident && (
              <li key="incident">
                <IncidentRow key={incidents.incident.id} incident={incidents.incident} />
              </li>
            )}
            {mfaListed && (
              <li key="mfa">
                <MFAQueueRow item={mfa} />
              </li>
            )}
            {onboarding.state && (
              <li key="onboarding">
                <OnboardingQueueRow state={onboarding.state} />
              </li>
            )}
          </ul>
        )}
        {failed.length > 0 && (
          <div
            role="status"
            data-testid="dash-queue-error"
            className="flex flex-wrap items-center gap-3 px-5 py-2 border-t border-border-subtle text-xs text-ink-soft"
          >
            <span className="flex-1 min-w-0">
              {t('dashboard.queue.loadError', {
                sources: failed.map((source) => source.name).join(', '),
              })}
            </span>
            <button
              type="button"
              onClick={() => failed.forEach((source) => source.retry())}
              className="font-medium text-accent-strong hover:underline"
            >
              {t('dashboard.retry')}
            </button>
          </div>
        )}
      </Panel>
    </div>
  );
}
