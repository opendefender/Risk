// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { catalogs, translate, type LocaleCode } from '../i18n';

/** "risks:read", "compliance:audits:write": what the server checks. */
const PERMISSION_CODE = /\b[a-z_]+(?::(?:[a-z_]+|\*))+/;

/**
 * Rewrites a refusal that names a permission code into a sentence about the
 * member's role (#1333). The server answers `Missing required permission:
 * [risks:delete]`, and screens show the server's message as it comes, so the
 * code reached people who are given roles, not permissions. One place, before
 * any screen reads the error. A refusal that says something else is left alone.
 */
export function hidePermissionCode(
  response: { status?: number; data?: unknown } | undefined,
  lang: LocaleCode,
): void {
  if (response?.status !== 403 || typeof response.data !== 'object' || !response.data) return;
  const data = response.data as Record<string, unknown>;
  for (const key of ['message', 'error', 'details']) {
    const text = data[key];
    if (typeof text === 'string' && PERMISSION_CODE.test(text)) {
      data[key] = translate(catalogs, lang, 'common.roleRefused');
    }
  }
}
