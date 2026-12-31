// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Sending a list of evidence files, shared by the "record evidence" dialog and
// the control drawer so both behave the same way (#1925).

import { useEffect, useRef, useState, type DragEvent } from 'react';
import { useI18n } from '../../hooks/useI18n';
import { apiErrorCodeSync, apiErrorMessage } from '../../lib/apiError';
import type { EvidenceUploadOptions } from '../../services/evidenceService';
import { addFiles, type UploadItem } from './uploadItems';

/** Refusals the server names with a code, worded here in the user's language. */
const FILE_REFUSALS = new Set([
  'evidence_file_too_large',
  'evidence_file_empty',
  'evidence_file_type',
]);

/** `onAllSaved` runs once every file in the list is saved, and gets how many. */
export function useFileUploads(onAllSaved: (count: number) => void) {
  const { t } = useI18n();
  const [items, setItems] = useState<UploadItem[]>([]);
  const [pending, setPending] = useState(false);
  const [dragging, setDragging] = useState(false);
  const abort = useRef<AbortController | null>(null);
  // Leaving the page takes the screen away without closing it. The files still
  // waiting must not go out then, possibly under another session.
  useEffect(() => () => abort.current?.abort(), []);

  const toSend = items.filter((i) => i.status === 'queued' || i.status === 'failed');
  const doneCount = items.filter((i) => i.status === 'done').length;

  const patch = (id: string, change: Partial<UploadItem>) =>
    setItems((prev) => prev.map((i) => (i.id === id ? { ...i, ...change } : i)));

  const add = (files: File[]) => setItems((prev) => addFiles(prev, files));

  /** Everything is saved: the list has done its job. */
  function finish(count: number) {
    setItems([]);
    onAllSaved(count);
  }

  function errorText(e: unknown): string {
    const code = apiErrorCodeSync(e);
    if (FILE_REFUSALS.has(code)) return t(`errors.${code}`);
    return apiErrorMessage(e) || t('errors.failedToUploadEvidence');
  }

  /** Marks the work as running and hands it the signal that stops it. */
  async function run(work: (signal: AbortSignal) => Promise<void>) {
    const controller = new AbortController();
    abort.current = controller;
    setPending(true);
    try {
      await work(controller.signal);
    } finally {
      setPending(false);
    }
  }

  /**
   * Sends every file not saved yet, one at a time: the bars advance in a
   * readable order, and one slow link is not split between every file. A refused
   * file does not stop the rest.
   */
  const sendAll = (send: (file: File, options: EvidenceUploadOptions) => Promise<unknown>) =>
    run(async (signal) => {
      let saved = doneCount;
      for (const item of toSend) {
        patch(item.id, { status: 'uploading', percent: 0, error: undefined });
        try {
          await send(item.file, {
            signal,
            onProgress: (percent) => patch(item.id, { percent }),
          });
          saved += 1;
          patch(item.id, { status: 'done', percent: 100 });
        } catch (e) {
          if (signal.aborted) return;
          patch(item.id, { status: 'failed', error: errorText(e) });
        }
        if (signal.aborted) return;
      }
      if (saved === items.length) finish(saved);
    });

  /** Dropping the last unsaved file after a partial success finishes the job. */
  function remove(id: string) {
    const left = items.filter((i) => i.id !== id);
    setItems(left);
    if (left.length > 0 && left.every((i) => i.status === 'done')) finish(left.length);
  }

  // The whole overlay takes the drop. A file released beside the zone would
  // otherwise make the browser open it, and the form would be lost.
  const carriesFiles = (e: DragEvent) => Array.from(e.dataTransfer.types).includes('Files');
  const dropHandlers = {
    onDragOver: (e: DragEvent) => {
      if (!carriesFiles(e)) return;
      e.preventDefault();
      setDragging(!pending);
    },
    onDragLeave: (e: DragEvent) => {
      // A dialog is portalled: its nodes are not inside the element that listens.
      const to = e.relatedTarget as Element | null;
      if (!e.currentTarget.contains(to) && !to?.closest('[aria-modal="true"]')) {
        setDragging(false);
      }
    },
    onDrop: (e: DragEvent) => {
      if (!carriesFiles(e)) return;
      e.preventDefault();
      setDragging(false);
      if (!pending) add(Array.from(e.dataTransfer.files));
    },
  };

  return {
    items,
    pending,
    doneCount,
    failed: items.some((i) => i.status === 'failed'),
    /** Something to send, nothing refused in the list, nothing running. */
    ready: !pending && toSend.length > 0 && !items.some((i) => i.status === 'refused'),
    run,
    sendAll,
    /** Stops the file in flight and the ones still waiting. */
    stop: () => abort.current?.abort(),
    errorText,
    dropHandlers,
    pickerProps: { items, dragging, disabled: pending, onPick: add, onRemove: remove },
  };
}
