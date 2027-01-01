// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

import { useUnsavedChangesGuard } from '../../../shared/useUnsavedChangesGuard';
import { ScoreLevelFields } from '../ScoreLevelFields';
import { riskScenarioSchema, riskTitleSchema } from '../riskText';
import { useEffect, useId, useMemo } from 'react';
import { Controller, useForm } from 'react-hook-form';
import { z } from 'zod';
import { zodResolver } from '@hookform/resolvers/zod';

import type { Risk, RiskPayload } from '../../../hooks/useRiskStore';
import { useAssetStore } from '../../../hooks/useAssetStore';
import { Button, Field, Input, TagInput, Modal } from '../../../shared/ds';
import { useI18n } from '../../../hooks/useI18n';
import { useRiskTagLabels } from '../useRiskTagLabels';
import { useImportedFrameworks } from '../useTaxonomy';

const riskSchema = (t: (key: string) => string) =>
  z.object({
    // The rules of the creation form: what it accepts can be saved again here.
    title: riskTitleSchema(t),
    description: riskScenarioSchema(t),
    // THE SCORE ENGINE SCALES, not 1-5. Score = Probability (0.0-1.0) x Impact
    // (0.0-10.0) x AssetCriticality. This form used to declare 1-5 for both, which
    // broke saving in two independent ways: loading any real risk (probability
    // 0.7) failed `min(1)` so zodResolver refused to submit and the Save button
    // did nothing at all, and any value the 1-5 picker could produce failed the
    // server's `max=1` on probability. CreateRiskModal always used the right
    // scale — the two forms simply disagreed.
    impact: z.number().min(0).max(10),
    probability: z.number().min(0).max(1),
    // TagInput holds the parsed array directly (#631). This used to be a
    // comma-separated string split on submit — and before that, a z.array bound to
    // a string input, which made zodResolver reject EVERY save. Holding one shape
    // end to end is what stops that class of defect recurring.
    tags: z.array(z.string()),
    asset_ids: z.array(z.string()).optional(),
    frameworks: z.array(z.string()).optional(),
  });

type RiskFormData = z.infer<ReturnType<typeof riskSchema>>;

/** The fields this form reads. The register passes a full Risk; the tests pass
 * only these, which is why the prop is not the whole Risk type. */
export type EditableRisk = Pick<
  Risk,
  'id' | 'title' | 'description' | 'impact' | 'probability' | 'tags'
> &
  Partial<Pick<Risk, 'assets' | 'frameworks' | 'score'>>;

interface EditRiskModalProps {
  isOpen: boolean;
  onClose: () => void;
  risk: EditableRisk | null;
  /** Sends the changed fields. Resolves to false when the server refused: the
   *  window then stays open. The caller says so, and offers "Undo". */
  onSave: (patch: RiskPayload, before: RiskPayload) => Promise<boolean>;
}

const sameItems = (a: string[] = [], b: string[] = []) =>
  a.length === b.length && a.every((id) => b.includes(id));

/** What the form changes, and what it was. Only that is sent: this window may have
 *  been open while someone else worked on the same risk, and "Undo" must not touch
 *  their fields. */
function changesOf(risk: EditableRisk, data: RiskFormData) {
  const before: RiskPayload = {};
  const patch: RiskPayload = {};
  const changed = (key: string, was: unknown, now: unknown, same: boolean) => {
    if (same) return;
    before[key] = was;
    patch[key] = now;
  };
  const was = {
    title: risk.title,
    description: risk.description ?? '',
    tags: risk.tags ?? [],
    asset_ids: (risk.assets ?? []).map((a) => a.id),
    frameworks: risk.frameworks ?? [],
  };
  changed('title', was.title, data.title, data.title === was.title);
  changed('description', was.description, data.description, data.description === was.description);
  changed('probability', risk.probability, data.probability, data.probability === risk.probability);
  changed('impact', risk.impact, data.impact, data.impact === risk.impact);
  changed('tags', was.tags, data.tags, sameItems(data.tags, was.tags));
  changed('asset_ids', was.asset_ids, data.asset_ids, sameItems(data.asset_ids, was.asset_ids));
  changed(
    'frameworks',
    was.frameworks,
    data.frameworks,
    sameItems(data.frameworks, was.frameworks),
  );
  return { patch, before };
}

