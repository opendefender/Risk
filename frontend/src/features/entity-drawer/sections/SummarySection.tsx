// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The drawer's summary: identity, score, and whatever fields the entity really
// has (W1-02 §12-§13).

import { useI18n, usePreferredDate } from '../../../hooks/useI18n';
import { formatCurrency, formatNumber, formatPercent } from '../../../i18n/format';
import type { LocaleCode } from '../../../i18n/locales';
import { useAssetSchemas } from '../../attackSurface/useAssetSchemas';
import type { AssetCategory } from '../../attackSurface/schemaTypes';
import { presentField } from '../presentField';
import { levelIsFeminine, serverLabel, statusIsFeminine } from '../serverLabels';
import type { ReactNode } from 'react';
import { People } from '../../../shared/people/People';
import { Badge, severityIntent, type BadgeIntent, type SeverityValue } from '../../../shared/ds';
import type { Chip, EntityField, EntityScore, EntitySummary } from '../types';

/**
 * Server tone → the design system's badge intent.
 *
 * The server speaks in severity bands (critical/high/medium/low) and outcomes
 * (success/warning/info/neutral). The design system speaks in INTENTS, and it
 * deliberately has no `critical` intent — `severityIntent` in shared/ds is where
 * the domain says which intent each severity deserves, and reusing it is what
 * keeps a critical risk and a critical finding the same colour as everywhere
 * else in the app. A second table here would be a second answer.
 */
export function intentOf(tone?: string): BadgeIntent {
  if (tone && tone in severityIntent) {
    return severityIntent[tone as SeverityValue];
  }
  switch (tone) {
    case 'success':
      return 'success';
    case 'warning':
      return 'warning';
    case 'info':
      return 'info';
    default:
      return 'neutral';
  }
}

export function ChipBadge({ chip, feminine }: { chip: Chip; feminine?: boolean }) {
  const { locale } = useI18n();
  return <Badge intent={intentOf(chip.tone)}>{serverLabel(chip.label, locale, feminine)}</Badge>;
}

/**
 * The score block.
 *
 * When the server says the score is unavailable this renders the reason, not a
 * zero. A control has an implementation state and no number; a risk that has
 * never been through the Score Engine has no score. Showing "0" for either
 * reads as a measurement of "no risk", which is the opposite of the truth.
 */
function ScoreBlock({ score }: { score: EntityScore }) {
  const { t, locale } = useI18n();
  if (!score.available) {
    return (
      <div className="rounded-md border border-subtle bg-surface-sunken px-3 py-2.5">
        <div className="text-2xs text-fg-muted">{serverLabel(score.label, locale)}</div>
        <div className="mt-0.5" data-testid="score-unavailable">
          {/* The one intent that says "no data here" — and, per its own
              definition in the design system, must never be mistaken for a
              healthy zero. That is exactly this case. */}
          <Badge intent="unavailable">{t('entityDrawer.unavailable')}</Badge>
        </div>
        {score.unavailable && (
          <div className="mt-1 text-2xs text-fg-muted">
            {serverLabel(score.unavailable, locale)}
          </div>
        )}
      </div>
    );
  }

  const pct = score.max > 0 ? Math.min(100, Math.max(0, (score.value / score.max) * 100)) : 0;
  return (
    <div className="rounded-md border border-subtle bg-surface-sunken px-3 py-2.5">
      <div className="flex items-baseline justify-between gap-2">
        <span className="text-2xs text-fg-muted">{serverLabel(score.label, locale)}</span>
        <span className="font-mono text-md font-medium tabular-nums text-fg-primary">
          {formatNumber(locale, score.value)}
          <span className="ml-0.5 text-2xs font-normal text-fg-muted">
            / {formatNumber(locale, score.max)}
          </span>
        </span>
      </div>
      <div
        className="mt-2 h-1.5 overflow-hidden rounded-full bg-surface-3"
        role="meter"
        aria-valuenow={score.value}
        aria-valuemin={0}
        aria-valuemax={score.max}
        aria-label={serverLabel(score.label, locale)}
      >
        <div
          className="h-full rounded-full transition-[width]"
          style={{ width: `${pct}%`, background: `var(--${score.tone ?? 'accent'})` }}
        />
      </div>
      {/* Naming the engine is what lets a reader tell a CVSS from a P×I×AC
          product without inferring it from the magnitude. */}
      {score.basis && (
        <div className="mt-1.5 text-2xs text-fg-muted">{serverLabel(score.basis, locale)}</div>
      )}
    </div>
  );
}

/**
 * The server writes figures the English way ("0.85", "90.00%", "28500000 XAF").
 * Those shapes are rewritten in the reader's format; anything else is kept.
 */
function figure(text: string, locale: LocaleCode): string {
  const m = /^(-?\d+(?:\.\d+)?)(%| [A-Z]{3})?$/.exec(text.trim());
  if (!m) return text;
  const value = Number(m[1]);
  if (m[2] === '%') return formatPercent(locale, value / 100, 2);
  if (m[2]) return formatCurrency(locale, value, { currency: m[2].trim() });
  return formatNumber(locale, value);
}

