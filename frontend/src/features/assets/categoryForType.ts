// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

import type { ASSET_TYPES } from '../../types/asset';
import type { AssetCategory } from '../attackSurface/schemaTypes';

/**
 * The inventory type → the typed attribute category. There is one type field in
 * the asset form; the category (which selects the attribute schema) is derived
 * from it, so the two vocabularies cannot disagree and the user is asked once.
 */
export const CATEGORY_FOR_TYPE: Partial<Record<(typeof ASSET_TYPES)[number], AssetCategory>> = {
  Server: 'server',
  Laptop: 'workstation',
  Application: 'application',
  SaaS: 'application',
  Database: 'database',
  Network: 'network',
  Cloud: 'cloud',
  Storage: 'cloud',
  Supplier: 'vendor',
  Data: 'data_processing',
  User: 'workstation',
};
