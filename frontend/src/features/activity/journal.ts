// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// How one journal entry reads (#905): "Fatou Ndiaye a créé le plan de traitement
// Bastion d'administration (PAM)". Pure helpers so the wording is tested
// without a browser.

import type { TimelineEvent } from '../entity-drawer/types';

/** The filter pills, in the design's order. '' is "Tout". */
export const JOURNAL_FILTERS = [
  '',
  'risk',
  'incident',
  'vulnerability',
  'mitigation',
  'evidence',
  'compliance',
  'report',
] as const;
export type JournalFilter = (typeof JOURNAL_FILTERS)[number];

const VERBS = new Set([
  'create',
  'update',
  'delete',
  'approve',
  'reject',
  'defer',
  'submit',
  'cancel',
  'simulate',
]);
const DOMAINS = new Set([
  'risk',
  'incident',
  'vulnerability',
  'mitigation',
  'evidence',
  'compliance',
  'report',
  'asset',
  'governance',
]);

/** The locale keys of the verb phrase and the noun that follows it. */
export function phraseKeys(e: TimelineEvent): { verb: string; noun: string | null } {
  // Governance objects name themselves ("Budget du PRA…"): no noun before them.
  const domain = e.domain && DOMAINS.has(e.domain) && e.domain !== 'governance' ? e.domain : null;
  // A sentence never stops at its verb: with no name to follow, say what it was.
  const item = !domain && !e.object;
  if (e.kind === 'update' && e.changes?.some((c) => c.field === 'status')) {
    return {
      verb: 'activity.verb.status',
      noun: domain ? `activity.nounAfterDe.${domain}` : item ? 'activity.nounAfterDe.item' : null,
    };
  }
  return {
    verb: VERBS.has(e.kind) ? `activity.verb.${e.kind}` : 'activity.verb.fallback',
    // "a créé le risque" with no name to follow would point at nothing.
    noun: domain
      ? `activity.${e.object ? 'noun' : 'nounUnnamed'}.${domain}`
      : item
        ? 'activity.noun.item'
        : null,
  };
}

/**
 * A control linked to a risk, or unlinked from it, as [text, name] pairs: "a
 * rattaché le contrôle [A.5.1] au risque [Phishing]" (#1976). Null for any other
 * entry. An older entry carries no name and says "un contrôle à un risque".
 */
export function controlLinkPhrase(
  e: TimelineEvent,
): { verb: string; control: string; risk: string } | null {
  if (e.kind !== 'link_control' && e.kind !== 'unlink_control') return null;
  const side = e.kind === 'link_control' ? 'to' : 'from';
  return {
    verb: `activity.verb.${e.kind}`,
    control: `activity.link.control${e.related ? '' : 'Unnamed'}`,
    risk: `activity.link.${side}${e.object ? '' : 'Unnamed'}`,
  };
}

/** One entry as plain text, without its author. */
export function phraseText(e: TimelineEvent, t: (key: string) => string): string {
  const link = controlLinkPhrase(e);
  const k = phraseKeys(e);
  const parts = link
    ? [t(link.verb), t(link.control), e.related, t(link.risk), e.object]
    : [t(k.verb), k.noun ? t(k.noun) : '', e.object];
  return parts.filter(Boolean).join(' ');
}

/** Local calendar day of an instant, "2026-10-09". */
export function dayKey(iso: string): string {
  const d = new Date(iso);
  const m = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `${d.getFullYear()}-${m}-${day}`;
}

/** 'today' | 'yesterday' | null for any other day, relative to `now`. */
export function relativeDay(iso: string, now: Date): 'today' | 'yesterday' | null {
  const k = dayKey(iso);
  if (k === dayKey(now.toISOString())) return 'today';
  const y = new Date(now);
  y.setDate(y.getDate() - 1);
  if (k === dayKey(y.toISOString())) return 'yesterday';
  return null;
}

/** Events grouped by local day, newest day first, order kept inside a day. */
export function groupByDay(events: TimelineEvent[]): { day: string; events: TimelineEvent[] }[] {
  const out: { day: string; events: TimelineEvent[] }[] = [];
  for (const e of events) {
    const k = dayKey(e.occurred_at);
    const last = out[out.length - 1];
    if (last && last.day === k) last.events.push(e);
    else out.push({ day: k, events: [e] });
  }
  return out;
}

/** "Fatou Ndiaye" → "FN"; "admin@openrisk.test" → "AD". */
export function initialsOf(label: string): string {
  const base = label.includes('@') ? label.split('@')[0] : label;
  const words = base.split(/[\s._-]+/).filter(Boolean);
  if (words.length >= 2) return (words[0][0] + words[1][0]).toUpperCase();
  return (words[0] ?? '?').slice(0, 2).toUpperCase();
}
