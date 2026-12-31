// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { useI18n } from '../hooks/useI18n';
import { usePermissions } from '../hooks/usePermissions';
import { ViewSwitch } from './ViewSwitch';

/** Dashboard / executive view. The executive view reads risks. */
export function DashboardViews({ active }: { active: 'overview' | 'executive' }) {
  const { t } = useI18n();
  const { can } = usePermissions();
  if (!can('risks:read')) return null;
  return (
    <ViewSwitch
      label={t('views.dashboard.label')}
      views={[
        { to: '/', label: t('views.dashboard.overview'), active: active === 'overview' },
        {
          to: '/?view=executive',
          label: t('views.dashboard.executive'),
          active: active === 'executive',
          testId: 'view-executive',
        },
      ]}
    />
  );
}

export function AssetViews({ active }: { active: 'list' | 'topology' }) {
  const { t } = useI18n();
  return (
    <ViewSwitch
      label={t('views.assets.label')}
      views={[
        { to: '/assets', label: t('views.assets.list'), active: active === 'list' },
        {
          to: '/assets/topology',
          label: t('views.assets.topology'),
          active: active === 'topology',
          testId: 'view-topology',
        },
      ]}
    />
  );
}

export function AssistantViews({ active }: { active: 'questions' | 'emerging' }) {
  const { t } = useI18n();
  return (
    <ViewSwitch
      label={t('views.assistant.label')}
      views={[
        {
          to: '/recommendations',
          label: t('views.assistant.questions'),
          active: active === 'questions',
        },
        {
          to: '/ai/emerging-risks',
          label: t('views.assistant.emerging'),
          active: active === 'emerging',
          testId: 'view-emerging',
        },
      ]}
    />
  );
}
