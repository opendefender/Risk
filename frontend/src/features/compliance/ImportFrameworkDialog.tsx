// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Importing regulatory frameworks (#1333): cards to tick, one button. It was a
// list of eighteen look-alike rows with a button each, which cut the long names,
// hid the description and closed after the first import, so an organisation under
// three regulations opened it three times.

import { useMemo, useState } from 'react';
import { Check, Search } from 'lucide-react';
import { toast } from 'sonner';

import { useI18n } from '../../hooks/useI18n';
import { Button, Input, Modal } from '../../shared/ds';
import { cn } from '../../shared/ds/cn';
import { apiErrorMessage } from '../../lib/apiError';
import type { ComplianceCatalogSummary } from '../../types/compliance';
import { PlanCapNotice } from '../billing/PlanCapNotice';
import { planCapErrorMessage } from '../billing/useEntitlements';
import { CATALOG_REGIONS, regionOf, type CatalogRegion } from './catalogRegions';
import { useCatalogs, useFrameworks, useImportCatalogAsFramework } from './useCompliance';

/** Lower case, no accents: "securite" finds "Sécurité". */
const fold = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();

export function ImportFrameworkDialog({
  onClose,
  onImported,
}: {
  onClose: () => void;
  /** The frameworks just imported, in the order they were. */
  onImported?: (ids: string[]) => void;
}) {
  const { t, locale } = useI18n();
  const { data, isLoading, error, refetch } = useCatalogs();
  const { frameworks } = useFrameworks();
  const { mutateAsync } = useImportCatalogAsFramework();
  const [query, setQuery] = useState('');
  const [region, setRegion] = useState<CatalogRegion | 'all'>('all');
  const [picked, setPicked] = useState<string[]>([]);
  /** Imports run one after the other; this is how many are done. */
  const [progress, setProgress] = useState<number | null>(null);
  const importing = progress !== null;

  // Placeholders ("coming soon") cannot be imported, so they are not offered.
  const catalogs = useMemo(() => (data ?? []).filter((c) => c.available), [data]);
  const owned = useMemo(
    () => new Set(frameworks.map((f) => f.catalog_key).filter(Boolean)),
    [frameworks],
  );
  const visible = catalogs.filter(
    (c) =>
      (region === 'all' || regionOf(c.key) === region) &&
      fold(`${c.name} ${c.version ?? ''} ${c.description ?? ''}`).includes(fold(query.trim())),
  );
  const chosen = catalogs.filter((c) => picked.includes(c.key));

  const toggle = (key: string) =>
    setPicked((cur) => (cur.includes(key) ? cur.filter((k) => k !== key) : [...cur, key]));

  const importAll = async () => {
    const ids: string[] = [];
    let controls = 0;
    for (const catalog of chosen) {
      setProgress(ids.length);
      try {
        const { framework, result } = await mutateAsync(catalog);
        ids.push(framework.id);
        controls += result.imported;
        setPicked((cur) => cur.filter((k) => k !== catalog.key));
        const moved = (result.renumbered ?? []).map((r) => r.to);
        if (moved.length > 0) {
          toast.success(
            t('frameworkPicker.renumbered', {
              name: framework.name,
              count: moved.length,
              added: result.imported,
              codes: moved.join(', '),
            }),
          );
        }
      } catch (err) {
        // Stop here: what is imported stays, the rest stays ticked for a retry.
        const reason =
          planCapErrorMessage(err, locale) ?? (apiErrorMessage(err) || t('frameworkPicker.failed'));
        toast.error(`${catalog.name}${t('common.colon')} ${reason}`);
        setProgress(null);
        return;
      }
    }
    toast.success(t('frameworkPicker.done', { count: ids.length, controls }));
    onImported?.(ids);
    onClose();
  };

  return (
    <Modal
      open
      size="xl"
      onClose={onClose}
      dismissable={!importing}
      closeLabel={t('frameworkPicker.close')}
      title={t('frameworkPicker.title')}
      subtitle={t('frameworkPicker.subtitle')}
      footer={
        <div className="flex w-full flex-wrap items-center justify-end gap-3">
          <span className="mr-auto text-[12.5px] text-ink-soft" aria-live="polite">
            {importing
              ? t('frameworkPicker.progress', {
                  done: progress + 1,
                  total: chosen.length + progress,
                })
              : chosen.length > 0 &&
                t('frameworkPicker.selected', {
                  count: chosen.length,
                  controls: chosen.reduce((n, c) => n + c.control_count, 0),
                })}
          </span>
          <Button variant="secondary" onClick={onClose} disabled={importing}>
            {t('frameworkPicker.cancel')}
          </Button>
          <Button
            variant="primary"
            loading={importing}
            disabled={chosen.length === 0 || importing}
            onClick={() => void importAll()}
            data-testid="framework-import-submit"
          >
            {t('frameworkPicker.submit', { count: Math.max(1, chosen.length) })}
          </Button>
        </div>
      }
    >
      <div className="flex flex-col gap-4">
        <PlanCapNotice limitKey="frameworks" />
        <div className="flex flex-wrap items-center gap-3">
          <div className="flex-1 min-w-[220px]">
            <Input
              type="search"
              leadingIcon={<Search size={16} />}
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder={t('frameworkPicker.search')}
              aria-label={t('frameworkPicker.search')}
            />
          </div>
          <div
            role="group"
            aria-label={t('frameworkPicker.region')}
            className="flex flex-wrap gap-0.5 p-0.5 rounded-lg bg-surface-3"
          >
            {(['all', ...CATALOG_REGIONS] as const).map((r) => (
              <button
                key={r}
                type="button"
                aria-pressed={region === r}
                onClick={() => setRegion(r)}
                className={cn(
                  'h-8 px-3 rounded-md text-[13px] transition-colors',
                  region === r
                    ? 'bg-surface-2 text-ink font-medium shadow-sm'
                    : 'text-ink-soft hover:text-ink',
                )}
              >
                {t(`frameworkPicker.regions.${r}`)}
              </button>
            ))}
          </div>
        </div>

        {/* A steady height: filtering must not make the dialog jump. */}
        <div className="min-h-[min(420px,50vh)]">
          {isLoading ? (
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3" aria-busy="true">
              {[0, 1, 2, 3, 4, 5].map((i) => (
                <div key={i} className="h-[132px] rounded-xl or-skeleton" />
              ))}
            </div>
          ) : error ? (
            <div role="alert" className="py-12 text-center text-[13px] text-ink-soft">
              <p className="mb-3">{t('frameworkPicker.error')}</p>
              <Button variant="secondary" onClick={() => void refetch()}>
                {t('frameworkPicker.retry')}
              </Button>
            </div>
          ) : visible.length === 0 ? (
            <p className="py-12 text-center text-[13px] text-ink-soft">
              {catalogs.length === 0 ? t('frameworkPicker.none') : t('frameworkPicker.noMatch')}
            </p>
          ) : (
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
              {visible.map((c) => (
                <CatalogCard
                  key={c.key}
                  catalog={c}
                  checked={picked.includes(c.key)}
                  owned={owned.has(c.key)}
                  disabled={importing}
                  onToggle={() => toggle(c.key)}
                />
              ))}
            </div>
          )}
        </div>
      </div>
    </Modal>
  );
}

