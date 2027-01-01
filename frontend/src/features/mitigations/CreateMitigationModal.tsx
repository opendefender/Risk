// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

import { controlClasses } from '../../shared/ds/fieldContext';
import { useId, useState } from 'react';
import { useForm } from 'react-hook-form';
import { z } from 'zod';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';
import { apiErrorMessage } from '../../lib/apiError';
import { RiskChoice, type RiskRow } from './RiskChoice';
import { useNavigate } from 'react-router';
import { useQueryClient } from '@tanstack/react-query';
import { mitigationService } from '../../services/mitigationService';
import type { CreateMitigationInput, Mitigation } from '../../types/mitigation';
import { Button, Field, Input, Modal } from '../../shared/ds';
import { useI18n } from '../../hooks/useI18n';
import { useFormDraft } from '../../shared/drafts/useFormDraft';
import { DraftOffer } from '../../shared/drafts/DraftOffer';

const createMitigationSchema = z.object({
  // The message is a catalogue key, translated where the error is shown.
  title: z.string().min(3, 'mitigations.titleTooShort'),
  description: z.string().optional(),
  due_date: z.string().optional(),
  priority: z.enum(['critical', 'high', 'medium', 'low']).optional(),
});

/** +30 days, as a date input value. Outside the component: not a render-time call. */
const defaultDueDate = () => new Date(Date.now() + 30 * 864e5).toISOString().slice(0, 10);

type CreateMitigationForm = z.infer<typeof createMitigationSchema>;

const EMPTY: CreateMitigationForm = {
  title: '',
  description: '',
  due_date: '',
  priority: 'medium',
};

/** What is kept of an unfinished mitigation (#2036). */
const mitigationDraftSchema = z.object({
  // Half-typed is fine here: the form validates when it is submitted.
  values: createMitigationSchema.extend({ title: z.string() }),
  risk: z.object({ id: z.string(), title: z.string() }).nullable(),
});

interface CreateMitigationModalProps {
  isOpen: boolean;
  onClose: () => void;
  onCreated?: (m: Mitigation) => void;
  /** When set, the created mitigation is linked to this risk (used from the Risk drawer). */
  riskId?: string;
}

// The form lives as long as the window is open, so every opening starts clean
// and looks for a draft.
export const CreateMitigationModal = (props: CreateMitigationModalProps) =>
  props.isOpen ? <CreateMitigationDialog key={props.riskId} {...props} /> : null;

