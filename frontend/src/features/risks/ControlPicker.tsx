// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Choosing the control a risk is linked to (#1976): one search box over every
// imported framework, the controls close to the risk first, one click to pick.
//
// The list comes from GET /compliance/frameworks?imported=true, never from a
// fixed array. A whole framework can still be picked: "this relates to ISO 27001,
// the clause is not chosen yet" is an honest answer.

import { useId, useMemo, useRef, useState, type KeyboardEvent, type ReactNode } from 'react';
import { BookOpen, Check, Plus, Search } from 'lucide-react';
import { Button } from '../../shared/ds';
import { controlClasses } from '../../shared/ds/fieldContext';
import { useI18n } from '../../hooks/useI18n';
import { fold, searchControls, suggestControls, type ControlOption } from './controlSearch';
import { useImportedControls } from './useTaxonomy';

export interface MappingDraft {
  framework_id: string;
  control_id?: string | null;
  /** Display only: what the chip shows before the server echoes it back. */
  label: string;
}

export const mappingKey = (m: { framework_id: string; control_id?: string | null }) =>
  `${m.framework_id}:${m.control_id ?? ''}`;

const MAX_ROWS = 30;
const FIRST_ROWS = 6;

interface Props {
  /** The risk's own words, for the suggestions. */
  about: string;
  /** Already linked or already picked, as `mappingKey`. */
  taken: ReadonlySet<string>;
  onPick: (draft: MappingDraft) => void;
  onImportFramework?: () => void;
  disabled?: boolean;
  autoFocus?: boolean;
}

export function ControlPicker({
  about,
  taken,
  onPick,
  onImportFramework,
  disabled,
  autoFocus,
}: Props) {
  const { t } = useI18n();
  const id = useId();
  const root = useRef<HTMLDivElement>(null);
  const [query, setQuery] = useState('');
  const { frameworks, options, isLoading, isError, refetch } = useImportedControls();

  const searching = query.trim() !== '';
  const suggested = useMemo(() => suggestControls(options, about), [options, about]);
  const found = useMemo(() => searchControls(options, query), [options, query]);

  if (isLoading) {
    return (
      <div className="space-y-2" aria-busy="true" data-testid="control-picker-loading">
        <div className="or-skeleton h-10 rounded-xl" />
        <div className="or-skeleton h-24 rounded-xl" />
      </div>
    );
  }

  if (isError) {
    return (
      <p className="m-0 text-[13px] text-ink-muted">
        {t('controlLink.loadError')}{' '}
        <button
          type="button"
          onClick={refetch}
          className="font-medium text-accent-strong hover:underline"
        >
          {t('controlLink.retry')}
        </button>
      </p>
    );
  }

  // Nothing to link to yet: say so and offer the way out.
  if (frameworks.length === 0) {
    return (
      <div className="rounded-xl border border-dashed border-border p-4 text-center">
        <p className="m-0 text-[13px] font-medium text-ink">{t('controlLink.noFramework')}</p>
        <p className="mx-auto mb-3 mt-1 max-w-[46ch] text-xs text-ink-muted">
          {t('controlLink.noFrameworkBody')}
        </p>
        {onImportFramework ? (
          <Button
            variant="secondary"
            size="sm"
            icon={BookOpen}
            onClick={onImportFramework}
            disabled={disabled}
          >
            {t('controlLink.import')}
          </Button>
        ) : null}
      </div>
    );
  }

  // Arrows walk from the box through the rows; Enter in the box must not submit
  // the form the picker sits in.
  const onKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    const inBox = e.target instanceof HTMLInputElement;
    if (e.key === 'Enter' && inBox) e.preventDefault();
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return;
    const stops = Array.from(
      root.current?.querySelectorAll<HTMLElement>('input, [data-control-row]') ?? [],
    );
    const at = stops.indexOf(e.target as HTMLElement);
    const next = stops[at + (e.key === 'ArrowDown' ? 1 : -1)];
    if (at < 0 || !next) return;
    e.preventDefault();
    next.focus();
  };

  const row = (o: ControlOption) => {
    const draft = {
      framework_id: o.framework.id,
      control_id: o.control.id,
      label: `${o.framework.name} · ${o.control.reference_code}`,
    };
    return (
      <PickRow
        key={o.control.id}
        code={o.control.reference_code}
        name={o.control.name}
        note={o.framework.name}
        taken={taken.has(mappingKey(draft))}
        takenLabel={t('controlLink.already')}
        disabled={disabled}
        onPick={() => onPick(draft)}
      />
    );
  };

  const shown = searching
    ? found.slice(0, MAX_ROWS)
    : suggested.length > 0
      ? suggested
      : options.slice(0, FIRST_ROWS);
  const wholes = searching
    ? frameworks.filter((f) => fold(f.name).includes(fold(query.trim())))
    : frameworks;

  return (
    <div ref={root} onKeyDown={onKeyDown} data-testid="control-picker">
      <div className="relative">
        <Search
          size={15}
          aria-hidden="true"
          className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-ink-muted"
        />
        <input
          id={id}
          type="search"
          autoComplete="off"
          autoFocus={autoFocus}
          value={query}
          disabled={disabled}
          onChange={(e) => setQuery(e.target.value)}
          aria-label={t('controlLink.search')}
          placeholder={t('controlLink.search')}
          className={controlClasses('default', 'h-(--control-h-md) pl-9 text-sm')}
        />
      </div>
      <p className="sr-only" role="status">
        {searching ? t('controlLink.results', { count: found.length }) : ''}
      </p>

      <div className="mt-2 max-h-72 overflow-y-auto rounded-xl border border-border-subtle bg-surface-1">
        {searching && found.length === 0 && wholes.length === 0 ? (
          <p className="m-0 px-3 py-4 text-[13px] text-ink-muted">
            {t('controlLink.noResult', { query: query.trim() })}
          </p>
        ) : null}
        {shown.length > 0 ? (
          <Group
            title={
              !searching && suggested.length > 0 ? t('controlLink.suggested') : t('controlLink.all')
            }
          >
            {shown.map(row)}
          </Group>
        ) : null}
        {searching && found.length > MAX_ROWS ? (
          <p className="m-0 px-3 py-2 text-xs text-ink-muted">
            {t('controlLink.more', { shown: MAX_ROWS, total: found.length })}
          </p>
        ) : null}
        {wholes.length > 0 ? (
          <Group title={t('controlLink.frameworks')}>
            {wholes.map((f) => {
              const draft = { framework_id: f.id, control_id: null, label: f.name };
              return (
                <PickRow
                  key={f.id}
                  name={f.name}
                  note={t('controlLink.wholeFramework')}
                  taken={taken.has(mappingKey(draft))}
                  takenLabel={t('controlLink.already')}
                  disabled={disabled}
                  onPick={() => onPick(draft)}
                />
              );
            })}
          </Group>
        ) : null}
      </div>

      {onImportFramework ? (
        <button
          type="button"
          onClick={onImportFramework}
          disabled={disabled}
          className="mt-2 text-xs font-medium text-accent-strong hover:underline"
        >
          {t('controlLink.importAnother')}
        </button>
      ) : null}
    </div>
  );
}

