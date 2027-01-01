// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Cancelling a mitigation takes a reason (#1965): a plan cancelled without one
// keeps its risk from being marked treated.

import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { z } from 'zod';
import { toast } from 'sonner';
import { useI18n } from '../../hooks/useI18n';
import { useInvalidateScores } from '../../hooks/useScore';
import { apiErrorMessage } from '../../lib/apiError';
import { mitigationService } from '../../services/mitigationService';
import { Button, Field, Textarea } from '../../shared/ds';
import type { UiMiti } from './useMitigations';

export function MitigationCancel({ miti, canUpdate }: { miti: UiMiti; canUpdate: boolean }) {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);

  if (miti.cancelled && miti.cancelReason) {
    return (
      <p className="m-0 mt-3 text-[13px] text-ink-soft" data-testid="mitigation-cancelled">
        <span className="font-medium text-ink">{t('mitigationCancel.cancelled')}</span>
        {' · '}
        <span className="whitespace-pre-wrap break-words">{miti.cancelReason}</span>
      </p>
    );
  }
  if (miti.cancelled) {
    return (
      <div className="mt-3 flex flex-col gap-3">
        <p className="m-0 text-[13px] text-ink-soft">{t('mitigationCancel.noReason')}</p>
        {canUpdate && <ReasonForm miti={miti} submitLabel={t('mitigationCancel.saveReason')} />}
      </div>
    );
  }
  if (!canUpdate) return null;
  return (
    <div className="mt-3">
      {open ? (
        <ReasonForm
          miti={miti}
          submitLabel={t('mitigationCancel.confirm')}
          onBack={() => setOpen(false)}
        />
      ) : (
        <Button variant="secondary" size="sm" onClick={() => setOpen(true)}>
          {t('mitigationCancel.open')}
        </Button>
      )}
    </div>
  );
}

function ReasonForm({
  miti,
  submitLabel,
  onBack,
}: {
  miti: UiMiti;
  submitLabel: string;
  onBack?: () => void;
}) {
  const { t, locale } = useI18n();
  const qc = useQueryClient();
  const schema = z.object({
    reason: z
      .string()
      .trim()
      .min(1, t('mitigationCancel.reasonRequired'))
      .max(1000, t('mitigationCancel.reasonTooLong')),
  });
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: { reason: '' },
  });
  const invalidateScores = useInvalidateScores();
  const cancel = useMutation({
    retry: false,
    mutationFn: (reason: string) => mitigationService.cancel(miti.id, reason, locale),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['mitigations'] });
      void qc.invalidateQueries({ queryKey: ['risks'] });
      invalidateScores();
      toast.success(t('mitigationCancel.done'));
    },
    onError: (err) => toast.error(apiErrorMessage(err) || t('mitigationCancel.failed')),
  });
  const error = form.formState.errors.reason?.message;

  return (
    <form
      onSubmit={(e) => void form.handleSubmit((v) => cancel.mutate(v.reason))(e)}
      className="flex flex-col gap-3"
      noValidate
    >
      <Field
        label={t('mitigationCancel.reason')}
        description={t('mitigationCancel.reasonHint')}
        message={error}
        status={error ? 'invalid' : 'default'}
        required
      >
        <Textarea {...form.register('reason')} rows={2} />
      </Field>
      <div className="flex gap-2">
        <Button type="submit" variant="primary" size="sm" loading={cancel.isPending}>
          {submitLabel}
        </Button>
        {onBack && (
          <Button variant="secondary" size="sm" onClick={onBack} disabled={cancel.isPending}>
            {t('mitigationCancel.back')}
          </Button>
        )}
      </div>
    </form>
  );
}
