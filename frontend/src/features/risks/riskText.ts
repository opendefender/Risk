// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The rules of a risk's title and scenario, the same where a risk is created,
// edited in the form, and edited in place in the panel.

import { z } from 'zod';
import { RISK_TITLE_MAX } from '../../shared/newRisk';

type Translate = (key: string) => string;

export const riskTitleSchema = (t: Translate) =>
  z
    .string()
    .trim()
    .min(4, t('risks.new.errors.titleShort'))
    .max(RISK_TITLE_MAX, t('risks.new.errors.titleLong'));

/** The scenario is optional: emptying it is a valid edit. */
export const riskScenarioSchema = (t: Translate) =>
  z.string().max(5000, t('risks.new.errors.descriptionLong'));
