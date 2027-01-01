// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Field-level errors for the asset dialogs (#1863, #1976). Every refused
// attribute is marked at once, in the reader's language: the server says which
// field and why (`field`, `code`), the catalogue says it in words.

import { apiFieldErrors } from '../../lib/apiError';
import type { AttributeBag, AttributeDef } from '../attackSurface/schemaTypes';

type T = (key: string, params?: Record<string, string | number>) => string;

function isBlank(v: unknown): boolean {
  if (v === undefined || v === null) return true;
  if (typeof v === 'string') return v.trim() === '';
  if (Array.isArray(v)) return v.length === 0;
  return false;
}

/** Whether anything was filled in: an untouched bag is not sent at all. */
export function hasAttributes(values: AttributeBag): boolean {
  return Object.values(values).some((v) => !isBlank(v));
}

/** Whether two bags hold the same answers: the order of the keys does not count,
 *  and an emptied field is the same as one never filled. */
export function sameAttributes(a: AttributeBag, b: AttributeBag): boolean {
  return [...new Set([...Object.keys(a), ...Object.keys(b)])].every(
    (k) => (isBlank(a[k]) && isBlank(b[k])) || JSON.stringify(a[k]) === JSON.stringify(b[k]),
  );
}

/**
 * The keys of required attributes left empty, mirroring the server's own check
 * (domain.isBlank): a false boolean or a 0 is an answer, an empty string is not.
 */
export function missingRequiredAttributes(defs: AttributeDef[], values: AttributeBag): string[] {
  return defs.filter((d) => d.required && isBlank(values[d.key])).map((d) => d.key);
}

/** The required attributes left empty, each with its message. */
export function missingAttributeErrors(
  defs: AttributeDef[],
  values: AttributeBag,
  t: T,
): Record<string, string> {
  return Object.fromEntries(
    missingRequiredAttributes(defs, values).map((k) => [k, t('assets.form.requiredAttribute')]),
  );
}

function invalidMessage(def: AttributeDef, t: T): string {
  switch (def.type) {
    case 'number':
    case 'integer':
      if (def.min != null && def.max != null)
        return t('assets.form.invalid.between', { min: def.min, max: def.max });
      if (def.min != null) return t('assets.form.invalid.min', { min: def.min });
      if (def.max != null) return t('assets.form.invalid.max', { max: def.max });
      return t('assets.form.invalid.number');
    case 'ip':
    case 'ip_list':
      return t('assets.form.invalid.ip');
    case 'email':
    case 'url':
    case 'cidr':
    case 'hostname':
    case 'date':
      return t(`assets.form.invalid.${def.type}`);
    default:
      return t('assets.form.invalid.value');
  }
}

/** The attributes a server refusal names, each with its message. */
export function serverAttributeErrors(
  err: unknown,
  defs: AttributeDef[],
  t: T,
): Record<string, string> {
  const out: Record<string, string> = {};
  for (const e of apiFieldErrors(err)) {
    const def = defs.find((d) => d.key === e.field);
    if (!def) continue;
    out[def.key] =
      e.code === 'required' ? t('assets.form.requiredAttribute') : invalidMessage(def, t);
  }
  return out;
}
