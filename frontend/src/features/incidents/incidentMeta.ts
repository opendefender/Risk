// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Shared incident vocabulary (severity/status labels + colors) so the register,
// the detail drawer and the War Room all render the same badges.

import type { UseI18nReturn } from '../../hooks/useI18n';
import { apiErrorCodeSync, apiErrorMessage } from '../../lib/apiError';
import type { Incident, IncidentSeverity, IncidentStatus, PostMortemView } from './incidentService';

export const SEV: Record<IncidentSeverity, { color: string; fr: string; en: string }> = {
  critical: { color: 'var(--critical)', fr: 'Critique', en: 'Critical' },
  high: { color: 'var(--high)', fr: 'Élevée', en: 'High' },
  medium: { color: 'var(--medium)', fr: 'Moyenne', en: 'Medium' },
  low: { color: 'var(--low)', fr: 'Faible', en: 'Low' },
};

export const STATUS: Record<IncidentStatus, { color: string; fr: string; en: string }> = {
  open: { color: 'var(--critical)', fr: 'Ouvert', en: 'Open' },
  in_progress: { color: 'var(--high)', fr: 'En cours', en: 'In progress' },
  resolved: { color: 'var(--low)', fr: 'Résolu', en: 'Resolved' },
  closed: { color: 'var(--fg-muted)', fr: 'Clos', en: 'Closed' },
};

export const STATUSES: IncidentStatus[] = ['open', 'in_progress', 'resolved', 'closed'];
export const SEVERITIES: IncidentSeverity[] = ['critical', 'high', 'medium', 'low'];
export const TYPES = [
  'breach',
  'attack',
  'vulnerability',
  'data_loss',
  'phishing',
  'malware',
  'unauthorized_access',
  'system_failure',
  'other',
];

/** Roles a stakeholder line can target, and the channels it can be told on. */
export const STAKEHOLDER_ROLES = ['admin', 'rssi', 'dsi', 'security_analyst'] as const;
export const CHANNELS = ['in_app', 'email', 'slack', 'teams', 'sms'] as const;

type Translate = UseI18nReturn['t'];

/** A stored code is never shown raw (#1878): known codes get their label, and an
 *  unknown one is at least spaced out rather than snake_cased. */
const labelOf = (t: Translate, ns: string, known: readonly string[], code: string): string =>
  known.includes(code) ? t(`incidents.${ns}.${code}`, code) : code.replace(/_/g, ' ');

// "other" cannot be a catalogue key here: an object holding `other` reads as a
// plural set to the translator, and the whole namespace stops resolving.
/** Written by imports and older records, never offered in the form. */
const KNOWN_TYPES = [...TYPES, 'security_breach'];
export const typeLabel = (t: Translate, code: string) =>
  code === 'other'
    ? t('incidents.type.unspecified', 'Autre')
    : labelOf(t, 'type', KNOWN_TYPES, code);
export const roleLabel = (t: Translate, code: string) =>
  labelOf(t, 'role', STAKEHOLDER_ROLES, code);
export const channelLabel = (t: Translate, code: string) => labelOf(t, 'channel', CHANNELS, code);

const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/**
 * Who declared it, as a person reads it (#1878). The server resolves the name;
 * an id nobody holds any more is a deleted account, and a value that is not an
 * id is a legacy free-text name shown as it was typed. A bare id never shows.
 */
export function reporterLabel(
  inc: Pick<Incident, 'reported_by' | 'reported_by_name' | 'reported_by_deleted'>,
  t: Translate,
): string {
  if (inc.reported_by_name) return inc.reported_by_name;
  const raw = (inc.reported_by ?? '').trim();
  if (inc.reported_by_deleted || UUID_RE.test(raw)) {
    return raw ? t('incidents.reporterDeleted', 'Utilisateur supprimé') : '';
  }
  return raw;
}

/**
 * The server writes its own timeline entries in English. The ones it writes
 * for every incident read in the interface language (#1878); anything else
 * stays as stored.
 */
