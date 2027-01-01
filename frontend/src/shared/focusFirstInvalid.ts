// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

const FOCUSABLE = 'input, select, textarea, button';

/**
 * Takes the reader to the first field a refused submit marked (#1987), once
 * React has painted the marks. A group is marked with `data-invalid`, because
 * `aria-invalid` means nothing on it; its first control takes the focus.
 */
export function focusFirstInvalid(root: HTMLElement | null): void {
  requestAnimationFrame(() => {
    const marked = root?.querySelector<HTMLElement>('[aria-invalid="true"], [data-invalid="true"]');
    const target = marked?.matches(FOCUSABLE)
      ? marked
      : marked?.querySelector<HTMLElement>(FOCUSABLE);
    target?.focus();
  });
}
