// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { Button } from '../ds';
import { useI18n } from '../../hooks/useI18n';
import { formatDate } from '../../i18n/format';

interface DraftOfferProps {
  draft: { offered: { savedAt: string } | null; resume: () => void; discard: () => void };
  /** What the draft is, e.g. its title. */
  name: string;
  /** What the form shows meanwhile. */
  hint?: string;
  disabled?: boolean;
  testId: string;
}

/** The unfinished work of last time, at the top of its form (#1966, #2036). */
export function DraftOffer({ draft, name, hint, disabled, testId }: DraftOfferProps) {
  const { t, locale } = useI18n();
  if (!draft.offered) return null;
  return (
    <div
      role="region"
      aria-label={t('drafts.label')}
      className="grid gap-2.5 rounded-[10px] border border-border-default bg-surface-1 px-3.5 py-3"
      data-testid={testId}
    >
      <p className="m-0 text-[12.5px] text-ink">
        <span className="font-medium break-words">{name}</span>{' '}
        <span className="text-ink-muted">
          {t('drafts.savedAt', {
            date: formatDate(locale, draft.offered.savedAt, {
              day: 'numeric',
              month: 'long',
              hour: '2-digit',
              minute: '2-digit',
            }),
          })}
        </span>
        <span className="block text-ink-muted">{hint ?? t('drafts.hint')}</span>
      </p>
      <div className="flex flex-wrap gap-2">
        <Button
          type="button"
          size="sm"
          variant="secondary"
          onClick={draft.resume}
          disabled={disabled}
          data-testid={`${testId}-resume`}
        >
          {t('drafts.resume')}
        </Button>
        <Button
          type="button"
          size="sm"
          variant="ghost"
          onClick={draft.discard}
          disabled={disabled}
          data-testid={`${testId}-delete`}
        >
          {t('drafts.delete')}
        </Button>
      </div>
    </div>
  );
}
