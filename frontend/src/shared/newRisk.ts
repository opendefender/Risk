// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Opening "New risk" from anywhere. The dialog is mounted once, in the shell
// (App.tsx), which also checks that the member may create a risk.

export const NEW_RISK_EVENT = 'openrisk:new-risk';

/** The longest title the form accepts. */
export const RISK_TITLE_MAX = 100;

/** Opens the dialog, with a starting title when there is one (a search). */
export function openNewRisk(title?: string): void {
  window.dispatchEvent(
    new CustomEvent(NEW_RISK_EVENT, {
      detail: title ? { title: title.trim().slice(0, RISK_TITLE_MAX) } : null,
    }),
  );
}

/** The starting title an event carries, '' when it has none. */
export function newRiskTitle(event: Event): string {
  if (!(event instanceof CustomEvent)) return '';
  const detail: unknown = event.detail;
  if (typeof detail !== 'object' || detail === null || !('title' in detail)) return '';
  return typeof detail.title === 'string' ? detail.title : '';
}
