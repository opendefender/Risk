// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// A searchable checklist of things an incident can be linked to (#1878).
//
// It used to be a bare list read from a store some other page may or may not
// have filled, so an unvisited register looked like an empty one: "Aucun actif
// dans l'inventaire" on a tenant with an inventory. The three states are now
// distinct and each one says what it is — loading, failed (with a retry, and
// the declaration still possible), or genuinely empty.

import { useId, type ReactNode } from 'react';
import { AlertTriangle, RotateCw, Search } from 'lucide-react';
import { Skeleton } from '../../shared/ds/States';

export interface LinkOption {
  id: string;
  label: string;
  meta?: string;
}

export interface LinkChecklistProps {
  label: string;
  hint?: string;
  options: LinkOption[];
  selected: string[];
  onToggle: (option: LinkOption) => void;
  search: string;
  onSearch: (value: string) => void;
  searchPlaceholder: string;
  isLoading: boolean;
  isError: boolean;
  onRetry: () => void;
  loadingText: string;
  errorText: string;
  retryText: string;
  /** Shown when the source itself holds nothing. */
  emptyText: string;
  /** Shown when the source holds things but none match the search. */
  noMatchText: string;
  /** Optional line under the list, e.g. "20 of 340 shown — refine the search". */
  footer?: string;
}

export function LinkChecklist({
  label,
  hint,
  options,
  selected,
  onToggle,
  search,
  onSearch,
  searchPlaceholder,
  isLoading,
  isError,
  onRetry,
  loadingText,
  errorText,
  retryText,
  emptyText,
  noMatchText,
  footer,
}: LinkChecklistProps) {
  const labelId = useId();
  const searching = search.trim().length > 0;

  let body: ReactNode;
  if (isLoading) {
    // Skeleton rows, announced once: never "nothing here" while we still ask.
    body = (
      <div role="status" aria-live="polite" className="space-y-1.5 py-0.5">
        <span className="sr-only">{loadingText}</span>
        {[0, 1, 2].map((i) => (
          <Skeleton key={i} className="h-4 rounded" style={{ width: `${80 - i * 15}%` }} />
        ))}
      </div>
    );
  } else if (isError) {
    body = (
      <div role="alert" className="flex items-start gap-2 text-[12px]">
        <AlertTriangle
          size={14}
          className="shrink-0 mt-0.5"
          style={{ color: 'var(--high)' }}
          aria-hidden
        />
        <div className="space-y-1">
          <p style={{ color: 'var(--fg-primary)' }}>{errorText}</p>
          <button
            type="button"
            onClick={onRetry}
            className="inline-flex items-center gap-1 font-semibold"
            style={{ color: 'var(--accent-500)' }}
          >
            <RotateCw size={12} aria-hidden /> {retryText}
          </button>
        </div>
      </div>
    );
  } else if (options.length === 0) {
    body = (
      <p className="text-[12px]" style={{ color: 'var(--fg-secondary)' }}>
        {searching ? noMatchText : emptyText}
      </p>
    );
  } else {
    body = options.map((o) => (
      <label key={o.id} className="flex items-center gap-2 text-[12.5px]">
        <input type="checkbox" checked={selected.includes(o.id)} onChange={() => onToggle(o)} />
        <span style={{ color: 'var(--fg-primary)' }}>{o.label}</span>
        {o.meta && <span style={{ color: 'var(--fg-secondary)' }}>· {o.meta}</span>}
      </label>
    ));
  }

  return (
    <div role="group" aria-labelledby={labelId}>
      <span
        id={labelId}
        className="text-[12px] font-semibold"
        style={{ color: 'var(--fg-secondary)' }}
      >
        {label}
      </span>
      {hint && (
        <p className="text-[11.5px] mb-1" style={{ color: 'var(--fg-secondary)' }}>
          {hint}
        </p>
      )}
      <div className="mt-1 rounded-[9px]" style={{ border: '1px solid var(--border)' }}>
        {!isError && (
          <div
            className="flex items-center gap-1.5 px-2 py-1.5"
            style={{ borderBottom: '1px solid var(--border)' }}
          >
            <Search size={13} aria-hidden style={{ color: 'var(--fg-secondary)' }} />
            <input
              type="search"
              value={search}
              onChange={(e) => onSearch(e.target.value)}
              placeholder={searchPlaceholder}
              aria-label={searchPlaceholder}
              className="w-full bg-transparent text-[12.5px] outline-none"
              style={{ color: 'var(--fg-primary)' }}
            />
          </div>
        )}
        <div className="max-h-[120px] overflow-y-auto p-2 space-y-1">{body}</div>
      </div>
      {footer && !isLoading && !isError && (
        <p className="text-[11.5px] mt-1" style={{ color: 'var(--fg-secondary)' }}>
          {footer}
        </p>
      )}
    </div>
  );
}
