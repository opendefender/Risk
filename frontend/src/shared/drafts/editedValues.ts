// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// A settings form edits something that already exists, and that somebody else may
// change meanwhile. Its draft is the edited fields only (#2036): resuming it must
// not put back an old value of a field the person never touched.

import type { FieldValues, Path, PathValue, UseFormSetValue } from 'react-hook-form';

export function editedValues<V extends FieldValues>(values: V, edited: object): Partial<V> {
  return Object.fromEntries(
    Object.entries(values).filter(([field]) => field in edited),
  ) as Partial<V>;
}

export function putBack<V extends FieldValues>(
  kept: Partial<V>,
  setValue: UseFormSetValue<V>,
): void {
  for (const [field, value] of Object.entries(kept)) {
    setValue(field as Path<V>, value as PathValue<V, Path<V>>, { shouldDirty: true });
  }
}
