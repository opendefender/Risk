// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// <ClosurePanel> — closing a risk whose treatment is not finished (#1965).
//
// The server says who may ask, who may approve and who has to be named first;
// this renders its answer. One of the owner and the CISO gives the reason, the
// other approves, and the risk stays open in between.

import { useEffect, useRef, useState } from 'react';
import { useForm, useWatch } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { toast } from 'sonner';
import { useAuthStore } from '../../hooks/useAuthStore';
import { useI18n } from '../../hooks/useI18n';
import { formatDate } from '../../i18n/format';
import { apiErrorMessage } from '../../lib/apiError';
import { Button, Field, Listbox, Skeleton, Textarea, cn } from '../../shared/ds';
import { formatScoreOf30 } from './riskFormat';
import {
  useDecideClosure,
  useRequestClosure,
  useRiskClosure,
  type ClosureDecisionInput,
  type ClosureRequest,
  type RiskClosure,
} from './useLifecycle';

const MAX_REASON = 1000;
const DAY = { day: 'numeric', month: 'long', year: 'numeric' } as const;

interface Props {
  riskId: string;
  onChanged?: () => void;
  className?: string;
  /** Raised each time the reader asks for this panel: brings it into view. */
  reveal?: number;
}

export function ClosurePanel({ riskId, onChanged, className, reveal = 0 }: Props) {
  const { t } = useI18n();
  const canUpdate = useAuthStore((s) => s.hasPermission('risks:update'));
  const { data, isLoading, isError, refetch } = useRiskClosure(riskId);
  const panelRef = useRef<HTMLDivElement>(null);
  const loaded = Boolean(data);

  useEffect(() => {
    if (reveal === 0 || !loaded) return;
    const panel = panelRef.current;
    panel?.scrollIntoView?.({ block: 'center' });
    (panel?.querySelector('textarea') ?? panel)?.focus({ preventScroll: true });
  }, [reveal, loaded]);

  if (isLoading) {
    return (
      <div className={className} aria-busy="true">
        <Skeleton className="h-16 w-full" />
      </div>
    );
  }
  if (isError || !data) {
    return (
      <p className={cn('m-0 text-[12.5px] text-ink-soft', className)} role="alert">
        {t('riskClosure.loadFailed')}{' '}
        <button
          type="button"
          onClick={() => void refetch()}
          className="font-medium text-accent-strong hover:underline"
        >
          {t('riskClosure.retry')}
        </button>
      </p>
    );
  }
  if (data.request?.status === 'approved') {
    return <ClosedSummary request={data.request} className={className} />;
  }
  if (!data.required) return null;
  return (
    <div
      ref={panelRef}
      tabIndex={-1}
      className={cn('flex flex-col gap-3 outline-none', className)}
      data-testid="closure-panel"
    >
      {data.request ? (
        <Pending riskId={riskId} closure={data} request={data.request} onChanged={onChanged} />
      ) : (
        <>
          <p className="m-0 text-[12.5px] text-ink-soft">{t('riskClosure.intro')}</p>
          {data.blocker_text ? (
            <p className="m-0 text-[12.5px] font-medium text-ink" data-testid="closure-blocker">
              {data.blocker_text}
            </p>
          ) : data.can_request && canUpdate ? (
            <RequestForm riskId={riskId} closure={data} />
          ) : (
            <p className="m-0 text-[12.5px] text-ink-muted">{t('riskClosure.onlyParties')}</p>
          )}
        </>
      )}
    </div>
  );
}

function RequestForm({ riskId, closure }: { riskId: string; closure: RiskClosure }) {
  const { t } = useI18n();
  const request = useRequestClosure(riskId);
  const needsSecond = closure.needs_second_approver;
  const schema = z.object({
    reason: z
      .string()
      .trim()
      .min(1, t('riskClosure.reasonRequired'))
      .max(MAX_REASON, t('riskClosure.reasonTooLong')),
    second: z.string().refine((v) => !needsSecond || v !== '', {
      message: t('riskClosure.secondApproverRequired'),
    }),
  });
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: { reason: '', second: '' },
  });
  const { errors } = form.formState;
  const second = useWatch({ control: form.control, name: 'second' });

  if (needsSecond && closure.candidates.length === 0) {
    return <p className="m-0 text-[12.5px] font-medium text-ink">{t('riskClosure.noCandidate')}</p>;
  }

  const submit = form.handleSubmit(async (v) => {
    try {
      await request.mutateAsync({
        reason: v.reason,
        ...(needsSecond ? { second_approver_id: v.second } : {}),
      });
      toast.success(t('riskClosure.requested'));
    } catch (err) {
      toast.error(apiErrorMessage(err) || t('riskClosure.failed'));
    }
  });

  return (
    <form onSubmit={(e) => void submit(e)} className="flex flex-col gap-3" noValidate>
      <Field
        label={t('riskClosure.reason')}
        description={t('riskClosure.reasonHint')}
        message={errors.reason?.message}
        status={errors.reason ? 'invalid' : 'default'}
        required
      >
        <Textarea {...form.register('reason')} rows={3} />
      </Field>
      {needsSecond && (
        <Field
          label={t('riskClosure.secondApprover')}
          description={t('riskClosure.secondApproverHint')}
          message={errors.second?.message}
          status={errors.second ? 'invalid' : 'default'}
          required
        >
          <Listbox
            value={second}
            onChange={(v) => form.setValue('second', v, { shouldValidate: true })}
            placeholder={t('riskClosure.secondApproverPlaceholder')}
            options={closure.candidates.map((c) => ({ value: c.user_id, label: c.name }))}
            aria-label={t('riskClosure.secondApprover')}
          />
        </Field>
      )}
      <Button
        type="submit"
        variant="primary"
        size="sm"
        className="self-start"
        loading={request.isPending}
      >
        {t('riskClosure.submit')}
      </Button>
    </form>
  );
}

