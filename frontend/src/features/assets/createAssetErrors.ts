// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Field-level errors for the asset creation dialog (#1863). A missing required
// attribute used to come back as a 400 ("Moteur is required") that the dialog
// never showed: the person clicked "Ajouter" and nothing happened.

import type { AttributeBag, AttributeDef } from '../attackSurface/schemaTypes';

function isBlank(v: unknown): boolean {
  if (v === undefined || v === null) return true;
  if (typeof v === 'string') return v.trim() === '';
  if (Array.isArray(v)) return v.length === 0;
  return false;
}

/**
 * The keys of required attributes left empty, mirroring the server's own check
 * (domain.isBlank): a false boolean or a 0 is an answer, an empty string is not.
 */
export function missingRequiredAttributes(defs: AttributeDef[], values: AttributeBag): string[] {
  return defs.filter((d) => d.required && isBlank(values[d.key])).map((d) => d.key);
}

/**
 * The attribute a server validation message names, when it names one by its
 * label ("Moteur is required"), so the dialog can mark that field.
 */
export function attributeForServerError(defs: AttributeDef[], message: string): string | null {
  const m = /^(.+) is required$/.exec(message.trim());
  if (!m) return null;
  const label = m[1].trim();
  const def = defs.find((d) => d.label === label || d.label_en === label);
  return def ? def.key : null;
}
