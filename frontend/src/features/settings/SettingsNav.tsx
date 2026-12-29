// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The Settings menu. It takes the place of the main navigation in the sidebar
// while Settings are open (#1333): two menus side by side looked the same, took
// 470 px before the first field, and left the reader to work out which was which.

import { Link, useLocation } from 'react-router';
import {
  ArrowLeft,
  AlertTriangle,
  Bell,
  Building2,
  CreditCard,
  KeyRound,
  Lock,
  Plug,
  Shield,
  SlidersHorizontal,
  UserRound,
  Users,
  type LucideIcon,
} from 'lucide-react';

import { usePermissions } from '../../hooks/usePermissions';
import { useI18n } from '../../hooks/useI18n';
import { cn } from '../../shared/ds/cn';
import { useIsSelfHosted } from '../billing/useEntitlements';
import {
  SETTINGS_GROUPS,
  settingsTabFrom,
  settingsTabPath,
  settingsTabShown,
  settingsTabAdminOnly,
  settingsTabVisible,
  type TabKey,
} from './settingsTabs';

const TAB_ICON: Record<TabKey, LucideIcon> = {
  profile: UserRound,
  security: Lock,
  notif: Bell,
  general: Building2,
  members: Users,
  policies: Shield,
  billing: CreditCard,
  integrations: Plug,
  tokens: KeyRound,
  fields: SlidersHorizontal,
  danger: AlertTriangle,
};

const ROW =
  'relative flex items-center gap-[11px] h-[34px] px-2.5 mb-px rounded-[8px] text-[13px] font-medium transition-colors';

export default function SettingsNav({
  backTo,
  collapsed,
  pendingInvitations,
}: {
  /** The page the reader came from. */
  backTo: string;
  collapsed: boolean;
  pendingInvitations: number;
}) {
  const { t } = useI18n();
  const { pathname, search } = useLocation();
  const selfHosted = useIsSelfHosted();
  const admin = usePermissions().isAdmin();
  const shown = settingsTabShown(settingsTabFrom(pathname, search), selfHosted, 'general');

  return (
    <nav
      aria-label={t('settings.menu')}
      className="flex-1 overflow-y-auto overflow-x-hidden px-2.5 pt-1 pb-2.5 motion-safe:animate-or-fadeup"
    >
      <Link
        to={backTo}
        data-testid="settings-back"
        title={t('settings.back')}
        aria-label={t('settings.back')}
        className={cn(
          ROW,
          'mb-4 text-fg-secondary hover:bg-surface-3 hover:text-fg-primary',
          collapsed && 'justify-center px-0',
        )}
      >
        <ArrowLeft size={17} strokeWidth={1.75} className="shrink-0 text-fg-muted" />
        {!collapsed && <span>{t('settings.back')}</span>}
      </Link>
      {SETTINGS_GROUPS.map((g) => (
        <div
          key={g.key}
          role="group"
          aria-label={t(`settings.group.${g.key}`)}
          className="mb-[14px]"
        >
          {!collapsed && g.key !== 'danger' && (
            <div className="text-xs font-medium text-ink-muted px-2.5 pb-1.5">
              {t(`settings.group.${g.key}`)}
            </div>
          )}
          {(g.tabs as readonly TabKey[])
            .filter((k) => settingsTabVisible(k, selfHosted) && (admin || !settingsTabAdminOnly(k)))
            .map((k) => {
              const Icon = TAB_ICON[k];
              const active = shown === k;
              const label = t(`settings.tab.${k}.label`);
              return (
                <Link
                  key={k}
                  to={settingsTabPath(k)}
                  data-testid={`settings-tab-${k}`}
                  aria-current={active ? 'page' : undefined}
                  title={label}
                  className={cn(
                    ROW,
                    active
                      ? 'bg-surface-3 text-fg-primary'
                      : 'text-fg-secondary hover:bg-surface-3 hover:text-fg-primary',
                    collapsed && 'justify-center px-0',
                  )}
                >
                  <span
                    aria-hidden="true"
                    className="absolute -left-2.5 top-[7px] bottom-[7px] w-[2px] rounded-r-[2px]"
                    style={{ background: active ? 'var(--accent)' : 'transparent' }}
                  />
                  <Icon
                    size={17}
                    strokeWidth={1.75}
                    aria-hidden="true"
                    className={cn('shrink-0', active ? 'text-accent' : 'text-fg-muted')}
                  />
                  {!collapsed && <span className="flex-1 truncate">{label}</span>}
                  {!collapsed && k === 'members' && pendingInvitations > 0 && (
                    <span
                      data-testid="settings-members-badge"
                      className="tabular-nums text-[10.5px] min-w-[18px] h-[18px] px-[5px] rounded-[9px] flex items-center justify-center bg-info-surface text-info-text"
                    >
                      {pendingInvitations}
                    </span>
                  )}
                </Link>
              );
            })}
        </div>
      ))}
    </nav>
  );
}
