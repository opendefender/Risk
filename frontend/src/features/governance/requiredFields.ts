// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// What each governance window needs before it is sent (#1987), mirroring the
// server's own rules. Messages are translation keys.

import { z } from 'zod';

const filled = (key: string) => z.string().trim().min(1, `governance.missing.${key}`);

export const approvalSchema = z.object({ title: filled('approvalTitle') });

export const delegationSchema = z.object({
  delegateId: z
    .string()
    .nullable()
    .refine((v) => Boolean(v), 'governance.missing.delegate'),
  permissions: z.array(z.string()).min(1, 'governance.missing.permissions'),
  endsAt: filled('endsAt').refine(
    // An empty date already has its own message.
    (v) => v === '' || new Date(v).getTime() > Date.now(),
    'governance.missing.endsAtPast',
  ),
});

export const workflowSchema = z.object({
  name: filled('workflowName'),
  steps: z.array(z.unknown()).min(1, 'governance.missing.steps'),
});

/** The first message of each refused field, by field name; {} when all is there. */
export function missingFields(schema: z.ZodType, values: unknown): Record<string, string> {
  const parsed = schema.safeParse(values);
  if (parsed.success) return {};
  const found: Record<string, string> = {};
  for (const issue of parsed.error.issues) found[String(issue.path[0])] ??= issue.message;
  return found;
}
