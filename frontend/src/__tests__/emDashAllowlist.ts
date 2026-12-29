// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The em dashes that are necessary. One entry per exact string: `where` is the
// file under `src/` (or `locales/xx.json#key`), `text` is the whole string and
// `reason` says why no other punctuation does the job. A template literal is
// written as in the source, `${...}` included. An entry that matches nothing
// fails the guard, so remove it with its string. See docs/COPY_GUIDE.md.

import type { AllowEntry } from './emDashScanner';

export const ALLOWLIST: readonly AllowEntry[] = [
  {
    where: 'features/auth/AuthLayout.tsx',
    text: '— ',
    reason: "Typographic convention: the dash before a quotation's author.",
  },
  ...[' — espace', ' — workspace'].map((text) => ({
    where: 'features/onboarding/wizard/orgName.ts',
    text,
    reason: 'Not copy: the suffix the parser strips from organisation names already stored.',
  })),
];