function CatalogCard({
  catalog,
  checked,
  owned,
  disabled,
  onToggle,
}: {
  catalog: ComplianceCatalogSummary;
  checked: boolean;
  owned: boolean;
  disabled: boolean;
  onToggle: () => void;
}) {
  const { t } = useI18n();
  return (
    <label
      data-testid={`catalog-${catalog.key}`}
      title={catalog.description}
      className={cn(
        'relative flex flex-col rounded-xl p-4 min-h-[132px] cursor-pointer transition-colors',
        'has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-offset-2 has-[:focus-visible]:outline-accent',
        checked
          ? 'bg-accent-soft ring-2 ring-inset ring-accent'
          : 'bg-surface-0 hover:bg-surface-3',
        disabled && 'pointer-events-none',
      )}
    >
      <input
        type="checkbox"
        className="sr-only"
        checked={checked}
        disabled={disabled}
        onChange={onToggle}
      />
      <span className="flex items-start gap-2">
        <span className="flex-1 min-w-0 text-[13.5px] leading-snug font-medium text-ink">
          {catalog.name}
        </span>
        <span
          aria-hidden="true"
          className={cn(
            'w-[18px] h-[18px] rounded-full flex items-center justify-center shrink-0',
            checked ? 'bg-accent-solid text-fg-on-solid' : 'border border-border-control',
          )}
        >
          {checked && <Check size={12} strokeWidth={3} />}
        </span>
      </span>
      {catalog.description && (
        <span className="mt-1.5 text-[12px] leading-snug text-ink-soft line-clamp-2">
          {catalog.description}
        </span>
      )}
      <span className="mt-auto pt-3 flex flex-wrap items-center gap-x-2 text-[12px] text-ink-muted">
        <span className="tabular-nums">
          {t('frameworkPicker.controls', { count: catalog.control_count })}
        </span>
        {catalog.version && <span>· {catalog.version}</span>}
        {owned && (
          <span className="ml-auto text-success-text font-medium">
            {t('frameworkPicker.owned')}
          </span>
        )}
      </span>
    </label>
  );
}
