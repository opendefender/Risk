// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Access denied, in terms of roles. Members are given a role, never a permission
// code, so the page says which roles open it and who can change theirs (#1333).
// It used to print the code the server checks ("risks:read"), which neither the
// reader nor the administrator can act on: there is no field to paste it into.
//
// It always offers a way out: the parent page if the route has one, the
// dashboard otherwise.

import { useNavigate } from 'react-router';
import { Lock, ArrowLeft } from 'lucide-react';

import { useI18n } from '../hooks/useI18n';
import { rolesGranting } from '../features/rbac/access';
import { useRbacCatalog } from '../features/rbac/useRbac';
import { parentHref } from './routeModel';
import { Button } from './ds';

interface AccessDeniedProps {
  /** The permission the page requires. Used to find the roles; never shown. */
  permission: string;
  /** Set when only administrators may open the page, whatever the business role. */
  adminOnly?: boolean;
  /** The path that was refused, used to offer its parent as a way out. */
  pathname: string;
}

export function AccessDenied({ permission, adminOnly, pathname }: AccessDeniedProps) {
  const { t, locale } = useI18n();
  const navigate = useNavigate();
  const { data: catalog } = useRbacCatalog();
  const roles = adminOnly ? [] : rolesGranting(catalog, permission, locale);

  return (
    <div data-testid="access-denied" className="flex-1 flex items-center justify-center p-8">
      <div className="max-w-md w-full text-center">
        <div className="w-14 h-14 rounded-full flex items-center justify-center mb-5 mx-auto bg-surface-3 text-ink-muted">
          <Lock size={24} strokeWidth={1.75} aria-hidden="true" />
        </div>
        <h1 className="disp text-lg font-title text-ink mb-2">{t('accessDenied.title')}</h1>
        <p className="text-sm text-ink-soft leading-relaxed mb-2">
          {adminOnly ? t('accessDenied.adminOnly') : t('accessDenied.role')}
        </p>
        {roles.length > 0 && (
          <p data-testid="access-denied-roles" className="text-sm text-ink leading-relaxed mb-2">
            {t('accessDenied.roles', { roles: roles.join(', ') })}
          </p>
        )}
        <p className="text-sm text-ink-soft leading-relaxed mb-6">{t('accessDenied.ask')}</p>
        <Button
          variant="secondary"
          icon={ArrowLeft}
          onClick={() => navigate(parentHref(pathname) ?? '/')}
        >
          {t('accessDenied.back')}
        </Button>
      </div>
    </div>
  );
}
