// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Choosing evidence files, by click, keyboard or drop, and following each one
// until it is saved. The dialog owns the list and the drop events.

import { AlertTriangle, CheckCircle2, FileText, Upload, X } from 'lucide-react';
import { useI18n } from '../../hooks/useI18n';
import type { UploadItem } from './uploadItems';

export function EvidenceFilePicker({
  items,
  dragging,
  disabled,
  onPick,
  onRemove,
}: {
  items: UploadItem[];
  dragging: boolean;
  disabled: boolean;
  onPick: (files: File[]) => void;
  onRemove: (id: string) => void;
}) {
  const { t } = useI18n();
  const done = items.filter((i) => i.status === 'done').length;
  const started = items.some((i) => i.status !== 'queued' && i.status !== 'refused');

  return (
    <div className="space-y-2">
      <p id="evidence-files-hint" className="text-[12px] text-ink-muted">
        {t('evidence.upload.hint')}
      </p>
      <label
        data-testid="evidence-dropzone"
        className={`relative flex items-center justify-center gap-2 px-3 py-5 rounded-lg border border-dashed text-[13px] focus-within:ring-2 focus-within:ring-accent ${
          dragging ? 'border-accent bg-accent/10 text-ink' : 'border-line text-ink-muted'
        } ${disabled ? 'opacity-60 cursor-not-allowed' : 'cursor-pointer hover:bg-surface-2'}`}
      >
        <Upload size={15} aria-hidden="true" />
        {t(dragging ? 'evidence.upload.drop' : 'evidence.upload.choose')}
        <input
          type="file"
          multiple
          className="sr-only"
          disabled={disabled}
          aria-describedby="evidence-files-hint"
          onChange={(e) => {
            onPick(Array.from(e.target.files ?? []));
            // So a file removed from the list can be chosen again.
            e.target.value = '';
          }}
        />
      </label>

      {items.length > 1 ? (
        <p className="text-[12px] text-ink-muted">{t('evidence.upload.manyHint')}</p>
      ) : null}

      {items.length > 0 ? (
        <ul className="rounded-lg border border-line divide-y divide-line">
          {items.map((item) => (
            <FileRow key={item.id} item={item} disabled={disabled} onRemove={onRemove} />
          ))}
        </ul>
      ) : null}

      {/* Always rendered: a live region that appears with its first text is
          commonly not announced. Percentages stay out of it. */}
      <p role="status" className="text-[12.5px] text-ink-muted">
        {started ? t('evidence.upload.summary', { done, count: items.length }) : ''}
      </p>
      {items.some((i) => i.status === 'refused') ? (
        <p role="alert" className="text-[12.5px] text-ink">
          {t('evidence.upload.removeRefused')}
        </p>
      ) : !disabled && done > 0 && done < items.length ? (
        <p role="alert" className="text-[12.5px] text-ink">
          {t('evidence.upload.partial')}
        </p>
      ) : null}
    </div>
  );
}

function FileRow({
  item,
  disabled,
  onRemove,
}: {
  item: UploadItem;
  disabled: boolean;
  onRemove: (id: string) => void;
}) {
  const { t } = useI18n();
  const { file, status, percent } = item;
  const bad = status === 'failed' || status === 'refused';
  const Icon = status === 'done' ? CheckCircle2 : bad ? AlertTriangle : FileText;
  const color = status === 'done' ? 'var(--low)' : bad ? 'var(--critical)' : undefined;
  const label =
    status === 'uploading'
      ? percent < 100
        ? t('evidence.upload.uploading', { percent })
        : t('evidence.upload.saving')
      : status === 'refused'
        ? t(`evidence.upload.${item.refusal ?? 'tooLarge'}`)
        : t(`evidence.upload.${status}`);

  return (
    <li data-testid="evidence-file" data-status={status} className="px-3 py-2 text-[13px]">
      <div className="flex items-center gap-2">
        <Icon
          size={15}
          aria-hidden="true"
          className="shrink-0 text-ink-muted"
          style={color ? { color } : undefined}
        />
        <span className="text-ink truncate flex-1 min-w-0" title={file.name}>
          {file.name}
        </span>
        <span className="text-[12px] text-ink-muted shrink-0">{label}</span>
        {status !== 'done' && !disabled ? (
          <button
            type="button"
            className="p-1 rounded-full hover:bg-surface-3 text-ink-muted shrink-0"
            aria-label={t('evidence.upload.remove', { name: file.name })}
            onClick={() => onRemove(item.id)}
          >
            <X size={14} aria-hidden="true" />
          </button>
        ) : null}
      </div>
      {status === 'uploading' ? (
        <div
          role="progressbar"
          aria-label={t('evidence.upload.progress', { name: file.name })}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={percent}
          className="mt-1.5 h-1.5 rounded-full bg-surface-3 overflow-hidden"
        >
          <div
            className="h-full bg-accent transition-[width] duration-fast motion-reduce:transition-none"
            style={{ width: `${percent}%` }}
          />
        </div>
      ) : null}
      {status === 'failed' && item.error ? (
        <p role="alert" className="mt-1 text-[12px] text-ink">
          {item.error}
        </p>
      ) : null}
    </li>
  );
}
