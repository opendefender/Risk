// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The next review as a day. The API keeps an instant; the person picks a day in
// their own calendar. Noon, local time, keeps that day the same for a colleague
// a few time zones away.

const pad = (n: number) => String(n).padStart(2, '0');

/** An instant to the value of <input type="date">, '' when there is none. */
export function toDay(iso: string | null | undefined): string {
  if (!iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

/** The value of <input type="date"> to an instant, null when it is not a day. */
export function fromDay(day: string): string | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(day);
  if (!m) return null;
  const d = new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]), 12);
  return toDay(d.toISOString()) === day ? d.toISOString() : null;
}

/** The first day a review can be planned on: tomorrow. */
export function firstReviewDay(now: Date): string {
  return toDay(new Date(now.getFullYear(), now.getMonth(), now.getDate() + 1, 12).toISOString());
}
