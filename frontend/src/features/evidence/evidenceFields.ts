// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// What a proof without a file needs (#1987): a title, and a link or a
// description to back it. A file brings its own name and is proof enough.

import { z } from 'zod';

const evidenceWithoutFile = z
  .object({ title: z.string(), externalUrl: z.string(), description: z.string() })
  .superRefine((v, ctx) => {
    if (!v.title.trim()) ctx.addIssue({ code: 'custom', path: ['title'] });
    if (!v.externalUrl.trim() && !v.description.trim()) {
      ctx.addIssue({ code: 'custom', path: ['substance'] });
    }
  });

/** The fields still missing: `title`, `substance`, both or none. */
export function missingEvidenceFields(values: z.input<typeof evidenceWithoutFile>): Set<string> {
  const parsed = evidenceWithoutFile.safeParse(values);
  return new Set(parsed.success ? [] : parsed.error.issues.map((i) => String(i.path[0])));
}
