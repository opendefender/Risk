// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The register's cells that are edited in place: status, owner, next review
// (#1966). The panel uses the same review picker.
//
// A cell sits in a row that opens the panel when it is pressed and that moves
// with the arrow keys, so a press or a key meant for the cell may not reach it.

import { useId, useState, type ReactNode } from 'react';
import { z } from 'zod';
import { useI18n } from '../../hooks/useI18n';
import { formatDate } from '../../i18n/format';
import type { Assignee } from '../../services/ownershipService';
import {
  Button,
  Field,
  Input,
  Listbox,
  Popover,
  type ListboxOption,
  type PopoverPlacement,
} from '../../shared/ds';
import { useEscapeLayer } from '../../shared/ds/useDismissableLayer';
import { UserAvatar } from '../../shared/UserAvatar';
import { firstReviewDay, fromDay, toDay } from './reviewDate';
import { memberName } from './riskMembers';
import type { UiRisk } from './riskMap';
import { PICKABLE_STATUSES, type RiskWriter } from './useRiskWrite';
import { RISK_STATUSES, type RiskStatusValue } from './riskViews';

const NO_OWNER = 'none';

/** The keys the table answers to (DataTable, onBodyKeyDown). */
const ROW_KEYS = new Set([
  'ArrowDown',
  'ArrowUp',
  'Home',
  'End',
  'PageDown',
  'PageUp',
  ' ',
  'Spacebar',
  'Enter',
  'Escape',
]);

/**
 * Keeps presses and keys of a control away from the row it sits in. Only the
 * keys of the row, and those the control has used: stopping them all would also
 * stop ⌘K and the other shortcuts of the app, which listen on the window.
 */
function CellShield({ children, className }: { children: ReactNode; className?: string }) {
  return (
    // Not a control: it only stops what its control has already handled.
    <div
      role="presentation"
      className={className}
      onClick={(e) => e.stopPropagation()}
      onKeyDown={(e) => {
        if (e.defaultPrevented || ROW_KEYS.has(e.key)) e.stopPropagation();
      }}
    >
      {children}
    </div>
  );
}

export function StatusPicker({
  r,
  writer,
  quiet = false,
  disabled = false,
  label,
  testId,
}: {
  r: UiRisk;
  writer: RiskWriter;
  quiet?: boolean;
  disabled?: boolean;
  /** Accessible name, where no visible label names it. */
  label?: string;
  testId: string;
}) {
  const { t } = useI18n();
  // Every status is listed, so the current one always reads; those that are a
  // decision of the lifecycle cannot be picked.
  const options: ListboxOption<RiskStatusValue>[] = RISK_STATUSES.map((s) => ({
    value: s,
    label: t(`riskRegister.status.${s}`),
    disabled: !PICKABLE_STATUSES.includes(s),
  }));
  return (
    <Listbox
      quiet={quiet}
      size="sm"
      value={r.statusValue}
      options={options}
      disabled={disabled}
      onChange={(v) => void writer.setStatus(r, v)}
      aria-label={label}
      data-testid={testId}
      className={
        quiet
          ? r.statusValue === 'open'
            ? 'text-[13px] font-medium'
            : 'text-[13px] [&:read-only:not(select)]:text-ink-soft'
          : undefined
      }
    />
  );
}

export function StatusCell({ r, writer }: { r: UiRisk; writer: RiskWriter }) {
  const { t } = useI18n();
  return (
    <CellShield className="-mx-2">
      <StatusPicker
        quiet
        r={r}
        writer={writer}
        label={t('riskRegister.cell.status', { risk: r.name })}
        testId={`cell-status-${r.id}`}
      />
    </CellShield>
  );
}

function ownerOptions(members: readonly Assignee[], unassigned: string): ListboxOption[] {
  return [
    { value: NO_OWNER, label: unassigned },
    ...members.map((m) => ({
      value: m.user_id,
      label: memberName(m),
      leading: (
        <UserAvatar userId={m.user_id} name={memberName(m)} hasAvatar={m.has_avatar} size={20} />
      ),
    })),
  ];
}

export function OwnerPicker({
  r,
  members,
  writer,
  quiet = false,
  disabled = false,
  label,
  testId,
}: {
  r: UiRisk;
  members: readonly Assignee[];
  writer: RiskWriter;
  quiet?: boolean;
  disabled?: boolean;
  /** Accessible name, where no visible label names it. */
  label?: string;
  testId: string;
}) {
  const { t } = useI18n();
  const options = ownerOptions(members, t('riskRegister.drawer.unassigned'));
  const known = !r.ownerId || options.some((o) => o.value === r.ownerId);
  // An owner who left the organization is still named, not shown as nobody.
  if (!known && r.ownerId) options.push({ value: r.ownerId, label: r.ownerName, disabled: true });
  // Older rows name their owner in free text, without an account.
  const freeText = !r.ownerId && !r.raw.assignee_id && r.ownerName !== '—' ? r.ownerName : '';
  return (
    <Listbox
      quiet={quiet}
      size="sm"
      value={r.ownerId ?? (freeText ? '' : NO_OWNER)}
      placeholder={freeText || undefined}
      options={options}
      disabled={disabled}
      onChange={(v) => void writer.setOwner(r, v === NO_OWNER ? null : v)}
      aria-label={label}
      data-testid={testId}
      className={quiet ? 'text-[13px] [&:read-only:not(select)]:text-ink-soft' : undefined}
    />
  );
}