export const EditRiskModal = ({ isOpen, onClose, risk, onSave }: EditRiskModalProps) => {
  const { assets, fetchAssets } = useAssetStore();

  const formId = useId();
  const { t } = useI18n();
  const imported = useImportedFrameworks();
  const tagLabels = useRiskTagLabels();
  const schema = useMemo(() => riskSchema(t), [t]);

  const {
    register,
    handleSubmit,
    setValue,
    watch,
    control,
    formState: { errors, isSubmitting },
    reset,
  } = useForm<RiskFormData>({
    resolver: zodResolver(schema),
    defaultValues: {
      impact: 5,
      probability: 0.5,
      asset_ids: [],
      tags: [],
      frameworks: [],
    },
  });

  useEffect(() => {
    if (isOpen) fetchAssets();
    if (risk) {
      // The saved values are the form's starting point: putting them back by hand
      // is not a change (#833).
      reset({
        title: risk.title || '',
        description: risk.description || '',
        impact: typeof risk.impact === 'number' ? risk.impact : 5,
        probability: typeof risk.probability === 'number' ? risk.probability : 0.5,
        tags: risk.tags || [],
        asset_ids: (risk.assets || []).map((a) => a.id),
        frameworks: risk.frameworks || [],
      });
    } else {
      reset();
    }
  }, [isOpen, risk, reset, fetchAssets]);

  const selectedAssetIds = watch('asset_ids') || [];
  const selectedFrameworks = watch('frameworks') || [];
  const toggleAsset = (assetId: string) => {
    const current = selectedAssetIds;
    if (current.includes(assetId))
      setValue(
        'asset_ids',
        current.filter((id: string) => id !== assetId),
        { shouldValidate: true },
      );
    else setValue('asset_ids', [...current, assetId], { shouldValidate: true });
  };

  // The organization's own frameworks (#1976). A reference saved earlier that is
  // not one of them stays listed, so it can be seen and removed.
  const importedNames = (imported.data ?? []).map((f) => f.name);
  const frameworksList = [
    ...importedNames,
    ...[...new Set([...(risk?.frameworks ?? []), ...selectedFrameworks])].filter(
      (f) => !importedNames.includes(f),
    ),
  ];
  const toggleFramework = (f: string) => {
    const current = selectedFrameworks;
    if (current.includes(f))
      setValue(
        'frameworks',
        current.filter((v: string) => v !== f),
        { shouldValidate: true },
      );
    else setValue('frameworks', [...current, f], { shouldValidate: true });
  };

  const onSubmit = async (data: RiskFormData) => {
    if (!risk) return;
    const { patch, before } = changesOf(risk, data);
    if (Object.keys(patch).length === 0 || (await onSave(patch, before))) onClose();
  };

  const close = () => {
    reset();
    onClose();
  };
  // Compared with the risk itself: the lists of assets and frameworks count too,
  // and putting a value back leaves nothing to lose.
  const unsaved = risk !== null && Object.keys(changesOf(risk, watch()).patch).length > 0;
  const guard = useUnsavedChangesGuard(isOpen && unsaved, { close });
  const handleClose = () => {
    // The answer is on its way: it closes the window, or says why it was refused.
    if (!isSubmitting) guard.leave(close);
  };

  return (
    <>
      <Modal
        open={isOpen}
        onClose={handleClose}
        title={t('risks.editRisk')}
        closeLabel={t('common.close')}
        footer={
          <>
            <Button variant="secondary" onClick={handleClose} disabled={isSubmitting}>
              {t('common.cancel')}
            </Button>
            <Button variant="primary" type="submit" form={formId} loading={isSubmitting}>
              {t('common.save')}
            </Button>
          </>
        }
      >
        <form id={formId} onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <Field
            label={t('risks.fieldTitle')}
            message={errors.title?.message}
            status={errors.title?.message ? 'invalid' : 'default'}
          >
            <Input {...register('title')} disabled={isSubmitting} autoFocus />
          </Field>

          <div className="space-y-1.5">
            <label
              htmlFor="edit-risk-description"
              className="text-xs font-medium text-fg-secondary"
            >
              {t('risks.fieldDescription')}
            </label>
            <textarea
              id="edit-risk-description"
              {...register('description')}
              rows={4}
              disabled={isSubmitting}
              className={`w-full bg-surface-1 border ${errors.description ? 'border-danger' : 'border-border'} rounded-lg p-3 text-sm text-fg-primary focus:ring-2 focus:ring-primary/50 outline-none resize-none transition-colors ${isSubmitting ? 'opacity-70' : ''}`}
            />
            {errors.description && (
              <p className="text-xs text-danger-text mt-1">{errors.description?.message}</p>
            )}
          </div>

          <ScoreLevelFields
            idPrefix="edit-risk"
            probability={watch('probability')}
            impact={watch('impact')}
            onProbability={(v) => setValue('probability', v, { shouldDirty: true })}
            onImpact={(v) => setValue('impact', v, { shouldDirty: true })}
            disabled={isSubmitting}
          />

          {/* Assets selector */}
          <div className="space-y-2 pt-2">
            {/* A <label> with no control names nothing. These are toggle
                    buttons, so the set is a group named by its own text. */}
            <div
              id="edit-risk-assets-label"
              className="text-xs font-medium text-fg-secondary flex justify-between"
            >
              {t('risks.affectedAssets')}
              <span className="text-[11px] bg-surface-2 px-2 py-0.5 rounded-full">
                {t('risks.selectedCount', { count: selectedAssetIds.length })}
              </span>
            </div>
            <div className="flex flex-wrap gap-2 max-h-32 overflow-y-auto p-2 border border-border rounded-lg bg-surface-1/30">
              {assets.length === 0 ? (
                <div className="text-fg-muted text-xs w-full text-center py-2">
                  {t('risks.noAssets')}
                </div>
              ) : (
                assets.map((a) => (
                  <button
                    key={a.id}
                    type="button"
                    onClick={() => toggleAsset(a.id)}
                    disabled={isSubmitting}
                    aria-pressed={selectedAssetIds.includes(a.id)}
                    className={`flex items-center gap-2 px-3 py-1.5 rounded-md text-xs font-medium border transition ${selectedAssetIds.includes(a.id) ? 'bg-accent-soft border-accent text-info-text' : 'bg-surface-2 border-border-default text-fg-secondary'} ${isSubmitting ? 'opacity-70' : ''}`}
                  >
                    {a.name}
                  </button>
                ))
              )}
            </div>
          </div>

          <Field label={t('risks.riskTags')}>
            <Controller
              name="tags"
              control={control}
              render={({ field }) => (
                <TagInput
                  value={field.value}
                  onValueChange={field.onChange}
                  labels={tagLabels}
                  disabled={isSubmitting}
                />
              )}
            />
          </Field>

          {/* Frameworks selector */}
          <div className="space-y-2 pt-2">
            <div
              id="edit-risk-frameworks-label"
              className="text-xs font-medium text-fg-secondary flex justify-between"
            >
              {t('risks.frameworks')}
              <span className="text-[11px] bg-surface-2 px-2 py-0.5 rounded-full">
                {t('risks.selectedCount', { count: selectedFrameworks.length })}
              </span>
            </div>
            <div className="flex flex-wrap gap-2 p-2">
              {frameworksList.map((f) => (
                <button
                  key={f}
                  type="button"
                  onClick={() => toggleFramework(f)}
                  disabled={isSubmitting}
                  aria-pressed={selectedFrameworks.includes(f)}
                  className={`px-3 py-1.5 rounded-md text-xs font-medium border transition ${selectedFrameworks.includes(f) ? 'bg-accent-soft border-accent text-info-text' : 'bg-surface-2 border-border-default text-fg-secondary hover:border-border-strong'}`}
                >
                  {imported.isSuccess && !importedNames.includes(f)
                    ? t('risks.frameworkNotImported', { name: f })
                    : f}
                </button>
              ))}
              {imported.isLoading ? (
                <span className="or-skeleton h-8 w-40 rounded-md" aria-busy="true" />
              ) : imported.isError ? (
                <span className="text-xs text-fg-muted">
                  {t('risks.frameworksError')}{' '}
                  <button
                    type="button"
                    onClick={() => void imported.refetch()}
                    className="font-medium text-accent-strong hover:underline"
                  >
                    {t('controlLink.retry')}
                  </button>
                </span>
              ) : frameworksList.length === 0 ? (
                <span className="text-xs text-fg-muted">{t('risks.frameworksEmpty')}</span>
              ) : null}
            </div>
          </div>
        </form>
      </Modal>
      {guard.dialog}
    </>
  );
};
