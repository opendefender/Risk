// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

import { controlClasses } from '../../shared/ds/fieldContext';
import { useState, useId } from 'react';
import { useForm, useWatch } from 'react-hook-form';
import { z } from 'zod';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button, Field, Input, Modal } from '../../shared/ds';
import { PersonInput } from '../../shared/people/PersonInput';
import { useI18n } from '../../hooks/useI18n';
import { useToast } from '../../hooks/useToast';
import { useAssets } from './useAssets';
import { ASSET_CRITICALITIES, ASSET_TYPES } from '../../types/asset';
import { apiErrorMessage } from '../../lib/apiError';
import { attributeForServerError, missingRequiredAttributes } from './createAssetErrors';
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
    formState: { errors, isSubmitting },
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
  // Shown inside the dialog (#1863). A failure reported only as a toast was
  // hidden behind the dialog, so a refused creation looked like a dead button.
  const [formError, setFormError] = useState('');
  const [attributeErrors, setAttributeErrors] = useState<Record<string, string>>({});

  const clearErrors = () => {
    setFormError('');
    setAttributeErrors({});
  };

  const handleClose = () => {
    reset();
    setAttributes({});
    clearErrors();
    onClose();
  };

  const onSubmit = async (values: FormValues) => {
    clearErrors();
    // Required attributes are checked here first, so the person sees which
    // field is missing in their own language before any round trip.
    const missing = category ? missingRequiredAttributes(defs, attributes) : [];
    if (missing.length > 0) {
      setAttributeErrors(
        Object.fromEntries(missing.map((k) => [k, t('assets.form.requiredAttribute')])),
      );
      setFormError(t('assets.form.missingAttributes'));
      return;
    }
    try {
      await createAsset.mutateAsync({
        ...values,
        ...(category ? { category, attributes } : {}),
      });
      toast.success(t('assets.createSuccess'));
      handleClose();
    } catch (err) {
      // The server owns attribute validation, so its message is the specific
      // one ("Nom d'hôte is required") — showing a generic failure instead
      // would hide the only useful part. The dialog stays open with the input.
      const message = apiErrorMessage(err) || t('errors.failedToCreateAsset');
      const key = attributeForServerError(defs, message);
      if (key) setAttributeErrors({ [key]: message });
      setFormError(message);
    }
  };

  return (
    <Modal
      open={isOpen}
      onClose={handleClose}
      title={title}
      closeLabel={t('common.close')}
      footer={
        <>
          <Button variant="secondary" onClick={handleClose}>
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
          message={errors.name?.message}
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
                onChange: () => setAttributes({}),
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
              onChange={(next) => {
                setAttributes(next);
                setAttributeErrors({});
              }}
              disabled={isSubmitting}
              errors={attributeErrors}
            />
          </div>
        ) : null}
      </form>
    </Modal>
  );
};
