// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// "D'où viennent les incidents ?"
//
// The page a user reaches after their first automatically-opened incident. It
// answers three questions in the order people ask them: what opened this, is it
// supposed to, and where do I change it. The counts are this tenant's real
// ones — a page that lists five sources while four have never fired teaches the
// wrong thing.

import { Link } from 'react-router';
import { HelpCircle, Workflow, Hand, ArrowRight, Settings2 } from 'lucide-react';
import { PageFrame, PageHeader, Card, SkeletonRows } from '../../shared/ui';
import { useUIStore } from '../../store/uiStore';
import { useIncidentOrigins } from './useIncidents';

export function IncidentSourcesPage() {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);
  const { data, isLoading } = useIncidentOrigins();

  const items = data?.items ?? [];
  const total = data?.total ?? 0;

  return (
    <PageFrame>
      <PageHeader title={tr('D’où viennent les incidents ?', 'Where do incidents come from?')} />
      <p className="text-[13px] -mt-2 mb-4" style={{ color: 'var(--fg-secondary)' }}>
        {tr(
          'Un incident peut être ouvert de cinq façons. Une seule passe par une déclaration manuelle.',
          'An incident can be opened in five ways. Only one of them is a manual declaration.',
        )}
      </p>

      <Card style={{ padding: '16px 18px', marginBottom: 16 }}>
        <div className="flex items-start gap-2.5">
          <HelpCircle
            size={16}
            style={{ color: 'var(--accent-500)' }}
            className="shrink-0 mt-0.5"
          />
          <p className="text-[13px]" style={{ color: 'var(--fg-primary)' }}>
            {tr(
              'Tout incident ouvert automatiquement affiche un bandeau qui indique la règle et la source, avec un lien pour ouvrir cette règle et la modifier.',
              'Any incident opened automatically shows a banner naming the rule and the source, with a link to open that rule and change it.',
            )}
          </p>
        </div>
      </Card>

      {isLoading && (
        <Card style={{ padding: 12 }}>
          <SkeletonRows rows={4} />
        </Card>
      )}

      <div className="space-y-3">
        {items.map(({ origin, count }) => {
          const Icon = origin.automatic ? Workflow : Hand;
          const share = total > 0 ? Math.round((count / total) * 100) : 0;
          return (
            <Card key={origin.key} style={{ padding: '14px 16px' }}>
              <div className="flex items-start gap-3 flex-wrap">
                <span
                  className="w-9 h-9 rounded-[10px] flex items-center justify-center shrink-0"
                  style={{
                    background: origin.automatic
                      ? 'color-mix(in srgb, var(--accent) 12%, transparent)'
                      : 'var(--bg-hover)',
                    color: origin.automatic ? 'var(--accent)' : 'var(--fg-secondary)',
                  }}
                >
                  <Icon size={17} />
                </span>
                <div className="flex-1 min-w-[240px]">
                  <div className="flex items-center gap-2 flex-wrap">
                    <span
                      className="text-[14px] font-medium"
                      style={{ color: 'var(--fg-primary)' }}
                    >
                      {lang === 'fr' ? origin.label : origin.label_en}
                    </span>
                    <span
                      className="h-5 px-2 rounded-full text-[11px] font-medium"
                      style={{
                        background: origin.automatic
                          ? 'color-mix(in srgb, var(--accent) 12%, transparent)'
                          : 'var(--bg-hover)',
                        color: origin.automatic ? 'var(--accent)' : 'var(--fg-secondary)',
                      }}
                    >
                      {origin.automatic ? tr('automatique', 'automatic') : tr('humain', 'human')}
                    </span>
                  </div>
                  <p className="text-[12.5px] mt-1" style={{ color: 'var(--fg-secondary)' }}>
                    {lang === 'fr' ? origin.description : origin.description_en}
                  </p>
                  {origin.where_to_configure && (
                    <Link
                      to={origin.where_to_configure}
                      className="text-[12px] font-medium inline-flex items-center gap-1 mt-1.5"
                      style={{ color: 'var(--accent-500)' }}
                    >
                      <Settings2 size={12} />{' '}
                      {tr('Configurer cette source', 'Configure this source')}
                      <ArrowRight size={12} />
                    </Link>
                  )}
                </div>
                <div className="text-right shrink-0">
                  <div
                    className="tabular-nums text-[22px] font-medium"
                    style={{ color: 'var(--fg-primary)' }}
                  >
                    {count}
                  </div>
                  <div className="text-[11px]" style={{ color: 'var(--fg-secondary)' }}>
                    {count === 0
                      ? tr('jamais déclenchée', 'never fired')
                      : `${share}% ${tr('de vos incidents', 'of your incidents')}`}
                  </div>
                </div>
              </div>
            </Card>
          );
        })}
      </div>

      <p className="text-[12px] mt-4" style={{ color: 'var(--fg-secondary)' }}>
        {tr(
          'Si une source n’apparaît pas ici, l’application ne peut pas créer d’incident par ce moyen.',
          'If a source is not listed here, the application cannot create incidents that way.',
        )}
      </p>
    </PageFrame>
  );
}
