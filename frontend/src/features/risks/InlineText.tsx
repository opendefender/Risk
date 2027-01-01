// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// A text edited where it is read: the title and the scenario of a risk (#1966).
//
// Press it to write. Leaving the field saves, Escape gives up and keeps the panel
// open. Enter saves a one-line text; on several lines it is Ctrl or ⌘ + Enter. A
// text the rule refuses stays open with the reason; if the panel closes on it, a
// message says it was not saved.

import { useEffect, useId, useRef, useState, type KeyboardEvent, type ReactNode } from 'react';
import { toast } from 'sonner';
import type { ZodType } from 'zod';
import { useI18n } from '../../hooks/useI18n';
import { Input, Textarea } from '../../shared/ds';
import { useEscapeLayer } from '../../shared/ds/useDismissableLayer';

interface InlineTextProps {
  value: string;
  /** Names the field: "Title", "Scenario". */
  label: string;
  schema: ZodType<string>;
  /** Resolves to false when the server refused: the text stays in the field. */
  onSave: (value: string) => Promise<boolean>;
  multiline?: boolean;
  readOnly?: boolean;
  /** Shown when there is no text yet. */
  empty?: ReactNode;
  testId: string;
}

export function InlineText({
  value,
  label,
  schema,
  onSave,
  multiline = false,
  readOnly = false,
  empty,
  testId,
}: InlineTextProps) {
  const { t } = useI18n();
  const hintId = useId();
  const errorId = useId();
  const triggerRef = useRef<HTMLButtonElement>(null);
  const [draft, setDraft] = useState<string | null>(null);
  // The text when writing began: the risk can be reloaded meanwhile, and leaving
  // the field untouched must not write the older text back.
  const start = useRef('');
  const [error, setError] = useState('');
  // Enter saves and then the field goes away, which blurs it: save once.
  const busy = useRef(false);
  const refocusTrigger = useRef(false);
  const editing = draft !== null;

  const stop = (refocus: boolean) => {
    setDraft(null);
    setError('');
    refocusTrigger.current = refocus;
  };
  // The text is a button again only after the render that drops the field.
  useEffect(() => {
    if (editing || !refocusTrigger.current) return;
    refocusTrigger.current = false;
    triggerRef.current?.focus({ preventScroll: true });
  }, [editing]);
  useEscapeLayer(editing, () => stop(true));

  const save = async (refocus: boolean) => {
    if (draft === null || busy.current) return;
    if (draft.trim() === start.current.trim()) {
      stop(refocus);
      return;
    }
    const parsed = schema.safeParse(draft.trim());
    if (!parsed.success) {
      setError(parsed.error.issues[0]?.message ?? '');
      return;
    }
    busy.current = true;
    const saved = await onSave(parsed.data);
    busy.current = false;
    if (saved) stop(refocus);
  };

  // The panel can close, or change tab, while the field is open. What was typed
  // is saved then too, when it is valid.
  const leaving = useRef<() => void>(() => undefined);
  useEffect(() => {
    leaving.current = () => {
      if (draft === null || busy.current || draft.trim() === start.current.trim()) return;
      const parsed = schema.safeParse(draft.trim());
      if (parsed.success) void onSave(parsed.data);
      else
        toast.error(t('riskRegister.cell.notSaved', { field: label }), {
          description: parsed.error.issues[0]?.message,
        });
    };
  });
  useEffect(() => () => leaving.current(), []);

  if (!editing) {
    const shown = value || empty;
    if (readOnly) return <>{shown}</>;
    return (
      <>
        <button
          ref={triggerRef}
          type="button"
          onClick={() => {
            start.current = value;
            setDraft(value);
          }}
          aria-describedby={hintId}
          title={t('riskRegister.cell.edit')}
          data-testid={testId}
          className="-mx-2 -my-1 w-[calc(100%+1rem)] cursor-text whitespace-pre-line rounded-md border border-transparent px-2 py-1 text-left transition-colors hover:border-border-default hover:bg-surface-2"
          style={{ font: 'inherit', letterSpacing: 'inherit', color: 'inherit' }}
        >
          {shown}
        </button>
        <span id={hintId} hidden>
          {t('riskRegister.cell.edit')}
        </span>
      </>
    );
  }

  const shared = {
    value: draft,
    autoFocus: true,
    'aria-label': label,
    'aria-invalid': error ? true : undefined,
    'aria-describedby': error ? errorId : undefined,
    onChange: (e: { target: { value: string } }) => {
      setDraft(e.target.value);
      setError('');
    },
    onBlur: () => void save(false),
    onKeyDown: (e: KeyboardEvent) => {
      if (e.key !== 'Enter' || (multiline && !(e.ctrlKey || e.metaKey))) return;
      e.preventDefault();
      void save(true);
    },
    'data-testid': `${testId}-input`,
  };
  return (
    <span className="block">
      {multiline ? <Textarea {...shared} rows={5} /> : <Input {...shared} />}
      <span
        id={errorId}
        role={error ? 'alert' : undefined}
        className={`mt-2 block font-sans text-[11.5px] font-normal leading-normal tracking-normal ${error ? 'text-danger-text' : 'text-ink-muted'}`}
      >
        {error || t(multiline ? 'riskRegister.cell.hintLines' : 'riskRegister.cell.hintLine')}
      </span>
    </span>
  );
}
