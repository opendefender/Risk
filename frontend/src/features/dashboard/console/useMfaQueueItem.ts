// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The MFA source of the "To do" queue (OR26-03, #1333).

import { useState } from 'react';

import { useMFAStatus } from '../../auth/useMfa';
import { daysUntilDeadline, type MFAStatus } from '../../auth/mfaPolicyService';
import { MFA_DISMISS_EXIT_MS } from '../../auth/MFAEnrollmentBanner';
import { useI18n, type UseI18nReturn } from '../../../hooks/useI18n';
import { useExitTimer } from '../../../shared/ds';

/**
 * Session-scoped dismissal for the soft prompt.
 *
 * sessionStorage, not localStorage, and never consulted for anything the server
 * enforces. Writing something like `mfaSkipped = true` to durable storage would
 * be an invitation to mistake a UI preference for a security decision.
 */
const DISMISS_KEY = 'openrisk_mfa_banner_dismissed';

export type Tone = 'info' | 'warn' | 'critical';

interface Copy {
  title: string;
  detail: string;
  tone: Tone;
  dismissible: boolean;
}

/**
 * Maps the server's state to what the user reads.
 *
 * Every branch comes from `status.state` — the closed vocabulary the backend
 * ships — rather than from a role check or a date comparison done here. Two
 * implementations of "are they required?" is how the prompt and the guard end
 * up disagreeing, and the one the user believes is the wrong one.
 */
function copyFor(status: MFAStatus, t: UseI18nReturn['t']): Copy | null {
  const days = daysUntilDeadline(status);
  const key = (name: string) => `dashboard.queue.mfa.${name}`;

  switch (status.state) {
    case 'configured':
      return null;

    case 'recommended':
      return {
        tone: 'info',
        dismissible: true,
        title: t(key('recommendedTitle')),
        detail: t(key('recommendedDetail')),
      };

    case 'grace_active':
      return {
        tone: 'info',
        dismissible: false,
        title: days === null ? t(key('graceTitle')) : t(key('graceTitleDays'), { count: days }),
        detail: t(key('graceDetail')),
      };

    case 'grace_expiring': {
      const imminent = days === null || days <= 0;
      return {
        tone: 'warn',
        dismissible: false,
        title: imminent ? t(key('expiringTitle')) : t(key('expiringTitleDays'), { count: days }),
        detail: t(key(imminent ? 'expiringDetailImminent' : 'expiringDetail')),
      };
    }

    case 'required':
      return {
        tone: 'critical',
        dismissible: false,
        title: t(key('requiredTitle')),
        detail: t(key('requiredDetail')),
      };

    default:
      return null;
  }
}

/**
 * What the queue needs to know about MFA: whether there is a row, and whether
 * the state could be read at all. An unreadable state (a failed request, or a
 * server that omits the block) is an error, never "nothing to do": claiming a
 * security control is active when we do not know is the one failure mode a
 * security product cannot afford.
 */
export function useMfaQueueItem() {
  const { t } = useI18n();
  const { data: status, isLoading, isError, refetch } = useMFAStatus();
  const [dismissed, setDismissed] = useState(() => sessionStorage.getItem(DISMISS_KEY) === '1');

  const copy = status ? copyFor(status, t) : null;
  // Before the state is known, a dismissed session starts closed, so the
  // reminder does not flash back while it loads.
  const open = copy ? !(copy.dismissible && dismissed) : !dismissed;
  // #751 phase 4 — the dismissed row collapses (.or-collapse, index.css) over
  // --motion-exit before it leaves the DOM.
  const mounted = useExitTimer(open, MFA_DISMISS_EXIT_MS);

  return {
    state: status?.state,
    copy,
    mounted,
    closing: !open,
    isLoading,
    isError: isError || status === null,
    retry: () => void refetch(),
    dismiss: () => {
      sessionStorage.setItem(DISMISS_KEY, '1');
      setDismissed(true);
    },
  };
}

export type MfaQueueItem = ReturnType<typeof useMfaQueueItem>;
