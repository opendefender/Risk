// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// What is kept of an unfinished "New risk" form (#1966). See shared/drafts.

import { z } from 'zod';

export const riskDraftSchema = z.object({
  values: z.object({
    title: z.string(),
    description: z.string(),
    category_id: z.string(),
    owner_id: z.string(),
    probability: z.number().min(0).max(1),
    impact: z.number().min(0).max(10),
    asset_ids: z.array(z.string()),
    tags: z.array(z.string()),
  }),
  mappings: z.array(
    z.object({
      framework_id: z.string(),
      control_id: z.string().nullish(),
      label: z.string(),
    }),
  ),
});

export type RiskDraftValues = z.infer<typeof riskDraftSchema>['values'];