export function OwnerCell({
  r,
  members,
  writer,
  others,
}: {
  r: UiRisk;
  members: readonly Assignee[];
  writer: RiskWriter;
  /** The other people on the risk, shown beside its owner. */
  others: ReactNode;
}) {
  const { t } = useI18n();
  return (
    <div className="flex min-w-0 items-center gap-1">
      <CellShield className="-ml-2 min-w-0 flex-1">
        <OwnerPicker
          quiet
          r={r}
          members={members}
          writer={writer}
          label={t('riskRegister.cell.owner', { risk: r.name })}
          testId={`cell-owner-${r.id}`}
        />
      </CellShield>
      {others}
    </div>
  );
}

/** The next review: a button that shows the date and opens a small form. */
export function ReviewPicker({
  r,
  writer,
  now,
  children,
  disabled = false,
  placement = 'bottom',
  testId,
}: {
  r: UiRisk;
  writer: RiskWriter;
  now: Date;
  /** The date as this place shows it. */
  children: ReactNode;
  disabled?: boolean;
  placement?: PopoverPlacement;
  testId: string;
}) {
  const { t, locale } = useI18n();
  const [open, setOpen] = useState(false);
  // Escape closes this form and leaves the panel under it open.
  useEscapeLayer(open, () => setOpen(false));
  const label = t('riskRegister.cell.review', { risk: r.name });
  const date = r.nextReviewAt
    ? formatDate(locale, r.nextReviewAt, { day: 'numeric', month: 'long', year: 'numeric' })
    : t('riskRegister.review.none');
  if (disabled) return <>{children}</>;
  return (
    <CellShield>
      <Popover
        open={open}
        onOpenChange={setOpen}
        placement={placement}
        label={label}
        // Over the panel too, whose layer is above an ordinary popover.
        className="z-tooltip w-64"
        trigger={
          <Button
            type="button"
            variant="ghost"
            size="sm"
            aria-label={t('riskRegister.cell.reviewOn', { label, date })}
            title={t('riskRegister.cell.edit')}
            data-testid={testId}
            className="-mx-2 justify-start rounded-md px-2 font-normal"
          >
            {children}
          </Button>
        }
      >
        <ReviewForm
          r={r}
          now={now}
          onSave={(at) => {
            setOpen(false);
            void writer.setReview(r, at);
          }}
          onCancel={() => setOpen(false)}
        />
      </Popover>
    </CellShield>
  );
}

function ReviewForm({
  r,
  now,
  onSave,
  onCancel,
}: {
  r: UiRisk;
  now: Date;
  onSave: (at: string | null) => void;
  onCancel: () => void;
}) {
  const { t } = useI18n();
  const id = useId();
  const first = firstReviewDay(now);
  const [day, setDay] = useState(toDay(r.nextReviewAt));
  const [error, setError] = useState('');

  const submit = () => {
    // Days are written year first, so comparing the text compares the dates.
    const parsed = z
      .string()
      .refine((v) => fromDay(v) !== null && v >= first)
      .safeParse(day);
    if (!parsed.success) {
      setError(t('riskRegister.review.invalid'));
      return;
    }
    onSave(fromDay(parsed.data));
  };

  return (
    <form
      className="grid gap-3"
      noValidate
      onSubmit={(e) => {
        e.preventDefault();
        submit();
      }}
    >
      <Field
        label={t('riskRegister.col.review')}
        htmlFor={id}
        message={error || undefined}
        status={error ? 'invalid' : 'default'}
      >
        <Input
          id={id}
          type="date"
          min={first}
          value={day}
          onChange={(e) => {
            setDay(e.target.value);
            setError('');
          }}
          data-testid="review-date"
        />
      </Field>
      <div className="flex flex-wrap items-center gap-2">
        <Button type="submit" size="sm" variant="primary" data-testid="review-save">
          {t('common.save')}
        </Button>
        {r.nextReviewAt ? (
          <Button
            type="button"
            size="sm"
            variant="ghost"
            onClick={() => onSave(null)}
            data-testid="review-clear"
          >
            {t('riskRegister.review.clear')}
          </Button>
        ) : (
          <Button type="button" size="sm" variant="ghost" onClick={onCancel}>
            {t('common.cancel')}
          </Button>
        )}
      </div>
    </form>
  );
}
