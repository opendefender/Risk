// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Access in the words people use (#1333). Members are given ROLES; the codes the
// server checks ("risks:read") are how a role is built and mean nothing to the
// person reading the screen. These helpers turn a code into the server
// catalogue's own label, or into the roles that hold it.

import { matchesPermissionPattern } from '../../utils/rbacHelpers';
import type { BusinessRole, RBACCatalog } from './rbacService';

const labelOf = (o: { label_fr: string; label_en: string }, locale: string) =>
  locale === 'fr' ? o.label_fr : o.label_en;

/** The names of the business roles that hold a permission, in catalogue order. */
export function rolesGranting(
  catalog: RBACCatalog | undefined,
  permission: string,
  locale: string,
): string[] {
  const holds = (r: BusinessRole) =>
    r.permissions.some((held) => matchesPermissionPattern(held, permission));
  return (catalog?.business_roles ?? []).filter(holds).map((r) => labelOf(r, locale));
}

/** The catalogue label of a permission, or undefined when it has none. */
export function permissionLabel(
  catalog: RBACCatalog | undefined,
  permission: string,
  locale: string,
): string | undefined {
  const def = catalog?.permissions.find((p) => p.key === permission);
  return def && labelOf(def, locale);
}
