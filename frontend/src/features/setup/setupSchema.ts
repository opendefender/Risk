// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Client-side validation of the setup form (#1917). Mirrors the server's
// limits: full name and organisation name are required, at most 200
// characters. The password is judged by the server policy through the
// strength meter, not re-implemented here.
//
// Messages are locale keys, resolved by the screen, so the schema stays free
// of any language.

import { z } from 'zod';

export const SETUP_NAME_MAX = 200;

export const setupSchema = z.object({
  token: z.string().trim().min(1, 'setup.errors.tokenRequired'),
  fullName: z
    .string()
    .trim()
    .min(1, 'setup.errors.fullNameRequired')
    .max(SETUP_NAME_MAX, 'setup.errors.fullNameTooLong'),
  email: z
    .string()
    .trim()
    .min(1, 'setup.errors.emailRequired')
    .pipe(z.email('setup.errors.emailInvalid')),
  password: z.string().min(1, 'setup.errors.passwordRequired'),
  organizationName: z
    .string()
    .trim()
    .min(1, 'setup.errors.organizationRequired')
    .max(SETUP_NAME_MAX, 'setup.errors.organizationTooLong'),
});

export type SetupFormValues = z.input<typeof setupSchema>;
export type SetupField = keyof SetupFormValues;

/** Display order, which is also the order focus lands on the first error. */
export const SETUP_FIELDS: readonly SetupField[] = [
  'token',
  'fullName',
  'email',
  'password',
  'organizationName',
];

export type SetupFieldErrors = Partial<Record<SetupField, string>>;

/** Locale keys of the failing fields, first issue per field. */
export function validateSetup(values: SetupFormValues): SetupFieldErrors {
  const parsed = setupSchema.safeParse(values);
  if (parsed.success) return {};
  const errors: SetupFieldErrors = {};
  for (const issue of parsed.error.issues) {
    const field = issue.path[0];
    if (typeof field === 'string' && SETUP_FIELDS.includes(field as SetupField)) {
      const key = field as SetupField;
      if (!errors[key]) errors[key] = issue.message;
    }
  }
  return errors;
}
