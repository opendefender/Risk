// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

import { useUnsavedChangesGuard } from '../../shared/useUnsavedChangesGuard';
import { controlClasses } from '../../shared/ds/fieldContext';
import { useState, useId } from 'react';
import { useForm, useWatch } from 'react-hook-form';
import { ChevronDown } from 'lucide-react';
import { z } from 'zod';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Collapse, Field, Input, Modal } from '../../shared/ds';
import { PersonInput } from '../../shared/people/PersonInput';
import { useI18n } from '../../hooks/useI18n';
import { useToast } from '../../hooks/useToast';
import { useAssets } from './useAssets';
import { ASSET_CRITICALITIES, ASSET_TYPES } from '../../types/asset';
import { apiErrorMessage } from '../../lib/apiError';
import { hasAttributes, missingAttributeErrors, serverAttributeErrors } from './createAssetErrors';
import { AttributeForm } from '../attackSurface/AttributeForm';
import { useAssetSchemas } from '../attackSurface/useAssetSchemas';
import type { AssetCategory, AttributeBag } from '../attackSurface/schemaTypes';
import { CATEGORY_FOR_TYPE } from './categoryForType';
import { assetTypeLabel } from '../../shared/labels';

const schema = z.object({
  name: z.string().min(2),
  type: z.enum(ASSET_TYPES),
  criticality: z.enum(['LOW', 'MEDIUM', 'HIGH', 'CRITICAL']),
  owner: z.string().optional(),
});
type FormValues = z.infer<typeof schema>;

interface CreateAssetModalProps {
  isOpen: boolean;
  onClose: () => void;
  /** Preselected type, e.g. 'Supplier' from the vendor register (#673). */
  initialType?: (typeof ASSET_TYPES)[number];
}

