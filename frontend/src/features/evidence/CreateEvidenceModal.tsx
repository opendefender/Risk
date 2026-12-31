// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Recording a proof artifact.
//
// A file is optional on purpose: evidence is legitimately a link to a system of
// record or a written statement, and forcing an upload makes people screenshot a
// page rather than point at it. What is NOT optional is at least one of the
// three, because a row asserting a control is covered by nothing is worse than
// no row.

import { controlClasses } from '../../shared/ds/fieldContext';
import { Modal } from '../../shared/ds';
import { useId, useRef, useState } from 'react';
import { Paperclip } from 'lucide-react';
import { Btn } from '../../shared/ui';
import { useUIStore } from '../../store/uiStore';
import { useFrameworks, useControls } from '../compliance/useCompliance';
import { useI18n } from '../../hooks/useI18n';
import { focusFirstInvalid } from '../../shared/focusFirstInvalid';
import type { EvidenceUploadOptions } from '../../services/evidenceService';
import { EVIDENCE_TYPE_META } from './evidenceMeta';
import { EvidenceFilePicker } from './EvidenceFilePicker';
import { missingEvidenceFields } from './evidenceFields';
import { titleFor } from './uploadItems';
import { useFileUploads } from './useFileUploads';
import type { CreateEvidenceInput, EvidenceType } from '../../types/evidence';

