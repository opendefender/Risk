// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Accepting a risk from its sheet (#1985): four fields, and the server fills in
// the rest. <AcceptRiskDialog> asks, <AcceptancePending> shows who has to answer.

import { useState } from 'react';
import { useForm, useWatch } from 'react-hook-form';
import { Link } from 'react-router';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { toast } from 'sonner';
import { useI18n } from '../../hooks/useI18n';
import { formatDate } from '../../i18n/format';
import { apiErrorMessage } from '../../lib/apiError';
import { Button, Field, Listbox, Modal, Skeleton, Textarea } from '../../shared/ds';
import {
  useCancelAcceptance,
  useRequestAcceptance,
  useRiskAcceptance,
  type AcceptancePerson,
  type PendingAcceptance,
  type RiskAcceptance,
} from './useAcceptance';

const MAX_TEXT = 1000;
const DAY = { day: 'numeric', month: 'long', year: 'numeric' } as const;
const DURATIONS = [1, 3, 6, 12, 24, 36];
const FORM_ID = 'accept-risk-form';

const names = (people: readonly AcceptancePerson[]) => people.map((p) => p.name).join(', ');

export function AcceptRiskDialog({
  riskId,
  riskName,
  open,
  onClose,
}: {
  riskId: string;
  riskName: string;
  open: boolean;
  onClose: () => void;
}) {
  const { t } = useI18n();
  const acceptance = useRiskAcceptance(riskId, open);
  const request = useRequestAcceptance(riskId);
  const data = acceptance.data;
  const ready = Boolean(data && !data.blocker && !data.pending);

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={t('riskAcceptance.title')}
      subtitle={riskName}
      closeLabel={t('riskRegister.drawer.close')}
      dismissable={!request.isPending}
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={request.isPending}>
            {t('riskAcceptance.cancel')}
          </Button>
          {ready && (
            <Button type="submit" form={FORM_ID} variant="primary" loading={request.isPending}>
              {t('riskAcceptance.submit')}
            </Button>
          )}
        </>
      }
    >
      {acceptance.isLoading ? (
        <div className="flex flex-col gap-3" aria-busy="true">
          <Skeleton className="h-20 w-full" />
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-20 w-full" />
        </div>
      ) : !data ? (
        <p className="m-0 text-[13px] text-ink-soft" role="alert">
          {t('riskAcceptance.loadFailed')}{' '}
          <button
            type="button"
            onClick={() => void acceptance.refetch()}
            className="font-medium text-accent-strong hover:underline"
          >
            {t('riskRegister.retry')}
          </button>
        </p>
      ) : data.pending ? (
        <AcceptancePending pending={data.pending} />
      ) : data.blocker ? (
        <p className="m-0 text-[13px] text-ink" data-testid="acceptance-blocker">
          {t(`riskAcceptance.blocker.${data.blocker}`)}
        </p>
      ) : (
        <AcceptForm acceptance={data} request={request} onDone={onClose} />
      )}
    </Modal>
  );
}

