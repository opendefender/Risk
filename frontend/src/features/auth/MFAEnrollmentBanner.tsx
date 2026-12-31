// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// OR26-03 — the non-blocking MFA prompt, a row of the dashboard queue (#1333).
//
// This is what replaces the wall. Before, a privileged account met a QR code
// before it had seen a single screen; now it reaches the product and reads this
// instead. The row is an INVITATION, not a gate: the enforcement lives on the
// server (MFAPolicyGuard), and nothing this component does — including being
// dismissed — changes who is allowed in.
//
// Dismissal is therefore a purely cosmetic preference, and is deliberately
// SESSION-scoped rather than persisted: a recommendation you can silence
// forever is one nobody acts on, and a privileged account's countdown is not
// dismissible at all.

import { useState } from 'react';
import { X } from 'lucide-react';

import { MFAEnrollmentDialog } from './MFAEnrollmentDialog';
import { useI18n } from '../../hooks/useI18n';
import { Button } from '../../shared/ds';
import { QueueRow } from '../dashboard/console/QueueRow';
import type { MfaQueueItem, Tone } from '../dashboard/console/useMfaQueueItem';

/**
 * Matches --dur-fast (src/styles/primitives.css) — the dismiss collapse's
 * exit. Exported so a test can read the token from disk and assert this
 * literal hasn't drifted from it.
 */
export const MFA_DISMISS_EXIT_MS = 120;

const TAG_CLASS: Record<Tone, string> = {
  info: 'text-ink-soft',
  warn: 'text-warning-text',
  critical: 'text-danger-text',
};

export function MFAQueueRow({ item }: { item: MfaQueueItem }) {
  const { t } = useI18n();
  const [dialogOpen, setDialogOpen] = useState(false);
  const { copy, closing } = item;

  if (!copy) return null;

  return (
    <>
      <div data-open={!closing} className="or-collapse">
        {/* While collapsing out, the row keeps its pixels (so there is something
            to shrink) but drops what makes it findable and announced. */}
        <QueueRow
          // A deadline that has passed is an alert; a recommendation is a status.
          // Screen readers should interrupt for the first and not for the second.
          role={closing ? undefined : copy.tone === 'critical' ? 'alert' : 'status'}
          aria-live={closing ? undefined : copy.tone === 'critical' ? 'assertive' : 'polite'}
          aria-labelledby={closing ? undefined : 'mfa-banner-title'}
          aria-hidden={closing || undefined}
          data-testid={closing ? undefined : 'mfa-enrollment-banner'}
          data-mfa-state={item.state}
          className="overflow-hidden"
          tag={t('dashboard.queue.tag.security')}
          tagClassName={TAG_CLASS[copy.tone]}
          titleId="mfa-banner-title"
          title={copy.title}
          detail={copy.detail}
          actions={
            <>
              <Button variant="soft" size="sm" onClick={() => setDialogOpen(true)}>
                {t('dashboard.queue.mfa.cta')}
              </Button>
              {copy.dismissible && (
                <Button
                  variant="ghost"
                  size="sm"
                  icon={X}
                  onClick={item.dismiss}
                  aria-label={t('dashboard.queue.mfa.dismiss')}
                />
              )}
            </>
          }
        />
      </div>

      {dialogOpen && <MFAEnrollmentDialog onClose={() => setDialogOpen(false)} />}
    </>
  );
}
