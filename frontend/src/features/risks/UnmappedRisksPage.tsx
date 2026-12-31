// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// /risks/unmapped: the risks no compliance control covers yet, reached from the
// register (#1976).
//
// This screen is the counterpart of a deliberate decision: mapping is OPTIONAL
// at creation. Forcing it there only teaches people to pick the first framework
// in the list, which produces a register full of confident, meaningless
// references. Making the backlog visible afterwards is the honest version of the
// same goal — and unlike a required field, it can be worked through in one pass.
//
// Worst risks first, because that is the order in which an unmapped risk
// actually matters.

import { useMemo, useState } from 'react';
import { Link, useNavigate } from 'react-router';
import { ArrowLeft, ArrowRight, CircleCheck, Link2 } from 'lucide-react';
import { PageFrame, PageHeader, Card, CritBadge, SkeletonRows, EmptyState } from '../../shared/ui';
import type { Criticality } from '../../shared/riskColors';
import { critColor } from '../../shared/riskColors';
import { useAuthStore } from '../../hooks/useAuthStore';
import { LinkControl } from './LinkControl';
import { useUnmappedRisks } from './useTaxonomy';
import { useI18n } from '../../hooks/useI18n';

export function UnmappedRisksPage() {
  const { t, fmt: nf } = useI18n();
  const navigate = useNavigate();
  const canUpdate = useAuthStore((s) => s.hasPermission('risks:update'));

  const { data: rows, isLoading, isError, refetch } = useUnmappedRisks();
  const [openId, setOpenId] = useState<string | null>(null);

  const sorted = useMemo(() => [...(rows ?? [])].sort((a, b) => b.score - a.score), [rows]);

  return (
    <PageFrame>
      <Link
        to="/risks"
        className="mb-2 inline-flex items-center gap-1.5 text-[12.5px] font-medium text-ink-muted hover:text-ink"
      >
        <ArrowLeft size={14} aria-hidden="true" />
        {t('withoutControl.back')}
      </Link>
      <PageHeader
        title={t('withoutControl.title')}
        count={sorted.length ? String(sorted.length) : null}
      />
      <p className="mb-4 max-w-[72ch] text-[13px] text-ink-muted">{t('withoutControl.intro')}</p>

      {isLoading ? (
        <Card>
          <SkeletonRows rows={5} />
        </Card>
      ) : isError ? (
        <Card>
          <div className="p-6 text-center text-[13px] text-ink-muted">
            <p>{t('withoutControl.loadError')}</p>
            <button type="button" onClick={() => refetch()} className="mt-2 text-accent underline">
              {t('withoutControl.retry')}
            </button>
          </div>
        </Card>
      ) : sorted.length === 0 ? (
        <Card>
          <EmptyState
            icon={CircleCheck}
            title={t('withoutControl.emptyTitle')}
            description={t('withoutControl.emptyBody')}
          />
        </Card>
      ) : (
        <Card style={{ padding: 0, overflow: 'hidden' }}>
          <ul className="divide-y divide-border">
            {sorted.map((r) => (
              <li key={r.id}>
                <div className="flex flex-wrap items-center gap-3 px-4 py-3">
                  <span
                    className="tabular-nums w-12 shrink-0 text-right text-[15px] font-medium"
                    style={{
                      color: critColor[(r.criticality?.toLowerCase() as Criticality) ?? 'low'],
                    }}
                  >
                    {nf.fixed(r.score, 1)}
                  </span>
                  <CritBadge crit={(r.criticality?.toLowerCase() as Criticality) ?? 'low'} />
                  <button
                    type="button"
                    onClick={() => navigate(`/risks?focus=${r.id}`)}
                    className="min-w-0 flex-1 truncate text-left text-[13.5px] font-medium text-ink hover:text-accent-strong"
                  >
                    {r.title}
                  </button>
                  {canUpdate ? (
                    <button
                      type="button"
                      aria-expanded={openId === r.id}
                      onClick={() => setOpenId(openId === r.id ? null : r.id)}
                      className="inline-flex shrink-0 items-center gap-1.5 rounded-full border border-border px-3 py-1.5 text-[12px] font-medium text-ink-soft hover:border-accent"
                    >
                      <Link2 size={13} aria-hidden="true" />
                      {openId === r.id ? t('controlLink.close') : t('controlLink.attach')}
                    </button>
                  ) : null}
                  <button
                    type="button"
                    onClick={() => navigate(`/risks?focus=${r.id}`)}
                    aria-label={t('withoutControl.open', { title: r.title })}
                    className="shrink-0 text-ink-muted hover:text-accent-strong"
                  >
                    <ArrowRight size={15} />
                  </button>
                </div>

                {/* Linking happens INLINE — sending a user to another screen to
                    fix a list they are working through is how a backlog stays a
                    backlog. */}
                {openId === r.id ? (
                  <div className="border-t border-border bg-app px-4 py-3">
                    <LinkControl riskId={r.id} about={r.title} autoFocus />
                  </div>
                ) : null}
              </li>
            ))}
          </ul>
        </Card>
      )}
    </PageFrame>
  );
}

export default UnmappedRisksPage;
