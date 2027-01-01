// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The validation of a mitigation: who gave it, the button that gives it, or why
// this person cannot (#2001). The server decides; this only says so.

import { CircleCheck } from 'lucide-react';
import { useI18n } from '../../hooks/useI18n';
import { formatDate } from '../../i18n';
import { Button } from '../../shared/ds';
import { People } from '../../shared/people/People';
import { useMitigationStatus } from './useMitigationStatus';
import type { UiMiti } from './useMitigations';

export function MitigationValidate({ miti, canUpdate }: { miti: UiMiti; canUpdate: boolean }) {
  const { t, locale } = useI18n();
  const move = useMitigationStatus(miti.id);
  const v = miti.validation;

  if (miti.cancelled || !v) return null;

  if (v.validated) {
    return (
      <div
        className="mt-3 flex flex-wrap items-center gap-2 text-[13px] text-ink-soft"
        data-testid="mitigation-validated"
      >
        <CircleCheck size={15} className="text-success-text" aria-hidden="true" />
        <span>
          {t('mitigationValidation.validatedOn', {
            date: formatDate(locale, miti.approvedISO ?? ''),
          })}
        </span>
        {miti.approvedBy && (
          <People of={[{ id: miti.approvedBy }]} size={22} className="text-[13px] text-ink" />
        )}
      </div>
    );
  }

  if (v.blocker === 'not_submitted') {
    if (!canUpdate) return null;
    return (
      <div className="mt-3 flex flex-col items-start gap-2">
        <p className="m-0 text-[13px] text-ink-soft">{t('mitigationValidation.submitHint')}</p>
        <Button
          variant="primary"
          size="sm"
          loading={move.isPending}
          onClick={() => move.mutate('review')}
        >
          {t('mitigationValidation.submit')}
        </Button>
      </div>
    );
  }

  const offered = v.can_validate && canUpdate;
  return (
    <div className="mt-3 flex flex-col items-start gap-2" data-testid="mitigation-waiting">
      <p className="m-0 text-[13px] text-ink-soft">
        {t(
          offered
            ? 'mitigationValidation.validateHint'
            : v.blocker === 'steps_open'
              ? 'mitigationValidation.stepsOpen'
              : v.blocker === 'is_author'
                ? 'mitigationValidation.isAuthor'
                : 'mitigationValidation.waiting',
        )}
      </p>
      {offered && (
        <Button
          variant="primary"
          size="sm"
          loading={move.isPending}
          onClick={() => move.mutate('done')}
        >
          {t('mitigationValidation.validate')}
        </Button>
      )}
    </div>
  );
}
