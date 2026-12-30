// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Pure helpers of the post-mortem page (#1941): the client-side rules checked
// before every autosave, the mapping from the incident's own timeline to
// review moments, and the conversions the form needs. The server remains the
// authority (PostMortemService.Save); these only stop a save that is bound to
// be refused.

import { z } from 'zod';
import type {
  CorrectiveAction,
  IncidentTimelineEvent,
  PostMortem,
  PostMortemInput,
  PostMortemTimelineEntry,
} from './incidentService';

type Tr = (fr: string, en: string) => string;

const PRIORITIES = ['critical', 'high', 'medium', 'low'] as const;
const TEXT_MAX = 20000;

/**
 * The rules a draft must meet before it is sent. `riskIds` are the risks the
 * incident is linked to: the only ones a corrective action may name.
 */
export function postMortemSchema(tr: Tr, riskIds: readonly string[]) {
  const long = z
    .string()
    .max(TEXT_MAX, tr(`${TEXT_MAX} caractères au plus.`, `At most ${TEXT_MAX} characters.`));
  return z.object({
    summary: long,
    root_cause: long,
    contributing_factors: long.optional(),
    impact: long,
    detection: long.optional(),
    what_went_well: long.optional(),
    lessons_learned: long.optional(),
    timeline: z.array(
      z.object({
        at: z
          .string()
          .refine(
            (v) => !Number.isNaN(Date.parse(v)),
            tr(
              'Un moment de la chronologie n’a pas de date valide.',
              'A timeline moment has no valid date.',
            ),
          ),
        title: z
          .string()
          .max(500, tr('Un moment : 500 caractères au plus.', 'A moment: at most 500 characters.')),
        detail: z.string().max(TEXT_MAX).optional(),
        kind: z.enum(['detection', 'escalation', 'mitigation', 'resolution', 'note']).optional(),
      }),
    ),
    corrective_actions: z.array(
      z.object({
        id: z.string(),
        title: z
          .string()
          .max(
            300,
            tr('Une action : 300 caractères au plus.', 'An action: at most 300 characters.'),
          ),
        priority: z.enum(PRIORITIES).optional(),
        status: z.string(),
        due_date: z.string().nullable().optional(),
        risk_id: z
          .string()
          .optional()
          .refine(
            (v) => !v || riskIds.includes(v),
            tr(
              'Une action corrective vise un risque qui n’est pas lié à cet incident.',
              'A corrective action names a risk this incident is not linked to.',
            ),
          ),
      }),
    ),
  });
}

/** The first rule a draft breaks, or null when it may be saved. */
export function firstPostMortemError(
  form: PostMortemInput,
  tr: Tr,
  riskIds: readonly string[],
): string | null {
  const res = postMortemSchema(tr, riskIds).safeParse(form);
  return res.success
    ? null
    : (res.error.issues[0]?.message ?? tr('Formulaire invalide', 'Invalid form'));
}

/** The editable body of a stored review. */
export function toPostMortemInput(pm: PostMortem): PostMortemInput {
  return {
    summary: pm.summary ?? '',
    root_cause: pm.root_cause ?? '',
    contributing_factors: pm.contributing_factors ?? '',
    impact: pm.impact ?? '',
    detection: pm.detection ?? '',
    what_went_well: pm.what_went_well ?? '',
    lessons_learned: pm.lessons_learned ?? '',
    timeline: pm.timeline ?? [],
    corrective_actions: pm.corrective_actions ?? [],
  };
}

/** What a recorded incident event means in a review's chronology. */
function kindOf(eventType: string): PostMortemTimelineEntry['kind'] {
  if (eventType === 'severity_change' || eventType === 'assignment') return 'escalation';
  return 'note';
}

/** Same instant and same words: the moment is already in the review. */
function sameMoment(a: PostMortemTimelineEntry, at: string, title: string): boolean {
  return Date.parse(a.at) === Date.parse(at) && a.title.trim() === title.trim();
}

export function isImported(
  timeline: readonly PostMortemTimelineEntry[],
  ev: IncidentTimelineEvent,
): boolean {
  return timeline.some((t) => sameMoment(t, ev.created_at, ev.message));
}

/**
 * Adds the incident's recorded events to the review's chronology, skipping
 * those already there, and keeps the result in time order.
 */
export function importTimelineEvents(
  timeline: readonly PostMortemTimelineEntry[],
  events: readonly IncidentTimelineEvent[],
): PostMortemTimelineEntry[] {
  const added = events
    .filter((ev) => !isImported(timeline, ev))
    .map<PostMortemTimelineEntry>((ev) => ({
      at: ev.created_at,
      title: ev.message,
      kind: kindOf(ev.event_type),
    }));
  if (added.length === 0) return [...timeline];
  return [...timeline, ...added].sort((a, b) => Date.parse(a.at) - Date.parse(b.at));
}

/** ISO instant → the local value a datetime-local input expects. */
export function toLocalInput(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/** A datetime-local value → ISO, or null when the input was cleared. */
export function fromLocalInput(value: string): string | null {
  if (!value) return null;
  const d = new Date(value);
  return Number.isNaN(d.getTime()) ? null : d.toISOString();
}

export function newCorrectiveAction(): CorrectiveAction {
  return { id: '', title: '', priority: 'medium', status: 'open' };
}