function Group({ title, children }: { title: string; children: ReactNode }) {
  const id = useId();
  return (
    <div role="group" aria-labelledby={id} className="py-1">
      <div id={id} className="px-3 pb-1 pt-2 text-xs font-medium text-ink-muted">
        {title}
      </div>
      {children}
    </div>
  );
}

function PickRow({
  code,
  name,
  note,
  taken,
  takenLabel,
  disabled,
  onPick,
}: {
  code?: string;
  name: string;
  note: string;
  taken: boolean;
  takenLabel: string;
  disabled?: boolean;
  onPick: () => void;
}) {
  const Mark = taken ? Check : Plus;
  const off = disabled || taken;
  return (
    <button
      type="button"
      data-control-row=""
      // Not `disabled`: the row that was just picked keeps the focus.
      aria-disabled={off || undefined}
      onClick={off ? undefined : onPick}
      className="flex min-h-10 w-full items-center gap-3 px-3 py-2 text-left transition-colors hover:bg-surface-3 aria-disabled:cursor-default aria-disabled:hover:bg-transparent"
    >
      <span className="min-w-0 flex-1">
        <span className="block text-[13px] leading-snug text-ink">
          {code ? <span className="mono mr-2 text-xs text-ink-soft">{code}</span> : null}
          {name}
        </span>
        <span className="block text-xs text-ink-muted">
          {taken ? `${note}, ${takenLabel}` : note}
        </span>
      </span>
      <Mark size={15} aria-hidden="true" className="shrink-0 text-ink-muted" />
    </button>
  );
}
