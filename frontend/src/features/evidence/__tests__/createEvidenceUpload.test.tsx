// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The "record evidence" dialog with files (#1924): drop, several files, the
// progress of each, and what happens when only some of them are saved.

import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('../../compliance/useCompliance', () => ({
  useFrameworks: () => ({ frameworks: [] }),
  useControls: () => ({ controls: [] }),
}));

import { useUIStore } from '../../../store/uiStore';
import type { EvidenceUploadOptions } from '../../../services/evidenceService';
import type { CreateEvidenceInput } from '../../../types/evidence';
import { CreateEvidenceModal } from '../CreateEvidenceModal';
import { EVIDENCE_MAX_BYTES, addFiles, titleFor } from '../uploadItems';

type Submit = (input: CreateEvidenceInput, options?: EvidenceUploadOptions) => Promise<unknown>;

const onSubmit = vi.fn<Submit>();
const onRecorded = vi.fn();
const onClose = vi.fn();

const pdf = (name: string, size = 10) => {
  const file = new File(['%PDF-1.4'], name, { type: 'application/pdf' });
  Object.defineProperty(file, 'size', { value: size });
  return file;
};

const show = () =>
  render(<CreateEvidenceModal onClose={onClose} onSubmit={onSubmit} onRecorded={onRecorded} />);

const drop = (files: File[]) =>
  fireEvent.drop(screen.getByTestId('evidence-dropzone'), {
    dataTransfer: { types: ['Files'], files },
  });

const rows = () => screen.queryAllByTestId('evidence-file');
const row = (name: string) => rows().find((r) => within(r).queryByText(name))!;
const save = () => fireEvent.click(screen.getByRole('button', { name: 'Save' }));

beforeEach(() => {
  useUIStore.setState({ lang: 'en' });
  onSubmit.mockReset().mockResolvedValue({});
  onRecorded.mockReset();
  onClose.mockReset();
});

afterEach(() => {
  useUIStore.setState({ lang: 'fr' });
});