export const CreateAssetModal = ({ isOpen, onClose, initialType }: CreateAssetModalProps) => {
  const formId = useId();
  const { t } = useI18n();
  const toast = useToast();
  const { createAsset } = useAssets();
  // Opened from the vendor register, the dialog says what its button said.
  const isVendor = initialType === 'Supplier';
  const title = t(isVendor ? 'vendors.board.add' : 'assets.createAsset');

  const { defsFor } = useAssetSchemas();

  const {
    register,
    control,
    setValue,
    handleSubmit,
    reset,
    watch,
    formState: { errors, isSubmitting, isDirty },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: {
      name: '',
      type: initialType ?? ASSET_TYPES[0],
      criticality: 'MEDIUM',
      owner: '',
    },
  });
  const owner = useWatch({ control, name: 'owner' }) ?? '';

  const selectedType = watch('type');
  // One type field: the typed-attribute category is derived from it.
  const category: AssetCategory | '' = CATEGORY_FOR_TYPE[selectedType] || '';
  const defs = defsFor(category);

  const [attributes, setAttributes] = useState<AttributeBag>({});
  // Name, type and criticality are enough to create an asset (#1976).
  const [detailsOpen, setDetailsOpen] = useState(false);
  // Shown inside the dialog (#1863). A failure reported only as a toast was
  // hidden behind the dialog, so a refused creation looked like a dead button.
  const [formError, setFormError] = useState('');
  const [attributeErrors, setAttributeErrors] = useState<Record<string, string>>({});

  const clearErrors = () => {
    setFormError('');
    setAttributeErrors({});
  };

  // Filling a field clears its own mark and leaves the others.
  const changeAttributes = (next: AttributeBag) => {
    setAttributeErrors((prev) =>
      Object.fromEntries(Object.entries(prev).filter(([k]) => next[k] === attributes[k])),
    );
    setAttributes(next);
  };

  const showAttributeErrors = (found: Record<string, string>) => {
    setAttributeErrors(found);
    setFormError(t('assets.form.missingAttributes'));
    setDetailsOpen(true);
  };

  const handleClose = () => {
    reset();
    setAttributes({});
    setDetailsOpen(false);
    clearErrors();
    onClose();
  };

  const guard = useUnsavedChangesGuard(isOpen && (isDirty || hasAttributes(attributes)), {
    close: handleClose,
  });
  const askToClose = () => guard.leave(handleClose);

  const onSubmit = async (values: FormValues) => {
    clearErrors();
    // Details left untouched are not sent, so nothing in them is required. Once
    // one is filled, every missing one is marked before any round trip.
    const detailed = category !== '' && hasAttributes(attributes);
    if (detailed) {
      const missing = missingAttributeErrors(defs, attributes, t);
      if (Object.keys(missing).length > 0) {
        showAttributeErrors(missing);
        return;
      }
    }
    try {
      await createAsset.mutateAsync({
        ...values,
        // The category always goes: it is what files the asset, and what makes a
        // supplier appear among the vendors.
        ...(category ? { category } : {}),
        ...(detailed ? { attributes } : {}),
      });
      toast.success(t('assets.createSuccess'));
      handleClose();
    } catch (err) {
      // The server owns attribute validation and names every refused field. The
      // dialog stays open with the input.
      const found = serverAttributeErrors(err, defs, t);
      if (Object.keys(found).length > 0) showAttributeErrors(found);
      else setFormError(apiErrorMessage(err) || t('errors.failedToCreateAsset'));
    }
  };

  return (
    <>
      <Modal
        open={isOpen}
        onClose={askToClose}
        title={title}
        closeLabel={t('common.close')}
        footer={
          <>
            <Button variant="secondary" onClick={askToClose}>
              {t('common.cancel', 'Cancel')}
            </Button>
            <Button variant="primary" type="submit" form={formId} loading={isSubmitting}>
              {title}
            </Button>
          </>
        }
      >
        <form id={formId} onSubmit={handleSubmit(onSubmit)} className="space-y-5">
          {formError ? (
            <div
              role="alert"
              data-testid="create-asset-error"
              className="rounded-2xl bg-danger-surface px-4 py-3 text-sm text-danger-text"
            >
              {formError}
            </div>
          ) : null}
          <Field
            label={t(isVendor ? 'vendors.nameLabel' : 'assets.form.name')}
            message={errors.name ? t('assets.form.nameTooShort') : undefined}
            status={errors.name?.message ? 'invalid' : 'default'}
          >
            <Input
              {...register('name')}
              disabled={isSubmitting}
              placeholder={isVendor ? undefined : 'Production-DB-01'}
              autoFocus
            />
          </Field>

          <div className="grid grid-cols-2 gap-4">
            <div className="space-y-1.5">
              <label htmlFor="create-asset-type" className="text-xs font-medium text-ink-muted">
                {t('assets.form.type')}
              </label>
              <select
                id="create-asset-type"
                {...register('type', {
                  // The old bag belongs to the old schema; carrying it over
                  // would submit attributes the new type never declared.
                  onChange: () => {
                    setAttributes({});
                    clearErrors();
                  },
                })}
                disabled={isSubmitting}
                className={controlClasses('default', 'h-(--control-h-md) text-sm')}
              >
                {ASSET_TYPES.map((type) => (
                  <option key={type} value={type}>
                    {assetTypeLabel(t, type)}
                  </option>
                ))}
              </select>
            </div>
            <div className="space-y-1.5">
              <label
                htmlFor="create-asset-criticality"
                className="text-xs font-medium text-ink-muted"
              >
                {t('assets.form.criticality')}
              </label>
              <select
                id="create-asset-criticality"
                {...register('criticality')}
                disabled={isSubmitting}
                className={controlClasses('default', 'h-(--control-h-md) text-sm')}
              >
                {ASSET_CRITICALITIES.map((level) => (
                  <option key={level} value={level}>
                    {t(`assets.criticality.${level}`)}
                  </option>
                ))}
              </select>
            </div>
          </div>

          <div className="border-t border-border-subtle pt-3">
            <button
              type="button"
              aria-expanded={detailsOpen}
              aria-controls="create-asset-details"
              onClick={() => setDetailsOpen((v) => !v)}
              className="inline-flex items-center gap-1.5 text-sm font-medium text-accent-strong hover:underline"
            >
              <ChevronDown
                size={14}
                aria-hidden="true"
                className="transition-transform duration-fast"
                style={{ transform: detailsOpen ? 'rotate(180deg)' : undefined }}
              />
              {t('assets.form.details')}
            </button>
            <p className="mt-1 text-xs text-ink-muted">{t('assets.form.detailsHint')}</p>
            <div className="-mx-1">
              <Collapse
                id="create-asset-details"
                open={detailsOpen}
                className="space-y-4 px-1 pb-1 pt-4"
              >
                <Field label={t('assets.form.owner')}>
                  <PersonInput
                    value={owner}
                    onChange={(v) => setValue('owner', v, { shouldDirty: true })}
                    disabled={isSubmitting}
                  />
                </Field>

                {category && defs.length > 0 ? (
                  <div className="rounded-2xl border border-border p-4">
                    <AttributeForm
                      defs={defs}
                      values={attributes}
                      onChange={changeAttributes}
                      disabled={isSubmitting}
                      errors={attributeErrors}
                    />
                  </div>
                ) : null}
              </Collapse>
            </div>
          </div>
        </form>
      </Modal>
      {guard.dialog}
    </>
  );
};