const CreateMitigationDialog = ({
  isOpen,
  onClose,
  onCreated,
  riskId,
}: CreateMitigationModalProps) => {
  const formId = useId();
  const { t } = useI18n();

  // From the board there is no risk yet: the form asks for it.
  const [chosenRisk, setChosenRisk] = useState<RiskRow | null>(null);
  const [riskMissing, setRiskMissing] = useState(false);

  const {
    register,
    handleSubmit,
    reset,
    watch,
    formState: { errors, isSubmitting },
  } = useForm<CreateMitigationForm>({
    resolver: zodResolver(createMitigationSchema),
    defaultValues: EMPTY,
  });

  const values = watch();
  const draft = useFormDraft({
    // A draft started from a risk is offered on that risk only.
    form: riskId ? `new-mitigation.${riskId}` : 'new-mitigation',
    schema: mitigationDraftSchema,
    content: { values, risk: chosenRisk },
    dirty:
      chosenRisk !== null ||
      Object.entries(EMPTY).some(([k, v]) => values[k as keyof CreateMitigationForm] !== v),
    saving: isSubmitting,
    keptMessage: t(riskId ? 'drafts.kept.mitigationOfRisk' : 'drafts.kept.mitigation'),
    restore: (kept) => {
      reset({ ...EMPTY, ...kept.values }, { keepDefaultValues: true });
      setChosenRisk(kept.risk);
      setRiskMissing(false);
    },
  });

  const navigate = useNavigate();
  const queryClient = useQueryClient();

  const handleClose = () => {
    draft.announce();
    onClose();
  };

  const onSubmit = async (values: CreateMitigationForm) => {
    const target = riskId ?? chosenRisk?.id;
    if (!target) {
      setRiskMissing(true);
      return;
    }
    try {
      // Backend requires risk_id + due_date; default due_date to +30 days when the
      // user leaves it blank so a plan can always be created from the risk drawer.
      const payload: CreateMitigationInput & { source: string } = {
        risk_id: target,
        title: values.title,
        description: values.description,
        due_date: values.due_date || defaultDueDate(),
        priority: values.priority || 'medium',
        source: 'manual',
      };

      const created = await mitigationService.createMitigation(payload);

      // Opened from a risk: stay on that risk. The mitigation shows in the
      // risk's own list once its queries are refreshed, and the toast carries
      // no "back to the risk" action since the user never left it.
      // Opened without a risk (mitigations board): land on the new plan.
      // From a risk, the caller confirms in its own (translated) toast; a second
      // one here only stacked two messages for one action.
      if (!riskId) toast.success(t('mitigations.created'), { description: created.title });
      if (riskId) {
        void queryClient.invalidateQueries({ queryKey: ['risks', 'detail', riskId] });
        void queryClient.invalidateQueries({ queryKey: ['risks'] });
      }
      void queryClient.invalidateQueries({ queryKey: ['mitigations'] });
      draft.clear();
      onCreated?.(created);
      onClose();
      if (!riskId && created.id) navigate(`/risks/mitigations/${created.id}`);
    } catch (err) {
      if (draft.failedAfterLeaving(apiErrorMessage(err))) return;
      toast.error(t('mitigations.createFailed'), {
        description: apiErrorMessage(err) || undefined,
      });
    }
  };

  return (
    <Modal
      open={isOpen}
      onClose={handleClose}
      dismissable={!isSubmitting}
      title={t('mitigations.createTitle')}
      closeLabel={t('common.close')}
      footer={
        <>
          <Button variant="secondary" onClick={handleClose} disabled={isSubmitting}>
            {t('common.cancel')}
          </Button>
          <Button variant="primary" type="submit" form={formId} loading={isSubmitting}>
            {t('mitigations.createTitle')}
          </Button>
        </>
      }
    >
      <form id={formId} onSubmit={handleSubmit(onSubmit)} className="space-y-5">
        <DraftOffer
          draft={draft}
          name={
            draft.offered?.values.title.trim()
              ? t('drafts.named', { title: draft.offered.values.title.trim() })
              : t('drafts.unnamed')
          }
          disabled={isSubmitting}
          testId="mitigation-draft"
        />
        {!riskId && (
          <RiskChoice
            value={chosenRisk?.id ?? ''}
            chosen={chosenRisk}
            invalid={riskMissing}
            onChange={(id, title) => {
              setChosenRisk({ id, title });
              setRiskMissing(false);
            }}
          />
        )}
        <Field
          label={t('mitigations.fieldTitle')}
          message={errors.title?.message && t(errors.title.message)}
          status={errors.title?.message ? 'invalid' : 'default'}
        >
          <Input {...register('title')} disabled={isSubmitting} autoFocus />
        </Field>

        <div className="space-y-1.5">
          <label
            htmlFor="create-mitigation-description"
            className="text-xs font-medium text-ink-muted"
          >
            {t('mitigations.fieldDescription')}
          </label>
          <textarea
            id="create-mitigation-description"
            {...register('description')}
            rows={4}
            className={controlClasses('default', 'py-2 text-sm')}
            disabled={isSubmitting}
          />
          {errors.description && (
            <p className="text-xs text-danger-text">{errors.description.message}</p>
          )}
        </div>

        <div className="grid gap-4 sm:grid-cols-2">
          <div>
            <label
              htmlFor="create-mitigation-due-date"
              className="text-xs font-medium text-ink-muted"
            >
              {t('mitigations.fieldDeadline')}
            </label>
            <Input
              id="create-mitigation-due-date"
              type="date"
              {...register('due_date')}
              disabled={isSubmitting}
            />
          </div>
          <div>
            <label
              htmlFor="create-mitigation-priority"
              className="text-xs font-medium text-ink-muted"
            >
              {t('mitigations.fieldPriority')}
            </label>
            <select
              id="create-mitigation-priority"
              {...register('priority')}
              className={controlClasses('default', 'py-2 text-sm')}
            >
              {(['critical', 'high', 'medium', 'low'] as const).map((level) => (
                <option key={level} value={level}>
                  {t(`mitigations.priority.${level}`)}
                </option>
              ))}
            </select>
          </div>
        </div>
      </form>
    </Modal>
  );
};

export default CreateMitigationModal;
