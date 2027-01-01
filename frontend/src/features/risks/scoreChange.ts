// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// What a saved risk says about its score (#1976): « Score 8,1 → 24,2 : actif
// critique lié ». Both figures are the server's; the reason is what the person
// changed. An unchanged score says nothing.

import type { LocaleCode } from '../../i18n/locales';
import { formatScore } from './riskFormat';

type T = (key: string, params?: Record<string, string | number>) => string;

export interface ScoredRisk {
  score?: number;
  probability?: number;
  impact?: number;
  assets?: { id: string; criticality?: string }[];
}

function reasons(before: ScoredRisk, after: ScoredRisk): string[] {
  const out: string[] = [];
  const had = new Set((before.assets ?? []).map((a) => a.id));
  const has = new Set((after.assets ?? []).map((a) => a.id));
  // An answer that does not carry the assets says nothing about them.
  if (after.assets) {
    const linked = after.assets.filter((a) => !had.has(a.id));
    if (linked.some((a) => a.criticality?.toUpperCase() === 'CRITICAL'))
      out.push('criticalAssetLinked');
    else if (linked.length > 0) out.push('assetLinked');
    if ((before.assets ?? []).some((a) => !has.has(a.id))) out.push('assetUnlinked');
  }
  const moved = (from: number | undefined, to: number | undefined, name: string) => {
    if (from === undefined || to === undefined || from === to) return;
    out.push(`${name}${to > from ? 'Up' : 'Down'}`);
  };
  moved(before.probability, after.probability, 'probability');
  moved(before.impact, after.impact, 'impact');
  return out;
}

/** The sentence, or null when the score did not visibly move. */
export function scoreChangeText(
  before: ScoredRisk,
  after: ScoredRisk | undefined,
  t: T,
  locale: LocaleCode,
): string | null {
  if (typeof before.score !== 'number' || typeof after?.score !== 'number') return null;
  const from = formatScore(locale, before.score);
  const to = formatScore(locale, after.score);
  if (from === to) return null;
  const why = reasons(before, after)
    .map((r) => t(`risks.scoreWhy.${r}`))
    .join(', ');
  return why ? t('risks.scoreMovedWhy', { from, to, why }) : t('risks.scoreMoved', { from, to });
}
