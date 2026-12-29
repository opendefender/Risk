// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// What useCreateEvidence and evidenceService.create promise the dialog (#1924):
// one attempt, progress and cancellation reach the request, and the library is
// refreshed even when the answer is lost.

import type { ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('../../../lib/api', () => ({ api: { post: vi.fn() } }));

import { api } from '../../../lib/api';
import { EVIDENCE_QUERY_KEY, useCreateEvidence } from '../useEvidence';

const post = vi.mocked(api.post);

function setup() {
  // The app-wide policy retries mutations; this hook must opt out of it.
  const client = new QueryClient({ defaultOptions: { mutations: { retry: 3, retryDelay: 0 } } });
  const invalidate = vi.spyOn(client, 'invalidateQueries');
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
  const { result } = renderHook(() => useCreateEvidence(), { wrapper });
  return { create: result.current.mutateAsync, invalidate };
}

const file = new File(['%PDF-1.4'], 'a.pdf', { type: 'application/pdf' });

beforeEach(() => {
  post.mockReset();
});

describe('useCreateEvidence', () => {
  it('sends a refused file once, and still refreshes the library', async () => {
    post.mockImplementation(async () => {
      throw new Error('413');
    });
    const { create, invalidate } = setup();

    let failure: unknown;
    await act(async () => {
      failure = await create({ input: { title: 'A', file } }).catch((e: unknown) => e);
    });

    expect(failure).toBeInstanceOf(Error);

    expect(post).toHaveBeenCalledTimes(1);
    expect(invalidate).toHaveBeenCalledWith({ queryKey: EVIDENCE_QUERY_KEY });
  });

  it('hands the request its cancel signal and reports whole percents', async () => {
    const { signal } = new AbortController();
    const onProgress = vi.fn();
    post.mockImplementation(async (_url, _body, config) => {
      config?.onUploadProgress?.({ loaded: 1, total: 3, bytes: 1, lengthComputable: true });
      config?.onUploadProgress?.({ loaded: 1, bytes: 1, lengthComputable: false });
      return { data: {} };
    });
    const { create } = setup();

    await act(async () => {
      await create({ input: { title: 'A', file }, options: { signal, onProgress } });
    });

    expect(post.mock.calls[0][2]?.signal).toBe(signal);
    expect(onProgress).toHaveBeenCalledExactlyOnceWith(33);
  });
});
