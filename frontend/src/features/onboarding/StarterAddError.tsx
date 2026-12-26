// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Why the chosen risks were not added (#1781). When the plan still has room for
// some of them, it says how many, so the reader knows what to untick.

import { useI18n } from '../../hooks/useI18n';
import { limitReachedOf, planCapErrorMessage } from '../billing/useEntitlements';

export function StarterAddError({ error }: { error: unknown }) {
  const { t, locale } = useI18n();
  const cap = limitReachedOf(error);
  const room = cap ? cap.limit - cap.used : 0;
  return (
    <p className="mt-4 text-[13px] text-danger-text" role="alert">
      {planCapErrorMessage(error, locale) ?? t('riskModel.addFailed')}
      {room > 0 && ` ${t('riskModel.roomLeft', { count: room })}`}
    </p>
  );
}
