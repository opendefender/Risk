// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The files waiting in the "record evidence" dialog, and where each one stands.

/** Mirrors EvidenceMaxBytes in backend/pkg/fileupload/fileupload.go. The server decides. */
export const EVIDENCE_MAX_BYTES = 15 * 1024 * 1024;

/** The evidence title column holds 255 characters. */
const TITLE_MAX = 255;

/**
 * 'refused' is a file this dialog will not send (too large, empty); 'failed' is
 * one the server or the network turned down, which can be sent again.
 */
export type UploadStatus = 'queued' | 'uploading' | 'done' | 'failed' | 'refused';

export interface UploadItem {
  id: string;
  file: File;
  status: UploadStatus;
  percent: number;
  /** Why the file cannot be sent; the view words it. */
  refusal?: 'tooLarge' | 'empty';
  /** What to show under a failed upload. */
  error?: string;
}

const keyOf = (f: File) => `${f.name}|${f.size}|${f.lastModified}`;

/** Appends files to the list, leaving out the ones already in it. */
export function addFiles(items: UploadItem[], files: File[]): UploadItem[] {
  const known = new Set(items.map((i) => i.id));
  const added: UploadItem[] = [];
  for (const file of files) {
    const id = keyOf(file);
    if (known.has(id)) continue;
    known.add(id);
    const refusal =
      file.size === 0 ? 'empty' : file.size > EVIDENCE_MAX_BYTES ? 'tooLarge' : undefined;
    added.push({ id, file, status: refusal ? 'refused' : 'queued', percent: 0, refusal });
  }
  return [...items, ...added];
}

/**
 * The title one file is recorded under. Several files sharing a title would be
 * indistinguishable in the library, so each then carries its file name too.
 */
export function titleFor(title: string, filename: string, several: boolean): string {
  const full = !title ? filename : several ? `${title} · ${filename}` : title;
  return full.slice(0, TITLE_MAX);
}