const DONE: Record<ClosureDecisionInput['decision'], string> = {
  approve: 'riskClosure.approved',
  reject: 'riskClosure.rejected',
  withdraw: 'riskClosure.withdrawn',
};

function Pending({
  riskId,
  closure,
  request,
  onChanged,
}: {
  riskId: string;
  closure: RiskClosure;
  request: ClosureRequest;
  onChanged?: () => void;
}) {
  const { t, locale } = useI18n();
  const decide = useDecideClosure(riskId);
  const [comment, setComment] = useState('');

  const run = async (decision: ClosureDecisionInput['decision']) => {
    try {
      await decide.mutateAsync({
        request_id: request.id,
        decision,
        comment: comment.trim() || undefined,
      });
      toast.success(t(DONE[decision]));
      if (decision === 'approve') onChanged?.();
    } catch (err) {
      toast.error(apiErrorMessage(err) || t('riskClosure.failed'));
    }
  };
  const doing = decide.isPending ? decide.variables?.decision : undefined;

  return (
    <>
      <div className="text-[12.5px] text-ink-soft">
        <p className="m-0 font-medium text-ink">
          {t('riskClosure.pendingTitle', {
            name: request.requested_by.name || t('riskClosure.formerMember'),
            date: formatDate(locale, request.requested_at, DAY),
          })}
        </p>
        <p className="m-0 mt-1 whitespace-pre-wrap break-words">{request.reason}</p>
      </div>
      {closure.can_decide ? (
        <>
          <Field label={t('riskClosure.comment')}>
            <Textarea
              value={comment}
              onChange={(e) => setComment(e.target.value)}
              maxLength={MAX_REASON}
              rows={2}
            />
          </Field>
          <div className="flex flex-wrap gap-2">
            <Button
              variant="primary"
              size="sm"
              disabled={decide.isPending}
              loading={doing === 'approve'}
              onClick={() => void run('approve')}
            >
              {t('riskClosure.approve')}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              disabled={decide.isPending}
              loading={doing === 'reject'}
              onClick={() => void run('reject')}
            >
              {t('riskClosure.reject')}
            </Button>
          </div>
        </>
      ) : (
        <p className="m-0 text-[12.5px] text-ink-muted">
          {t('riskClosure.waitingFor', { names: closure.approvers.map((a) => a.name).join(', ') })}
        </p>
      )}
      {closure.can_withdraw && (
        <Button
          variant="secondary"
          size="sm"
          className="self-start"
          disabled={decide.isPending}
          loading={doing === 'withdraw'}
          onClick={() => void run('withdraw')}
        >
          {t('riskClosure.withdraw')}
        </Button>
      )}
    </>
  );
}

function ClosedSummary({ request, className }: { request: ClosureRequest; className?: string }) {
  const { t, locale } = useI18n();
  const signed = (who: { name: string } | undefined, at: string | undefined) =>
    t('riskClosure.onDate', {
      name: who?.name || t('riskClosure.formerMember'),
      date: at ? formatDate(locale, at, DAY) : '—',
    });
  const rows: [string, string][] = [
    [t('riskClosure.reason'), request.reason],
    [t('riskClosure.requestedBy'), signed(request.requested_by, request.requested_at)],
    [t('riskClosure.approvedBy'), signed(request.decided_by, request.decided_at)],
  ];
  if (request.score_at_closure !== undefined) {
    rows.push([t('riskClosure.score'), formatScoreOf30(locale, request.score_at_closure)]);
  }
  return (
    <section
      className={cn('rounded-xl border border-border-subtle p-3.5', className)}
      data-testid="closure-summary"
    >
      <h3 className="m-0 text-[13px] font-medium text-ink">{t('riskClosure.closedTitle')}</h3>
      <dl className="m-0 mt-2 space-y-1.5 text-[12.5px]">
        {rows.map(([label, value]) => (
          <div key={label}>
            <dt className="text-ink-muted">{label}</dt>
            <dd className="m-0 whitespace-pre-wrap break-words text-ink">{value}</dd>
          </div>
        ))}
      </dl>
    </section>
  );
}
