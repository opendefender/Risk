// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Compliance dialogs in the dc.html design language (co-located with the
// EvidenceDrawer they sit next to): create a blank framework or add an
// ad-hoc control (the regulatory import is ImportFrameworkDialog). Kept out of
// the old zinc-styled modals so the redesigned Compliance screens stay visually
// consistent.

import { useUnsavedChangesGuard } from '../../shared/useUnsavedChangesGuard';
import { useId, useState, type ReactNode } from 'react';
import { z } from 'zod';
import { toast } from 'sonner';
import { Button, Modal } from '../../shared/ds';
import { useUIStore } from '../../store/uiStore';
import { useFrameworks, useControls } from './useCompliance';
import { planCapErrorMessage, useLimit } from '../billing/useEntitlements';
import { PlanCapNotice } from '../billing/PlanCapNotice';
import { planCapMessage } from '../billing/planCap';

/* ------------------------------------------------------------------ */
/* shared primitives                                                   */
/* ------------------------------------------------------------------ */

function useTr() {
  const lang = useUIStore((s) => s.lang);
  return (fr: string, en: string) => (lang === 'fr' ? fr : en);
}

// errMsg pulls the server's typed error message when present, else a fallback.
function errMsg(err: unknown, fallback: string): string {
  const e = err as { response?: { data?: { error?: string } } };
  return e?.response?.data?.error || fallback;
}

// createErrMsg is errMsg for a framework create: a 402 limit_reached names the
// plan's cap (D-076) instead of the server's French-only sentence.
function createErrMsg(err: unknown, fallback: string, lang: string): string {
  return planCapErrorMessage(err, lang) ?? errMsg(err, fallback);
}

export function ModalShell({
  title,
  onClose,
  dirty,
  children,
  footer,
  onSubmit,
}: {
  title: string;
  onClose: () => void;
  /** Something was typed: closing asks first (#833). */
  dirty: boolean;
  children: ReactNode;
  /** `formId` ties the submit button to the form, which sits outside the footer.
   *  `close` is for the cancel button: it asks first when something was typed. */
  footer: (formId: string, close: () => void) => ReactNode;
  onSubmit?: () => void;
}) {
  const tr = useTr();
  const formId = useId();
  const guard = useUnsavedChangesGuard(dirty, { close: onClose });
  const close = () => guard.leave(onClose);
  return (
    <>
      <Modal
        open
        onClose={close}
        title={title}
        closeLabel={tr('Fermer', 'Close')}
        footer={footer(formId, close)}
      >
        <form
          id={formId}
          onSubmit={(e) => {
            e.preventDefault();
            onSubmit?.();
          }}
          className="flex flex-col gap-4"
        >
          {children}
        </form>
      </Modal>
      {guard.dialog}
    </>
  );
}

export function Field({
  label,
  value,
  onChange,
  placeholder,
  required,
  error,
  autoFocus,
  type,
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  required?: boolean;
  error?: string;
  autoFocus?: boolean;
  type?: string;
}) {
  return (
    <label className="flex flex-col gap-1.5">
      <span className="text-[11px] font-medium text-ink-muted">
        {label} {required && <span style={{ color: 'var(--critical)' }}>*</span>}
      </span>
      <input
        value={value}
        type={type ?? 'text'}
        autoFocus={autoFocus}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        className="w-full h-10 px-3.5 rounded-[10px] text-[13px] text-ink outline-none focus:border-accent transition-colors"
        style={{
          border: `1px solid ${error ? 'var(--critical)' : 'var(--border-strong)'}`,
          background: 'var(--bg-elevated)',
        }}
      />
      {error && (
        <span className="text-[11.5px]" style={{ color: 'var(--critical)' }}>
          {error}
        </span>
      )}
    </label>
  );
}

