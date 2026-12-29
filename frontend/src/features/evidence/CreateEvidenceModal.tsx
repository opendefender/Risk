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

import { useEffect, useRef, useState, type DragEvent } from 'react';
import { X, Paperclip } from 'lucide-react';
import { Btn } from '../../shared/ui';
import { useUIStore } from '../../store/uiStore';
import { useFrameworks, useControls } from '../compliance/useCompliance';
import { useI18n } from '../../hooks/useI18n';
import { apiErrorMessage } from '../../lib/apiError';
import type { EvidenceUploadOptions } from '../../services/evidenceService';
import { EVIDENCE_TYPE_META } from './evidenceMeta';
import { EvidenceFilePicker } from './EvidenceFilePicker';
import { addFiles, titleFor, type UploadItem } from './uploadItems';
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
  const [items, setItems] = useState<UploadItem[]>([]);
  const [pending, setPending] = useState(false);
  const [dragging, setDragging] = useState(false);
  const abort = useRef<AbortController | null>(null);
  // Leaving the page takes the dialog away without closing it. The files still
  // waiting must not go out then, possibly under another session.
  useEffect(() => () => abort.current?.abort(), []);
  const [frameworkId, setFrameworkId] = useState('');
  const [controlIds, setControlIds] = useState<string[]>(presetControlIds ?? []);
  const [error, setError] = useState<string | null>(null);

  const { frameworks } = useFrameworks();
  const { controls } = useControls(frameworkId || undefined);

  const toSend = items.filter((i) => i.status === 'queued' || i.status === 'failed');
  const doneCount = items.filter((i) => i.status === 'done').length;
  const refused = items.some((i) => i.status === 'refused');
  const failed = items.some((i) => i.status === 'failed');

  const substance = Boolean(items.length > 0 || externalUrl.trim() || description.trim());
  const canSubmit =
    !pending &&
    !refused &&
    (items.length > 0 ? toSend.length > 0 : Boolean(title.trim()) && substance);

  const patch = (id: string, change: Partial<UploadItem>) =>
    setItems((prev) => prev.map((i) => (i.id === id ? { ...i, ...change } : i)));

  async function submit() {
    setError(null);
    setPending(true);
    const controller = new AbortController();
    abort.current = controller;
    const shared = {
      type,
      description: description.trim() || undefined,
      external_url: externalUrl.trim() || undefined,
      collected_at: collectedAt || undefined,
      valid_until: validUntil || undefined,
      control_ids: controlIds,
    };
    try {
      if (items.length === 0) {
        await onSubmit({ ...shared, title: title.trim() }, { signal: controller.signal });
        if (controller.signal.aborted) return;
        onRecorded(1);
        return;
      }
      // One at a time: the bars advance in a readable order, and one slow link
      // is not split between every file. A refused file does not stop the rest.
      let saved = doneCount;
      for (const item of toSend) {
        patch(item.id, { status: 'uploading', percent: 0, error: undefined });
        try {
          await onSubmit(
            {
              ...shared,
              title: titleFor(title.trim(), item.file.name, items.length > 1),
              file: item.file,
            },
            { signal: controller.signal, onProgress: (percent) => patch(item.id, { percent }) },
          );
          saved += 1;
          patch(item.id, { status: 'done', percent: 100 });
        } catch (e) {
          if (controller.signal.aborted) return;
          patch(item.id, {
            status: 'failed',
            error: apiErrorMessage(e) || t('errors.failedToUploadEvidence'),
          });
        }
        if (controller.signal.aborted) return;
      }
      if (saved === items.length) onRecorded(saved);
    } catch (e) {
      if (controller.signal.aborted) return;
      setError(
        apiErrorMessage(e) ||
          tr(
            'La preuve n’a pas pu être enregistrée. Votre saisie est conservée. Réessayez.',
            'The evidence could not be saved. Your entries are still here. Try again.',
          ),
      );
    } finally {
      setPending(false);
    }
  }

  /** Dropping the last unsaved file after a partial success finishes the job. */
  function removeFile(id: string) {
    const left = items.filter((i) => i.id !== id);
    setItems(left);
    if (left.length > 0 && left.every((i) => i.status === 'done')) onRecorded(left.length);
  }

  /** Closing stops the file in flight and the ones still waiting. */
  function close() {
    abort.current?.abort();
    onClose();
  }

  // The whole dialog takes the drop. A file released beside the zone would
  // otherwise make the browser open it, and the form would be lost.
  const carriesFiles = (e: DragEvent) => Array.from(e.dataTransfer.types).includes('Files');
  function onDrop(e: DragEvent) {
    if (!carriesFiles(e)) return;
    e.preventDefault();
    setDragging(false);
    if (pending) return;
    const dropped = Array.from(e.dataTransfer.files);
    setItems((prev) => addFiles(prev, dropped));
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center p-4"
      onDragOver={(e) => {
        if (!carriesFiles(e)) return;
        e.preventDefault();
        setDragging(!pending);
      }}
      onDragLeave={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setDragging(false);
      }}
      onDrop={onDrop}
    >
      {/* A stray click must not stop an upload, so the backdrop is inert then. */}
      <div
        className="absolute inset-0 bg-surface-overlay backdrop-blur-sm"
        onClick={pending ? undefined : close}
      />
      {/* max-h + internal scroll: the submit button must never be pushed off
          screen on a short viewport, which is a bug this project has already had. */}
      {/* Announced as a dialog and named by its heading; the evidence library
          behind it stays in the accessibility tree otherwise. */}
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="create-evidence-title"
        className="relative w-full max-w-[560px] max-h-[90vh] flex flex-col rounded-xl bg-surface border border-line or-scalein"
      >
        <header className="px-5 py-4 border-b border-line flex items-center justify-between shrink-0">
          <h2 id="create-evidence-title" className="text-ink font-semibold text-[15px]">
            {tr('Enregistrer une preuve', 'Record evidence')}
          </h2>
          <button
            className="p-1.5 rounded-md hover:bg-surface-3 text-ink-muted"
            onClick={close}
            aria-label={tr('Fermer', 'Close')}
          >
            <X size={16} aria-hidden="true" />
          </button>
        </header>

        <div className="px-5 py-4 space-y-4 overflow-y-auto">
          <Field
            label={tr('Intitulé', 'Title')}
            hint={items.length > 1 ? t('evidence.upload.titleManyHint') : undefined}
          >
            <input
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder={tr(
                "ex. Rapport de test d'intrusion 2026",
                'e.g. Penetration test report 2026',
              )}
              className="w-full px-3 py-2 text-[13px] rounded-lg bg-surface-2 border border-line text-ink"
            />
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
            <EvidenceFilePicker
              items={items}
              dragging={dragging}
              disabled={pending}
              onPick={(files) => setItems((prev) => addFiles(prev, files))}
              onRemove={removeFile}
            />
          </div>

          <Field label={tr('Lien externe', 'External link')}>
            <input
              value={externalUrl}
              onChange={(e) => setExternalUrl(e.target.value)}
              placeholder="https://…"
              className="w-full px-3 py-2 text-[13px] rounded-lg bg-surface-2 border border-line text-ink"
            />
          </Field>

          <Field label={tr('Description', 'Description')}>
            <textarea
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              rows={2}
              className="w-full px-3 py-2 text-[13px] rounded-lg bg-surface-2 border border-line text-ink"
            />
          </Field>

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
                className="w-full px-3 py-2 text-[13px] rounded-lg bg-surface-2 border border-line text-ink"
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
                className="w-full px-3 py-2 text-[13px] rounded-lg bg-surface-2 border border-line text-ink"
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

          {!substance ? (
            <p className="text-[12.5px]" style={{ color: 'var(--medium)' }}>
              {t('evidence.upload.nothingAttached')}
            </p>
          ) : null}
          {error ? (
            <p role="alert" className="text-[12.5px]" style={{ color: 'var(--critical)' }}>
              {error}
            </p>
          ) : null}
        </div>

        <footer className="px-5 py-3.5 border-t border-line flex justify-end gap-2 shrink-0">
          <Btn
            onClick={close}
            label={doneCount > 0 && !pending ? tr('Fermer', 'Close') : tr('Annuler', 'Cancel')}
          />
          <Btn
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
        </footer>
      </div>
    </div>
  );
}

function Field({
  label,
  hint,
  children,
}: {
  label: string;
  hint?: string;
  children: React.ReactNode;
}) {
  return (
    <div>
      <label className="block text-[13px] font-medium text-ink mb-1">{label}</label>
      {hint ? <p className="text-[12px] text-ink-muted mb-1.5">{hint}</p> : null}
      {children}
    </div>
  );
}