describe('record evidence: files', () => {
  it('records each dropped file as its own evidence, then reports the count', async () => {
    show();
    drop([pdf('a.pdf'), pdf('b.pdf')]);
    fireEvent.change(screen.getByPlaceholderText(/Penetration test/), { target: { value: 'Q4' } });
    save();

    await waitFor(() => expect(onRecorded).toHaveBeenCalledExactlyOnceWith(2));
    const sent = onSubmit.mock.calls.map(([input]) => [input.title, input.file?.name]);
    expect(sent).toEqual([
      ['Q4 · a.pdf', 'a.pdf'],
      ['Q4 · b.pdf', 'b.pdf'],
    ]);
  });

  it('adds chosen files to dropped ones, once each, and lets one be removed', () => {
    show();
    const a = pdf('a.pdf');
    drop([a]);
    fireEvent.change(document.querySelector('input[type="file"]')!, {
      target: { files: [a, pdf('b.pdf')] },
    });
    expect(rows()).toHaveLength(2);

    fireEvent.click(screen.getByRole('button', { name: 'Remove a.pdf' }));
    expect(rows()).toHaveLength(1);
    expect(row('b.pdf')).toBeDefined();
  });

  it('leaves a text drag alone, so it still lands in a field', () => {
    show();
    const notPrevented = fireEvent.drop(screen.getByTestId('evidence-dropzone'), {
      dataTransfer: { types: ['text/plain'], files: [] },
    });
    expect(notPrevented).toBe(true);
  });

  it('shows the progress of the file being sent', async () => {
    let report: ((p: number) => void) | undefined;
    let finish: (v: unknown) => void = () => {};
    onSubmit.mockImplementation((_input, options) => {
      report = options?.onProgress;
      return new Promise((resolve) => (finish = resolve));
    });
    show();
    drop([pdf('a.pdf')]);
    save();

    const bar = await screen.findByRole('progressbar', { name: 'Upload of a.pdf' });
    expect(bar).toHaveAttribute('aria-valuenow', '0');
    act(() => report?.(42));
    expect(bar).toHaveAttribute('aria-valuenow', '42');
    expect(screen.getByText('42%')).toBeInTheDocument();

    await act(async () => finish({}));
    expect(onRecorded).toHaveBeenCalledWith(1);
  });

  it('keeps going after a failure, says why, and retries only what failed', async () => {
    onSubmit.mockImplementation(async (input) => {
      if (input.file?.name === 'b.pdf') {
        throw Object.assign(new Error('400'), {
          isAxiosError: true,
          response: { data: { error: 'This file type is not allowed.' } },
        });
      }
    });
    show();
    drop([pdf('a.pdf'), pdf('b.pdf'), pdf('c.pdf')]);
    save();

    const retry = await screen.findByRole('button', { name: 'Retry' });
    expect(row('a.pdf')).toHaveAttribute('data-status', 'done');
    expect(row('b.pdf')).toHaveAttribute('data-status', 'failed');
    expect(row('c.pdf')).toHaveAttribute('data-status', 'done');
    expect(screen.getByText('This file type is not allowed.')).toBeInTheDocument();
    expect(screen.getByText('2 of 3 files saved')).toBeInTheDocument();
    expect(onRecorded).not.toHaveBeenCalled();

    onSubmit.mockReset().mockResolvedValue({});
    fireEvent.click(retry);
    await waitFor(() => expect(onRecorded).toHaveBeenCalledWith(3));
    expect(onSubmit.mock.calls.map(([input]) => input.file?.name)).toEqual(['b.pdf']);
  });

  it("words the server's file refusal in the user's language", async () => {
    useUIStore.setState({ lang: 'fr' });
    onSubmit.mockRejectedValue(
      Object.assign(new Error('400'), {
        isAxiosError: true,
        response: {
          data: { error: 'This file type is not allowed.', code: 'evidence_file_type' },
        },
      }),
    );
    show();
    drop([pdf('a.exe')]);
    fireEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));

    expect(await screen.findByText(/Ce type de fichier n'est pas accepté/)).toBeInTheDocument();
    expect(screen.queryByText(/not allowed/)).toBeNull();
  });

  it('refuses an oversized file before sending anything', () => {
    show();
    drop([pdf('big.pdf', EVIDENCE_MAX_BYTES + 1), pdf('ok.pdf', EVIDENCE_MAX_BYTES)]);

    expect(screen.getByText('This file is larger than 15 MB.')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();

    fireEvent.click(screen.getByRole('button', { name: 'Remove big.pdf' }));
    expect(screen.getByRole('button', { name: 'Save' })).toBeEnabled();
    expect(onSubmit).not.toHaveBeenCalled();
  });

  it('closing stops the file in flight and never sends the next one', async () => {
    let signal: AbortSignal | undefined;
    onSubmit.mockImplementation((_input, options) => {
      signal = options?.signal;
      return new Promise((_, reject) =>
        signal?.addEventListener('abort', () => reject(new Error('canceled'))),
      );
    });
    show();
    drop([pdf('a.pdf'), pdf('b.pdf')]);
    save();
    await waitFor(() => expect(signal).toBeDefined());
    await act(async () => {
      fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
    });

    expect(signal?.aborted).toBe(true);
    expect(onClose).toHaveBeenCalled();
    expect(onSubmit).toHaveBeenCalledTimes(1);
    expect(onRecorded).not.toHaveBeenCalled();
  });

  it('leaving the page mid-upload never sends the next file', async () => {
    let finish: (v: unknown) => void = () => {};
    onSubmit.mockImplementation(() => new Promise((resolve) => (finish = resolve)));
    const { unmount } = show();
    drop([pdf('a.pdf'), pdf('b.pdf')]);
    save();
    await waitFor(() => expect(onSubmit).toHaveBeenCalledTimes(1));

    unmount();
    // The first file was already through: its answer must not start the second.
    await act(async () => finish({}));

    expect(onSubmit.mock.calls[0][1]?.signal?.aborted).toBe(true);
    expect(onSubmit).toHaveBeenCalledTimes(1);
    expect(onRecorded).not.toHaveBeenCalled();
  });

  it('takes a file dropped beside the zone instead of letting the browser open it', () => {
    show();
    const notPrevented = fireEvent.drop(screen.getByRole('dialog'), {
      dataTransfer: { types: ['Files'], files: [pdf('a.pdf')] },
    });
    expect(notPrevented).toBe(false);
    expect(rows()).toHaveLength(1);
  });

  it('finishes when the only unsaved file is removed after a partial success', async () => {
    onSubmit.mockImplementation(async (input) => {
      if (input.file?.name === 'b.pdf') throw new Error('refused');
    });
    show();
    drop([pdf('a.pdf'), pdf('b.pdf')]);
    save();
    fireEvent.click(await screen.findByRole('button', { name: 'Remove b.pdf' }));
    expect(onRecorded).toHaveBeenCalledExactlyOnceWith(1);
  });

  it('keeps the live region in place before there is anything to say', async () => {
    onSubmit.mockImplementation(() => new Promise(() => {}));
    show();
    const status = screen.getByRole('status');
    expect(status).toBeEmptyDOMElement();
    drop([pdf('a.pdf')]);
    save();
    await waitFor(() => expect(status).toHaveTextContent('0 of 1 file saved'));
  });

  it('still records evidence without a file', async () => {
    show();
    fireEvent.change(screen.getByPlaceholderText(/Penetration test/), {
      target: { value: 'Wiki' },
    });
    fireEvent.change(screen.getByPlaceholderText('https://…'), {
      target: { value: 'https://example.org' },
    });
    save();
    await waitFor(() => expect(onRecorded).toHaveBeenCalledWith(1));
    expect(onSubmit.mock.calls[0][0]).toMatchObject({
      title: 'Wiki',
      external_url: 'https://example.org',
    });
  });
});

describe('record evidence: what is missing (#1987)', () => {
  const title = () => screen.getByLabelText('Title');

  it('marks the title, takes the focus there and sends nothing', async () => {
    show();
    fireEvent.change(screen.getByLabelText('Description'), { target: { value: 'Seen on site' } });
    expect(screen.queryByText('Give the evidence a title.')).toBeNull();
    save();

    expect(title()).toHaveAccessibleDescription('Give the evidence a title.');
    expect(title()).toBeInvalid();
    await waitFor(() => expect(title()).toHaveFocus());
    expect(onSubmit).not.toHaveBeenCalled();

    fireEvent.change(title(), { target: { value: 'Visit' } });
    expect(title()).toBeValid();
    save();
    await waitFor(() => expect(onRecorded).toHaveBeenCalledWith(1));
  });

  it('says that a file, a link or a description is needed', async () => {
    show();
    fireEvent.change(title(), { target: { value: 'Visit' } });
    save();

    expect(screen.getByRole('alert')).toHaveTextContent(/Add a file, a link or a description/);
    const link = screen.getByLabelText('External link');
    expect(link).toBeInvalid();
    await waitFor(() => expect(link).toHaveFocus());
    expect(onSubmit).not.toHaveBeenCalled();

    drop([pdf('a.pdf')]);
    expect(screen.queryByRole('alert')).toBeNull();
    expect(link).toBeValid();
  });

  it('speaks French in the French interface', () => {
    useUIStore.setState({ lang: 'fr' });
    show();
    fireEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(screen.getByLabelText('Intitulé')).toHaveAccessibleDescription(
      'Donnez un intitulé à la preuve.',
    );
  });
});

describe('uploadItems', () => {
  it('flags an empty file', () => {
    expect(addFiles([], [pdf('void.pdf', 0)])[0]).toMatchObject({
      status: 'refused',
      refusal: 'empty',
    });
  });

  it('titles a file by its name when no title is given, within the column', () => {
    expect(titleFor('', 'a.pdf', true)).toBe('a.pdf');
    expect(titleFor('Policy', 'a.pdf', false)).toBe('Policy');
    expect(titleFor('x'.repeat(300), 'a.pdf', true)).toHaveLength(255);
  });
});