export function timelineMessage(message: string, t: Translate): string {
  if (message === 'Incident created') return t('incidents.timeline.created', message);
  // Shape written by IncidentService.CreateIncident for automatic producers.
  const auto = /^Incident opened automatically(?: by rule "(.*?)")?(?: \((.*)\))?$/.exec(message);
  if (auto) {
    const [, rule, detail] = auto;
    return (
      t('incidents.timeline.openedAutomatically', 'Incident opened automatically') +
      (rule ? t('incidents.timeline.byRule', { rule }) : '') +
      (detail ? ` (${detail})` : '')
    );
  }
  // Written by IncidentService.UpdateIncidentLinks (#1933).
  const link = /^(Linked|Unlinked) (risk|asset|control): (.*)$/.exec(message);
  if (link) {
    const [, verb, kind, name] = link;
    return t(`incidents.timeline.${verb === 'Linked' ? 'linked' : 'unlinked'}.${kind}`, {
      name,
    });
  }
  // Written by the severity downgrade (#1964); the text after the colon is what
  // the person typed.
  const down =
    /^Severity downgrade (requested|approved|refused|withdrawn) from (\w+) to (\w+)(?:: ([\s\S]*))?$/.exec(
      message,
    );
  if (down) {
    const [, step, from, to, text] = down;
    return (
      t(`incidents.timeline.downgrade.${step}`, {
        from: t(`incidents.severity.${from}`, from),
        to: t(`incidents.severity.${to}`, to),
      }) + (text ? ` (${text})` : '')
    );
  }
  if (/^Severity downgrade to \w+ cancelled/.test(message)) {
    return t('incidents.timeline.downgrade.cancelled', message);
  }
  return message;
}

const REFUSAL_CODES = [
  'incident_downgrade_needs_approval',
  'incident_downgrade_self_approval',
  'incident_downgrade_pending',
  'incident_post_mortem_required',
  'incident_changed',
];

/** Why the server refused, in the interface language when it is a known rule. */
export function incidentErrorMessage(err: unknown, t: Translate): string {
  const code = apiErrorCodeSync(err);
  return REFUSAL_CODES.includes(code)
    ? t(`incidents.refusal.${code}`, apiErrorMessage(err))
    : apiErrorMessage(err);
}

/** 4 for critical down to 1 for low. */
export const severityRank = (s: IncidentSeverity) => SEVERITIES.length - SEVERITIES.indexOf(s);

export const sevMeta = (s: IncidentSeverity) => SEV[s] ?? SEV.medium;
export const statusMeta = (s: IncidentStatus) => STATUS[s] ?? STATUS.open;

/**
 * The redesign's priority code for an incident (#901): P1 critical, P2 high,
 * P3 medium, P4 low. A display name for the existing severity, not a second
 * scale.
 */
export const PRIORITY_CODE: Record<IncidentSeverity, string> = {
  critical: 'P1',
  high: 'P2',
  medium: 'P3',
  low: 'P4',
};

/** "INC-007": the reference an incident is quoted by in banners and lists. */
export const incidentRef = (id: number) => `INC-${String(id).padStart(3, '0')}`;

// Field keys the post-mortem API lists in `missing`, as a reviewer reads them.
const POST_MORTEM_FIELD_LABEL: Record<string, { fr: string; en: string }> = {
  summary: { fr: 'Résumé', en: 'Summary' },
  root_cause: { fr: 'Cause racine', en: 'Root cause' },
  impact: { fr: 'Impact', en: 'Impact' },
  timeline: { fr: 'Chronologie', en: 'Timeline' },
  corrective_actions: { fr: 'Actions correctives', en: 'Corrective actions' },
};

export function postMortemFieldLabel(key: string, lang: string): string {
  const label = POST_MORTEM_FIELD_LABEL[key];
  if (!label) return key;
  return lang === 'fr' ? label.fr : label.en;
}

/**
 * Why the incident cannot be closed yet, in the interface language, or null
 * when the review does not stand in the way. Built from the view's facts: the
 * server's own `blocks_closure` sentence is English and names raw field keys
 * (#1962).
 */
export function closureBlockMessage(
  view: PostMortemView,
  t: Translate,
  lang: string,
): string | null {
  if (!view.required || view.post_mortem.status === 'published') return null;
  const missing = view.missing ?? [];
  if (missing.length === 0) return t('incidents.closureBlock.unpublished');
  return t('incidents.closureBlock.incomplete', {
    fields: missing.map((m) => postMortemFieldLabel(m, lang)).join(' · '),
  });
}
