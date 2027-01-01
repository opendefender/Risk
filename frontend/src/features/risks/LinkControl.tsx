// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Linking an existing risk to a control: one click, saved at once, undone from
// the toast (#1976).

import { useNavigate } from 'react-router';
import { toast } from 'sonner';
import { useI18n } from '../../hooks/useI18n';
import { ControlPicker } from './ControlPicker';
import { mappingKey, type MappingDraft } from './controlSearch';
import { useCreateMapping, useDeleteMapping, useRiskMappings } from './useTaxonomy';

export function LinkControl({
  riskId,
  about,
  autoFocus,
}: {
  riskId: string;
  about: string;
  autoFocus?: boolean;
}) {
  const { t } = useI18n();
  const navigate = useNavigate();
  const { data: mappings } = useRiskMappings(riskId);
  const create = useCreateMapping(riskId);
  const remove = useDeleteMapping(riskId);

  const link = async ({ label, framework_id, control_id }: MappingDraft) => {
    if (create.isPending) return;
    try {
      const saved = await create.mutateAsync({ framework_id, control_id: control_id ?? null });
      toast.success(t('controlLink.linked', { label }), {
        action: {
          label: t('controlLink.undo'),
          // A promise, not mutate's callbacks: the picker may be gone by then.
          onClick: () => {
            remove
              .mutateAsync(saved.id)
              .catch(() => toast.error(t('controlLink.unlinkFailed', { label })));
          },
        },
      });
    } catch {
      toast.error(t('controlLink.linkFailed', { label }));
    }
  };

  return (
    <ControlPicker
      about={about}
      taken={new Set((mappings ?? []).map(mappingKey))}
      onPick={(draft) => void link(draft)}
      onImportFramework={() => navigate('/compliance')}
      autoFocus={autoFocus}
    />
  );
}