export function CreateEvidenceModal({
  onClose,
  onSubmit,
  onRecorded,
  presetControlIds,
}: {
  onClose: () => void;
  /** Records one artifact. Called once per file, one after the other. */
  onSubmit: (input: CreateEvidenceInput, options?: EvidenceUploadOptions) => Promise<unknown>;
  /** Everything asked for is saved; `count` is how many artifacts that made. */
  onRecorded: (count: number) => void;
  presetControlIds?: string[];
}) {
  const lang = useUIStore((s) => s.lang);
  const tr = (fr: string, en: string) => (lang === 'fr' ? fr : en);

  const { t } = useI18n();

  const [title, setTitle] = useState('');
  const [type, setType] = useState<EvidenceType>('document');
  const [description, setDescription] = useState('');
  const [externalUrl, setExternalUrl] = useState('');
  const [collectedAt, setCollectedAt] = useState(new Date().toISOString().slice(0, 10));
  const [validUntil, setValidUntil] = useState('');
  const uploads = useFileUploads(onRecorded);
  const { items, pending, doneCount, failed } = uploads;
  const [frameworkId, setFrameworkId] = useState('');
  const [controlIds, setControlIds] = useState<string[]>(presetControlIds ?? []);
  const [error, setError] = useState<string | null>(null);

  const { frameworks } = useFrameworks();
  const { controls } = useControls(frameworkId || undefined);

  // A file carries its own name and is proof enough. Without one, the window
  // says what is missing when asked to save, rather than greying the button (#1987).
  const canSubmit = items.length > 0 ? uploads.ready : !pending;
  const [attempted, setAttempted] = useState(false);
  const form = useRef<HTMLDivElement>(null);
  const ids = useId();
  const missing = missingEvidenceFields({ title, externalUrl, description });
  const titleMissing = items.length === 0 && missing.has('title');
  const substanceMissing = items.length === 0 && missing.has('substance');
  const showTitleError = attempted && titleMissing;
  const showSubstanceError = attempted && substanceMissing;

  async function submit() {
    setError(null);
    setAttempted(true);
    if (titleMissing || substanceMissing) {
      focusFirstInvalid(form.current);
      return;
    }
    const shared = {
      type,
      description: description.trim() || undefined,
      external_url: externalUrl.trim() || undefined,
      collected_at: collectedAt || undefined,
      valid_until: validUntil || undefined,
      control_ids: controlIds,
    };
    if (items.length > 0) {
      await uploads.sendAll((file, options) =>
        onSubmit(
          { ...shared, title: titleFor(title.trim(), file.name, items.length > 1), file },
          options,
        ),
      );
      return;
    }
    await uploads.run(async (signal) => {
      try {
        await onSubmit({ ...shared, title: title.trim() }, { signal });
        if (!signal.aborted) onRecorded(1);
      } catch (e) {
        if (!signal.aborted) setError(uploads.errorText(e));
      }
    });
  }

  function close() {
    uploads.stop();
    onClose();
  }

  return (
    <div className="contents" {...uploads.dropHandlers}>
      <Modal
        open
        onClose={close}
        title={tr('Enregistrer une preuve', 'Record evidence')}
        dismissable={!pending}
        closeLabel={tr('Fermer', 'Close')}
        footer={
          <>
            <Btn
              onClick={close}
              label={doneCount > 0 && !pending ? tr('Fermer', 'Close') : tr('Annuler', 'Cancel')}
            />
            <Btn
              primary
              disabled={!canSubmit}
              onClick={submit}
              label={
                pending
                  ? t('evidence.upload.saving')
                  : failed
                    ? t('evidence.upload.retry')
                    : tr('Enregistrer', 'Save')
              }
            />
          </>
        }
      >
        <div ref={form} className="space-y-4">
          <Field
            label={tr('Intitulé', 'Title')}
            htmlFor={`${ids}-title`}
            hint={items.length > 1 ? t('evidence.upload.titleManyHint') : undefined}
          >
            <input
              id={`${ids}-title`}
              value={title}
              aria-invalid={showTitleError || undefined}
              aria-describedby={showTitleError ? `${ids}-title-error` : undefined}
              onChange={(e) => setTitle(e.target.value)}
              placeholder={tr(
                "ex. Rapport de test d'intrusion 2026",
                'e.g. Penetration test report 2026',
              )}
              className={controlClasses(
                showTitleError ? 'invalid' : 'default',
                'h-(--control-h-md) text-sm',
              )}
            />
            {showTitleError ? (
              <p
                id={`${ids}-title-error`}
                role="alert"
                className="m-0 mt-1 text-xs text-danger-text"
              >
                {t('evidence.upload.titleMissing')}
              </p>
            ) : null}
          </Field>

          <Field
            label={tr('Nature', 'Nature')}
            hint={tr(
              'Le type de preuve attendu par un auditeur, pas le format du fichier.',
              'The kind of proof an auditor asks for, not the file format.',
            )}
          >
            <div className="flex flex-wrap gap-1.5">
              {(Object.keys(EVIDENCE_TYPE_META) as EvidenceType[]).map((k) => (
                <button
                  key={k}
                  onClick={() => setType(k)}
                  className={`px-2.5 py-1 rounded-full text-[12.5px] border ${
                    type === k
                      ? 'border-accent text-accent bg-accent/10'
                      : 'border-line text-ink-muted'
                  }`}
                >
                  {tr(EVIDENCE_TYPE_META[k].fr, EVIDENCE_TYPE_META[k].en)}
                </button>
              ))}
            </div>
          </Field>

          <div>
            <p className="block text-[13px] font-medium text-ink mb-1">
              {t('evidence.upload.files')}
            </p>
            <EvidenceFilePicker {...uploads.pickerProps} />
          </div>

          <Field label={tr('Lien externe', 'External link')} htmlFor={`${ids}-link`}>
            <input
              id={`${ids}-link`}
              aria-invalid={showSubstanceError || undefined}
              aria-describedby={substanceMissing ? `${ids}-substance` : undefined}
              value={externalUrl}
              onChange={(e) => setExternalUrl(e.target.value)}
              placeholder="https://…"
              className={controlClasses(
                showSubstanceError ? 'invalid' : 'default',
                'h-(--control-h-md) text-sm',
              )}
            />
          </Field>

          <Field label={tr('Description', 'Description')} htmlFor={`${ids}-description`}>
            <textarea
              id={`${ids}-description`}
              aria-describedby={substanceMissing ? `${ids}-substance` : undefined}
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              rows={2}
              className={controlClasses('default', 'h-(--control-h-md) text-sm')}
            />
          </Field>

          {substanceMissing ? (
            <p
              // A new key, so the refusal is a new node and gets read out.
              key={showSubstanceError ? 'refused' : 'hint'}
              id={`${ids}-substance`}
              role={showSubstanceError ? 'alert' : undefined}
              className={`text-[12.5px] ${showSubstanceError ? 'text-danger-text' : 'text-ink-muted'}`}
            >
              {t('evidence.upload.nothingAttached')}
            </p>
          ) : null}

          <div className="grid grid-cols-2 gap-3">
            <Field
              label={tr('Collectée le', 'Collected on')}
              hint={tr(
                'La date à laquelle la preuve a été prise, pas la date du jour.',
                'The date the proof was taken, not today.',
              )}
            >
              <input
                type="date"
                value={collectedAt}
                onChange={(e) => setCollectedAt(e.target.value)}
                className={controlClasses('default', 'h-(--control-h-md) text-sm')}
              />
            </Field>
            <Field
              label={tr("Valide jusqu'au", 'Valid until')}
              hint={tr("Laisser vide si elle n'expire pas.", 'Leave empty if it never expires.')}
            >
              <input
                type="date"
                value={validUntil}
                onChange={(e) => setValidUntil(e.target.value)}
                className={controlClasses('default', 'h-(--control-h-md) text-sm')}
              />
            </Field>
          </div>

          <Field
            label={tr('Contrôles justifiés', 'Controls substantiated')}
            hint={tr(
              'Une même preuve peut en couvrir plusieurs, dans plusieurs référentiels.',
              'One piece of evidence can cover several controls, across several frameworks.',
            )}
          >
            <select
              value={frameworkId}
              onChange={(e) => setFrameworkId(e.target.value)}
              className="w-full px-3 py-2 text-[13px] rounded-lg bg-surface-2 border border-line text-ink mb-2"
            >
              <option value="">{tr('Choisir un référentiel…', 'Choose a framework…')}</option>
              {frameworks.map((f) => (
                <option key={f.id} value={f.id}>
                  {f.name} {f.version}
                </option>
              ))}
            </select>
            {frameworkId && controls.length > 0 ? (
              <div className="max-h-[160px] overflow-y-auto rounded-lg border border-line divide-y divide-line">
                {controls.map((c) => (
                  <label
                    key={c.id}
                    className="flex items-start gap-2 px-3 py-2 text-[13px] cursor-pointer hover:bg-surface-2"
                  >
                    <input
                      type="checkbox"
                      className="mt-0.5"
                      checked={controlIds.includes(c.id)}
                      onChange={(e) =>
                        setControlIds((prev) =>
                          e.target.checked ? [...prev, c.id] : prev.filter((id) => id !== c.id),
                        )
                      }
                    />
                    <span className="min-w-0">
                      <span className="font-mono text-[12px] text-ink-muted mr-1.5">
                        {c.reference_code}
                      </span>
                      <span className="text-ink">{c.name}</span>
                    </span>
                  </label>
                ))}
              </div>
            ) : null}
            {controlIds.length > 0 ? (
              <p className="text-[12px] text-ink-muted mt-1.5">
                <Paperclip size={12} className="inline mr-1" />
                {t('evidence.upload.controlsSelected', { count: controlIds.length })}
              </p>
            ) : null}
          </Field>

          {error ? (
            <p role="alert" className="text-[12.5px]" style={{ color: 'var(--critical)' }}>
              {error}
            </p>
          ) : null}
        </div>
      </Modal>
    </div>
  );
}

function Field({
  label,
  htmlFor,
  hint,
  children,
}: {
  label: string;
  htmlFor?: string;
  hint?: string;
  children: React.ReactNode;
}) {
  return (
    <div>
      <label htmlFor={htmlFor} className="block text-[13px] font-medium text-ink mb-1">
        {label}
      </label>
      {hint ? <p className="text-[12px] text-ink-muted mb-1.5">{hint}</p> : null}
      {children}
    </div>
  );
}