// SelectField mirrors Field's styling for a native <select>.
export function SelectField({
  label,
  value,
  onChange,
  options,
  required,
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  options: { value: string; label: string }[];
  required?: boolean;
}) {
  return (
    <label className="flex flex-col gap-1.5">
      <span className="text-[11px] font-medium text-ink-muted">
        {label} {required && <span style={{ color: 'var(--critical)' }}>*</span>}
      </span>
      <select
        value={value}
        onChange={(e) => onChange(e.target.value)}
        className="w-full h-10 px-3 rounded-[10px] text-[13px] text-ink outline-none focus:border-accent transition-colors"
        style={{ border: '1px solid var(--border-strong)', background: 'var(--bg-elevated)' }}
      >
        {options.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
    </label>
  );
}

export function TextArea({
  label,
  value,
  onChange,
  placeholder,
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
}) {
  return (
    <label className="flex flex-col gap-1.5">
      <span className="text-[11px] font-medium text-ink-muted">{label}</span>
      <textarea
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        rows={3}
        className="w-full px-3.5 py-2.5 rounded-[10px] text-[13px] text-ink outline-none focus:border-accent transition-colors resize-none"
        style={{ border: '1px solid var(--border-strong)', background: 'var(--bg-elevated)' }}
      />
    </label>
  );
}

export function FooterButtons({
  formId,
  onCancel,
  submitLabel,
  pending,
}: {
  formId: string;
  onCancel: () => void;
  submitLabel: string;
  pending: boolean;
}) {
  const tr = useTr();
  return (
    <>
      <Button variant="secondary" onClick={onCancel}>
        {tr('Annuler', 'Cancel')}
      </Button>
      <Button variant="primary" type="submit" form={formId} loading={pending}>
        {submitLabel}
      </Button>
    </>
  );
}

/* ------------------------------------------------------------------ */
/* Create a blank framework                                            */
/* ------------------------------------------------------------------ */

const frameworkSchema = z.object({
  name: z.string().trim().min(2),
  version: z.string().trim().optional(),
  description: z.string().trim().optional(),
});

export function CreateFrameworkDialog({
  onClose,
  onCreated,
}: {
  onClose: () => void;
  onCreated?: (id: string) => void;
}) {
  const tr = useTr();
  const lang = useUIStore((s) => s.lang);
  const { createFramework } = useFrameworks();
  const cap = useLimit('frameworks');
  const [name, setName] = useState('');
  const [version, setVersion] = useState('');
  const [description, setDescription] = useState('');
  const [error, setError] = useState('');

  const submit = () => {
    // At the cap the server would refuse (402): say so without the round trip.
    if (cap.reached) {
      toast.error(planCapMessage(lang === 'fr', 'frameworks', cap.limit, cap.used));
      return;
    }
    const parsed = frameworkSchema.safeParse({ name, version, description });
    if (!parsed.success) {
      setError(
        tr('Le nom doit comporter au moins 2 caractères.', 'Name must be at least 2 characters.'),
      );
      return;
    }
    createFramework.mutate(
      {
        name: name.trim(),
        version: version.trim() || undefined,
        description: description.trim() || undefined,
      },
      {
        onSuccess: (fw) => {
          toast.success(tr('Référentiel créé', 'Framework created'));
          onCreated?.(fw.id);
          onClose();
        },
        onError: (err) =>
          toast.error(
            createErrMsg(
              err,
              tr(
                'Le référentiel n’a pas pu être créé. Réessayez.',
                'The framework could not be created. Try again.',
              ),
              lang,
            ),
          ),
      },
    );
  };

  return (
    <ModalShell
      title={tr('Nouveau référentiel', 'New framework')}
      onClose={onClose}
      dirty={Boolean(name || version || description)}
      onSubmit={submit}
      footer={(formId, close) => (
        <FooterButtons
          formId={formId}
          onCancel={close}
          submitLabel={tr('Créer', 'Create')}
          pending={createFramework.isPending}
        />
      )}
    >
      <PlanCapNotice limitKey="frameworks" />
      <Field
        label={tr('Nom', 'Name')}
        value={name}
        onChange={(v) => {
          setName(v);
          setError('');
        }}
        required
        autoFocus
        placeholder={tr('ex. Politique interne SSI', 'e.g. Internal security policy')}
        error={error}
      />
      <Field
        label={tr('Version', 'Version')}
        value={version}
        onChange={setVersion}
        placeholder={tr('ex. 2024', 'e.g. 2024')}
      />
      <TextArea
        label={tr('Description', 'Description')}
        value={description}
        onChange={setDescription}
        placeholder={tr('À quoi sert ce référentiel ?', 'What is this framework for?')}
      />
    </ModalShell>
  );
}

/* ------------------------------------------------------------------ */
/* Add an ad-hoc control to a framework                                */
/* ------------------------------------------------------------------ */

const controlSchema = z.object({
  name: z.string().trim().min(2),
  reference_code: z.string().trim().optional(),
  description: z.string().trim().optional(),
});

export function CreateControlDialog({
  frameworkId,
  onClose,
}: {
  frameworkId: string;
  onClose: () => void;
}) {
  const tr = useTr();
  const { createControl } = useControls(frameworkId);
  const [name, setName] = useState('');
  const [referenceCode, setReferenceCode] = useState('');
  const [description, setDescription] = useState('');
  const [error, setError] = useState('');

  const submit = () => {
    const parsed = controlSchema.safeParse({ name, reference_code: referenceCode, description });
    if (!parsed.success) {
      setError(
        tr('Le nom doit comporter au moins 2 caractères.', 'Name must be at least 2 characters.'),
      );
      return;
    }
    createControl.mutate(
      {
        name: name.trim(),
        reference_code: referenceCode.trim() || undefined,
        description: description.trim() || undefined,
      },
      {
        onSuccess: () => {
          toast.success(tr('Contrôle ajouté', 'Control added'));
          onClose();
        },
        onError: (err) =>
          toast.error(
            errMsg(
              err,
              tr(
                'Le contrôle n’a pas pu être ajouté. Réessayez.',
                'The control could not be added. Try again.',
              ),
            ),
          ),
      },
    );
  };

  return (
    <ModalShell
      title={tr('Nouveau contrôle', 'New control')}
      onClose={onClose}
      dirty={Boolean(name || referenceCode || description)}
      onSubmit={submit}
      footer={(formId, close) => (
        <FooterButtons
          formId={formId}
          onCancel={close}
          submitLabel={tr('Ajouter', 'Add')}
          pending={createControl.isPending}
        />
      )}
    >
      <Field
        label={tr('Code de référence', 'Reference code')}
        value={referenceCode}
        onChange={setReferenceCode}
        placeholder={tr('ex. A.5.1 (optionnel)', 'e.g. A.5.1 (optional)')}
      />
      <Field
        label={tr('Intitulé', 'Name')}
        value={name}
        onChange={(v) => {
          setName(v);
          setError('');
        }}
        required
        autoFocus
        placeholder={tr('ex. Politique de sécurité', 'e.g. Security policy')}
        error={error}
      />
      <TextArea
        label={tr('Description', 'Description')}
        value={description}
        onChange={setDescription}
        placeholder={tr('Ce que le contrôle exige…', 'What the control requires…')}
      />
    </ModalShell>
  );
}
