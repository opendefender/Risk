// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { useEffect, useId, useState } from 'react';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { api } from '../../lib/api';
import { useI18n } from '../../hooks/useI18n';
import { Button, Input } from '../../shared/ds';
import { Skeleton } from '../../shared/ds/States';

const SHOWN = 8;

export interface RiskRow {
  id: string;
  title: string;
}

async function searchRisks(q: string): Promise<{ items: RiskRow[]; total: number }> {
  const { data } = await api.get<RiskRow[] | { items?: RiskRow[]; total?: number }>('/risks', {
    params: { q: q || undefined, page: 1, limit: SHOWN },
  });
  const items = Array.isArray(data) ? data : (data.items ?? []);
  return { items, total: Array.isArray(data) ? items.length : (data.total ?? items.length) };
}

/**
 * The risk a plan treats (#1948). The API refuses a plan without one, and the
 * mitigation board has none to give, so its form asks. The search runs on the
 * server: a register is larger than one page.
 */
export function RiskChoice({
  value,
  chosen,
  onChange,
  invalid,
}: {
  value: string;
  /** The chosen risk with its title, to keep it in sight when the results do not hold it. */
  chosen?: RiskRow | null;
  onChange: (id: string, title: string) => void;
  invalid: boolean;
}) {
  const { t } = useI18n();
  const id = useId();
  const [search, setSearch] = useState('');
  const [query, setQuery] = useState('');
  useEffect(() => {
    const timer = window.setTimeout(() => setQuery(search.trim()), 250);
    return () => window.clearTimeout(timer);
  }, [search]);

  const risks = useQuery({
    queryKey: ['risks', 'choice', query],
    queryFn: () => searchRisks(query),
    staleTime: 30_000,
    placeholderData: keepPreviousData,
  });
  const found = risks.data?.items ?? [];
  const items =
    chosen && found.length > 0 && !found.some((r) => r.id === chosen.id)
      ? [chosen, ...found]
      : found;

  return (
    <div
      role="radiogroup"
      aria-labelledby={`${id}-label`}
      aria-invalid={invalid || undefined}
      aria-describedby={invalid ? `${id}-error` : undefined}
      className="space-y-1.5"
    >
      <span id={`${id}-label`} className="text-xs font-medium text-ink-muted">
        {t('mitigations.fieldRisk')}
      </span>
      <Input
        type="search"
        value={search}
        onChange={(e) => setSearch(e.target.value)}
        placeholder={t('incidents.declare.searchRisks')}
        aria-label={t('incidents.declare.searchRisks')}
      />
      <div className="max-h-44 overflow-y-auto rounded-lg bg-surface-0 p-1">
        {risks.isPending ? (
          <div className="space-y-2 p-2" role="status">
            <span className="sr-only">{t('incidents.declare.loadingRisks')}</span>
            <Skeleton className="h-4 w-3/4" />
            <Skeleton className="h-4 w-1/2" />
          </div>
        ) : risks.isError ? (
          <div role="alert" className="flex items-center justify-between gap-2 p-2 text-[12.5px]">
            {t('mitigations.risksFailed')}
            <Button size="sm" variant="secondary" onClick={() => void risks.refetch()}>
              {t('riskRegister.retry')}
            </Button>
          </div>
        ) : items.length === 0 ? (
          <p className="m-0 p-2 text-[12.5px] text-ink-muted">{t('incidents.declare.noMatch')}</p>
        ) : (
          items.map((risk) => (
            <label
              key={risk.id}
              className="flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 text-[13px] text-ink transition-colors hover:bg-hover"
            >
              <input
                type="radio"
                name={id}
                checked={value === risk.id}
                onChange={() => onChange(risk.id, risk.title)}
                className="accent-(--accent)"
              />
              <span className="truncate">{risk.title}</span>
            </label>
          ))
        )}
      </div>
      {invalid && (
        <p id={`${id}-error`} className="m-0 text-xs text-danger-text">
          {t('mitigations.riskRequired')}
        </p>
      )}
    </div>
  );
}
