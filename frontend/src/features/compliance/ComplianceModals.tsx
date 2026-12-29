// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Compliance dialogs in the dc.html design language (co-located with the
// EvidenceDrawer they sit next to): create a blank framework or add an
// ad-hoc control (the regulatory import is ImportFrameworkDialog). Kept out of
// the old zinc-styled modals so the redesigned Compliance screens stay visually
// consistent.

import { useEffect, useRef, useState, type ReactNode } from 'react';
import { z } from 'zod';
import { X, Loader2, Plus, ClipboardPlus } from 'lucide-react';
import { toast } from 'sonner';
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
  icon,
  onClose,
  children,
  footer,
  onSubmit,
}: {
  title: string;
  icon: ReactNode;
  onClose: () => void;
  children: ReactNode;
  footer: ReactNode;
  onSubmit?: () => void;
}) {
  // Esc to close — matches the drawer's expectations.
  useEffect(() => {
    const h = (e: KeyboardEvent) => e.key === 'Escape' && onClose();
    window.addEventListener('keydown', h);
    return () => window.removeEventListener('keydown', h);
  }, [onClose]);

  // Focus contract: move focus into the dialog on open (unless a field already
  // took it via autoFocus) and hand it back to the trigger on close, so Escape
  // does not drop a keyboard user at the top of the page.
  const formRef = useRef<HTMLFormElement>(null);
  // Read before commit: a field's autoFocus fires before this component's
  // effects, so by then activeElement is already inside the dialog.
  const [trigger] = useState<HTMLElement | null>(() =>
    document.activeElement instanceof HTMLElement ? document.activeElement : null,
  );
  useEffect(() => {
    const form = formRef.current;
    if (form && !form.contains(document.activeElement)) form.focus();
    return () => {
      if (trigger && trigger.isConnected) trigger.focus();
    };
  }, [trigger]);

  return (
    <div
      className="fixed inset-0 z-70 flex items-center justify-center p-4"
      style={{
        background: 'var(--surface-overlay)',
        backdropFilter: 'blur(var(--overlay-blur))',
        animation: 'or-fadein var(--motion-enter)',
      }}
      onClick={onClose}
    >
      <form
        ref={formRef}
        role="dialog"
        aria-modal="true"
        aria-label={title}
        tabIndex={-1}
        onClick={(e) => e.stopPropagation()}
        onSubmit={(e) => {
          e.preventDefault();
          onSubmit?.();
        }}
        className="w-full max-w-[480px] max-h-[90vh] flex flex-col rounded-[16px] overflow-hidden outline-none"
        style={{
          background: 'var(--surface-2)',
          border: '1px solid var(--border-subtle)',
          boxShadow: 'var(--shadow-lg)',
          animation: 'or-scalein var(--motion-enter)',
        }}
      >
        <div
          className="px-[22px] pt-5 pb-4 flex items-center gap-3"
          style={{ borderBottom: '1px solid var(--border)' }}
        >
          <div
            className="w-9 h-9 rounded-[10px] flex items-center justify-center shrink-0"
            style={{ background: 'var(--accent-soft)', color: 'var(--accent-500)' }}
          >
            {icon}
          </div>
          <div className="disp text-[17px] font-medium text-ink flex-1">{title}</div>
          <button
            type="button"
            onClick={onClose}
            className="w-8 h-8 rounded-[9px] flex items-center justify-center shrink-0 text-ink-soft hover:text-ink transition-colors"
            style={{ background: 'var(--bg-hover)' }}
            aria-label="Close"
          >
            <X size={18} />
          </button>
        </div>
        <div className="flex-1 overflow-y-auto p-[22px] flex flex-col gap-4">{children}</div>
        <div
          className="px-[22px] py-4 flex justify-end gap-2.5"
          style={{ borderTop: '1px solid var(--border)' }}
        >
          {footer}
        </div>
      </form>
    </div>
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
  onCancel,
  submitLabel,
  pending,
}: {
  onCancel: () => void;
  submitLabel: string;
  pending: boolean;
}) {
  const tr = useTr();
  return (
    <>
      <button
        type="button"
        onClick={onCancel}
        className="h-9 px-3.5 rounded-full text-[13px] font-medium text-ink-soft hover:text-ink transition-colors"
        style={{ border: '1px solid var(--border-strong)', background: 'var(--bg-elevated)' }}
      >
        {tr('Annuler', 'Cancel')}
      </button>
      <button
        type="submit"
        disabled={pending}
        className="h-9 px-4 rounded-full text-[13px] font-medium text-fg-on-solid inline-flex items-center gap-1.5 transition-all disabled:opacity-60"
        style={{ border: 'none', background: 'var(--accent-solid)', color: 'var(--fg-on-solid)' }}
      >
        {pending && <Loader2 size={15} className="animate-spin" />}
        {submitLabel}
      </button>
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
          toast.error(createErrMsg(err, tr('Création échouée', 'Creation failed'), lang)),
      },
    );
  };

  return (
    <ModalShell
      title={tr('Nouveau référentiel', 'New framework')}
      icon={<Plus size={18} />}
      onClose={onClose}
      onSubmit={submit}
      footer={
        <FooterButtons
          onCancel={onClose}
          submitLabel={tr('Créer', 'Create')}
          pending={createFramework.isPending}
        />
      }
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
        onError: (err) => toast.error(errMsg(err, tr('Ajout échoué', 'Failed to add control'))),
      },
    );
  };

  return (
    <ModalShell
      title={tr('Nouveau contrôle', 'New control')}
      icon={<ClipboardPlus size={18} />}
      onClose={onClose}
      onSubmit={submit}
      footer={
        <FooterButtons
          onCancel={onClose}
          submitLabel={tr('Ajouter', 'Add')}
          pending={createControl.isPending}
        />
      }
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
