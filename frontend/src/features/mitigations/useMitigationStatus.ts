// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Moving a mitigation, and validating it. "Done" is never written: a plan is
// finished once somebody other than its author validates it (#2001).

import { useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { useI18n } from '../../hooks/useI18n';
import { apiErrorMessage } from '../../lib/apiError';
import { mitigationService, type BoardStatus } from '../../services/mitigationService';
import type { Column } from './useMitigations';

const COL_TO_STATUS: Record<Exclude<Column, 'done'>, BoardStatus> = {
  todo: 'PLANNED',
  progress: 'IN_PROGRESS',
  review: 'REVIEW',
};

/** Moves a plan to a column; "done" validates it. */
export function useMitigationStatus(id: string) {
  const { t, locale } = useI18n();
  const qc = useQueryClient();
  return useMutation({
    retry: false,
    mutationFn: (to: Column) =>
      to === 'done'
        ? mitigationService.validate(id, locale)
        : mitigationService.setStatus(id, COL_TO_STATUS[to], locale),
    onSuccess: (_, to) => {
      toast.success(
        t(
          to === 'done'
            ? 'mitigationValidation.validatedToast'
            : to === 'review'
              ? 'mitigationValidation.submittedToast'
              : 'mitigationValidation.statusToast',
        ),
      );
    },
    onError: (err) => toast.error(apiErrorMessage(err) || t('mitigationValidation.failed')),
    // Refused or not: a refusal often means the plan moved meanwhile.
    onSettled: () => {
      void qc.invalidateQueries({ queryKey: ['mitigations'] });
      void qc.invalidateQueries({ queryKey: ['risks'] });
      void qc.invalidateQueries({ queryKey: ['action-center'] });
    },
  });
}