function AcceptForm({
  acceptance,
  request,
  onDone,
}: {
  acceptance: RiskAcceptance;
  request: ReturnType<typeof useRequestAcceptance>;
  onDone: () => void;
}) {
  const { t, locale } = useI18n();
  const { max_months: max, candidates, circuit } = acceptance;
  const durations = [...new Set([...DURATIONS.filter((m) => m < max), max])];
  const text = z.string().trim().max(MAX_TEXT, t('riskAcceptance.tooLong'));
  const schema = z.object({
    reason: text.min(1, t('riskAcceptance.reasonRequired')),
    months: z.string().min(1, t('riskAcceptance.durationRequired')),
    measures: text,
    approver: z.string().refine((v) => candidates.length === 0 || v !== '', {
      message: t('riskAcceptance.approverRequired'),
    }),
  });
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: {
      reason: '',
      months: String(
        durations.includes(acceptance.default_months) ? acceptance.default_months : max,
      ),
      measures: '',
      approver: candidates[0]?.user_id ?? '',
    },
  });
  const { errors } = form.formState;
  const months = useWatch({ control: form.control, name: 'months' });
  const approver = useWatch({ control: form.control, name: 'approver' });
  const [today] = useState(() => new Date());
  const until = new Date(today);
  until.setMonth(until.getMonth() + Number(months));

  // The last step is the person chosen below; the steps before it are fixed.
  const before = candidates.length > 0 ? circuit.slice(0, -1) : circuit;

  const submit = form.handleSubmit(async (v) => {
    try {
      await request.mutateAsync({
        reason: v.reason,
        months: Number(v.months),
        compensating_measures: v.measures || undefined,
        proposed_approver_id: v.approver || undefined,
      });
      toast.success(t('riskAcceptance.sent'));
      onDone();
    } catch (err) {
      toast.error(apiErrorMessage(err) || t('riskAcceptance.failed'));
    }
  });

  return (
    <form id={FORM_ID} onSubmit={(e) => void submit(e)} className="flex flex-col gap-4" noValidate>
      <Field
        label={t('riskAcceptance.reason')}
        description={t('riskAcceptance.reasonHint')}
        message={errors.reason?.message}
        status={errors.reason ? 'invalid' : 'default'}
        required
      >
        <Textarea {...form.register('reason')} rows={3} />
      </Field>
      <Field
        label={t('riskAcceptance.duration')}
        description={t('riskAcceptance.durationHint', { date: formatDate(locale, until, DAY) })}
        message={errors.months?.message}
        status={errors.months ? 'invalid' : 'default'}
        required
      >
        <Listbox
          value={months}
          onChange={(v) => form.setValue('months', v, { shouldValidate: true })}
          options={durations.map((m) => ({
            value: String(m),
            label: t('riskAcceptance.months', { count: m }),
          }))}
          aria-label={t('riskAcceptance.duration')}
        />
      </Field>
      <Field
        label={t('riskAcceptance.measures')}
        description={t('riskAcceptance.measuresHint')}
        message={errors.measures?.message}
        status={errors.measures ? 'invalid' : 'default'}
      >
        <Textarea {...form.register('measures')} rows={2} />
      </Field>
      {candidates.length > 0 && (
        <Field
          label={t('riskAcceptance.approver')}
          description={
            before.length > 0
              ? t('riskAcceptance.approverAfter', { names: before.map(names).join(', ') })
              : t('riskAcceptance.approverHint')
          }
          message={errors.approver?.message}
          status={errors.approver ? 'invalid' : 'default'}
          required
        >
          <Listbox
            value={approver}
            onChange={(v) => form.setValue('approver', v, { shouldValidate: true })}
            options={candidates.map((c) => ({ value: c.user_id, label: c.name }))}
            aria-label={t('riskAcceptance.approver')}
          />
        </Field>
      )}
      {candidates.length === 0 && (
        <p className="m-0 text-[12.5px] text-ink-soft">
          {t('riskAcceptance.signers', { names: before.map(names).join(' · ') })}
        </p>
      )}
    </form>
  );
}

/** The request waiting on a risk: what was asked, and who has to answer. */
export function AcceptancePending({ pending }: { pending: PendingAcceptance }) {
  const { t, locale } = useI18n();
  const cancel = useCancelAcceptance();
  const withdraw = async () => {
    try {
      await cancel.mutateAsync(pending.id);
      toast.success(t('riskAcceptance.withdrawn'));
    } catch (err) {
      toast.error(apiErrorMessage(err) || t('riskAcceptance.withdrawFailed'));
    }
  };
  return (
    <div
      className="flex flex-col gap-2 text-[12.5px] text-ink-soft"
      data-testid="acceptance-pending"
    >
      <p className="m-0 font-medium text-ink">
        {t('riskAcceptance.pendingTitle', {
          name: pending.requested_by.name || t('riskClosure.formerMember'),
          date: formatDate(locale, pending.requested_at, DAY),
        })}
      </p>
      <p className="m-0 whitespace-pre-wrap break-words">{pending.reason}</p>
      <AcceptanceTerms months={pending.months} measures={pending.compensating_measures} />
      <p className="m-0">
        {pending.waiting_for.length > 0
          ? t('riskAcceptance.waitingFor', { names: names(pending.waiting_for) })
          : t('riskAcceptance.waitingForNobody')}
      </p>
      <div className="flex flex-wrap items-center gap-3">
        <Link
          to="/governance?tab=approvals"
          className="font-medium text-accent-strong hover:underline"
        >
          {t('riskAcceptance.openRequest')}
        </Link>
        {pending.can_cancel && (
          <Button
            variant="secondary"
            size="sm"
            loading={cancel.isPending}
            onClick={() => void withdraw()}
          >
            {t('riskAcceptance.withdraw')}
          </Button>
        )}
      </div>
    </div>
  );
}

/** What the approver is asked to agree to, on the sheet and in Governance. */
export function AcceptanceTerms({ months, measures }: { months?: number; measures?: string }) {
  const { t } = useI18n();
  return (
    <>
      {months ? (
        <p className="m-0">
          {t('riskAcceptance.termsDuration', {
            value: t('riskAcceptance.months', { count: months }),
          })}
        </p>
      ) : null}
      {measures ? (
        <p className="m-0 whitespace-pre-wrap break-words">
          {t('riskAcceptance.termsMeasures', { value: measures })}
        </p>
      ) : null}
    </>
  );
}