function FieldValue({ field }: { field: EntityField }): ReactNode {
  const { locale } = useI18n();
  const when = usePreferredDate();
  switch (field.kind) {
    case 'tags':
      return (
        <div className="flex flex-wrap gap-1">
          {(field.values ?? []).map((v) => (
            <Badge key={v} intent="neutral" size="sm">
              {v}
            </Badge>
          ))}
        </div>
      );
    case 'badge':
      return (
        <Badge intent={intentOf(field.tone)} size="sm">
          {field.value}
        </Badge>
      );
    case 'link':
      return field.href ? (
        <a
          href={field.href}
          target="_blank"
          rel="noopener noreferrer"
          className="text-sm text-accent underline underline-offset-2 hover:opacity-80"
        >
          {field.value}
        </a>
      ) : (
        <span className="text-sm text-fg-primary">{field.value}</span>
      );
    case 'date':
      return (
        <time dateTime={field.value} className="font-mono text-sm tabular-nums text-fg-primary">
          {when.dateTime(field.value)}
        </time>
      );
    case 'number':
    case 'money':
      return (
        <span
          className="font-mono text-sm tabular-nums text-fg-primary"
          style={field.tone ? { color: `var(--${field.tone})` } : undefined}
        >
          {figure(field.value, locale)}
        </span>
      );
    case 'multiline':
      return (
        <p className="whitespace-pre-wrap text-sm leading-relaxed text-fg-primary">{field.value}</p>
      );
    default:
      return <span className="text-sm text-fg-primary">{field.value}</span>;
  }
}

/** The schema behind the typed attributes, asked for only when there are some. */
function useAttributeDefs(summary: EntitySummary) {
  const wanted = summary.fields.some((f) => f.key.startsWith('attr:'));
  const { defsFor } = useAssetSchemas(wanted);
  const category = summary.fields.find((f) => f.key === 'category')?.value;
  return wanted ? defsFor(category as AssetCategory | undefined) : [];
}

export function SummarySection({ summary }: { summary: EntitySummary }) {
  const { t, locale } = useI18n();
  const when = usePreferredDate();
  const attributes = useAttributeDefs(summary);
  // Long-form fields get their own full-width row; short ones pair up. A
  // description squeezed into half a drawer is unreadable.
  const fields = summary.fields.map((f) =>
    presentField(f, { type: summary.type, locale, t, attributes }),
  );
  const wide = fields.filter((f) => f.kind === 'multiline' || f.kind === 'tags');
  const compact = fields.filter((f) => f.kind !== 'multiline' && f.kind !== 'tags');

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center gap-2">
        {summary.status && (
          <ChipBadge chip={summary.status} feminine={statusIsFeminine(summary.type)} />
        )}
        {summary.severity && (
          <ChipBadge chip={summary.severity} feminine={levelIsFeminine(summary.type)} />
        )}
        <Badge intent="neutral" size="sm">
          {serverLabel(summary.type_label, locale)}
        </Badge>
      </div>

      <ScoreBlock score={summary.score} />

      {compact.length > 0 && (
        <dl className="grid grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-2">
          {compact.map((f) => (
            <div key={f.key} className="min-w-0">
              <dt className="text-2xs text-fg-muted">{f.label}</dt>
              <dd className="mt-0.5 wrap-break-word">
                <FieldValue field={f} />
              </dd>
            </div>
          ))}
        </dl>
      )}

      {wide.map((f) => (
        <div key={f.key} className="min-w-0">
          <div className="text-2xs text-fg-muted">{f.label}</div>
          <div className="mt-1">
            <FieldValue field={f} />
          </div>
        </div>
      ))}

      <dl className="grid grid-cols-2 gap-x-4 gap-y-3 border-t border-subtle pt-3">
        {summary.owner && (
          <div className="col-span-2">
            <dt className="text-2xs text-fg-muted">{t('entityDrawer.owner')}</dt>
            <dd className="mt-0.5 text-sm text-fg-primary">
              <People
                showEmail
                of={[
                  {
                    id: summary.owner.id,
                    email: summary.owner.email,
                    name: summary.owner.email || summary.owner.label || shortId(summary.owner.id),
                  },
                ]}
              />
            </dd>
          </div>
        )}
        <div>
          <dt className="text-2xs text-fg-muted">{t('entityDrawer.created')}</dt>
          <dd className="mt-0.5 font-mono text-2xs tabular-nums text-fg-secondary">
            {summary.created_at ? when.dateTime(summary.created_at) : '—'}
          </dd>
        </div>
        <div>
          <dt className="text-2xs text-fg-muted">{t('entityDrawer.updated')}</dt>
          <dd className="mt-0.5 font-mono text-2xs tabular-nums text-fg-secondary">
            {summary.updated_at ? when.dateTime(summary.updated_at) : '—'}
          </dd>
        </div>
      </dl>
    </div>
  );
}

/** A bare uuid is unreadable; the first segment is enough to tell two apart. */
export function shortId(id?: string): string {
  if (!id) return '—';
  return id.length > 8 ? `${id.slice(0, 8)}…` : id;
}
