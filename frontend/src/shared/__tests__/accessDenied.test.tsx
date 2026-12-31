// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Access is explained in roles, never in permission codes (#1333).

import { readFileSync, readdirSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it, vi } from 'vitest';

import { hidePermissionCode } from '../../lib/permissionMessage';
import { AccessDenied } from '../AccessDenied';

vi.mock('../../features/rbac/useRbac', () => ({
  useRbacCatalog: () => ({
    data: {
      permissions: [],
      business_roles: [
        { key: 'rssi', label_fr: 'RSSI', label_en: 'CISO', permissions: ['risks:*'] },
        { key: 'auditor', label_fr: 'Auditeur', label_en: 'Auditor', permissions: ['risks:read'] },
        { key: 'dsi', label_fr: 'DSI', label_en: 'CIO', permissions: ['assets:read'] },
      ],
    },
  }),
}));

const show = (adminOnly = false) =>
  render(
    <MemoryRouter>
      <AccessDenied permission="risks:read" adminOnly={adminOnly} pathname="/risks" />
    </MemoryRouter>,
  );

describe('AccessDenied', () => {
  it('names the roles that open the page, and never the code', () => {
    show();
    const roles = screen.getByTestId('access-denied-roles');
    expect(roles).toHaveTextContent(/RSSI|CISO/);
    expect(roles).toHaveTextContent(/Auditeur|Auditor/);
    expect(roles).not.toHaveTextContent(/DSI|CIO/);
    expect(screen.getByTestId('access-denied')).not.toHaveTextContent('risks:read');
  });

  it('says so when only administrators may open it', () => {
    show(true);
    expect(screen.queryByTestId('access-denied-roles')).toBeNull();
    expect(screen.getByTestId('access-denied')).toHaveTextContent(/administrat/i);
  });
});

describe('hidePermissionCode', () => {
  it('replaces a refusal that names a code', () => {
    const res = { status: 403, data: { message: 'Missing required permission: [risks:delete]' } };
    hidePermissionCode(res, 'fr');
    expect(res.data.message).toBe('Votre rôle ne permet pas cette action.');
  });

  it('leaves other refusals and other statuses alone', () => {
    const mfa = { status: 403, data: { error: 'MFA enrolment required' } };
    hidePermissionCode(mfa, 'fr');
    expect(mfa.data.error).toBe('MFA enrolment required');
    const bad = { status: 400, data: { error: 'port:must be a number' } };
    hidePermissionCode(bad, 'fr');
    expect(bad.data.error).toBe('port:must be a number');
  });
});

describe('screens', () => {
  it('print no permission code in a sentence', () => {
    const root = resolve(__dirname, '../..');
    const files = readdirSync(root, { recursive: true, encoding: 'utf8' }).filter(
      (f) => /\.(tsx|json)$/.test(f) && !f.includes('__tests__'),
    );
    const guilty = files.filter((f) =>
      /permissions? (?:\$\{|[a-z_]+:[a-z]+)|[a-z_]+:(?:read|create|update|delete|write|manage) permission/i.test(
        readFileSync(join(root, f), 'utf8').replace(/^\s*(?:\/\/|\*|\/\*).*$/gm, ''),
      ),
    );
    expect(guilty).toEqual([]);
  });
});
