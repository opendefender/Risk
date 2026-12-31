// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1948: a delete that was announced happens, even when its page is left.

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, renderHook } from '@testing-library/react';

type ToastOptions = { action: { onClick: () => void } };
const toast = vi.hoisted(() =>
  Object.assign(vi.fn<(message: string, options: ToastOptions) => void>(), { error: vi.fn() }),
);
vi.mock('sonner', () => ({ toast }));

import { useSoftDelete } from '../useSoftDelete';

describe('useSoftDelete', () => {
  const onCommit = vi.fn(() => Promise.resolve());
  const start = () => {
    const hook = renderHook(() =>
      useSoftDelete<{ id: string }>({ onCommit, message: () => 'supprimé' }),
    );
    act(() => hook.result.current.remove({ id: 'a' }));
    return hook;
  };
  beforeEach(() => {
    vi.useFakeTimers();
    vi.clearAllMocks();
  });
  afterEach(() => vi.useRealTimers());

  it('still deletes when the page is left before the delay', async () => {
    const { unmount } = start();
    unmount();
    expect(onCommit).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(5000);
    expect(onCommit).toHaveBeenCalledExactlyOnceWith('a');
  });

  it('can still be undone from the toast after leaving', async () => {
    const { unmount } = start();
    unmount();
    toast.mock.calls[0][1].action.onClick();
    await vi.advanceTimersByTimeAsync(6000);
    expect(onCommit).not.toHaveBeenCalled();
  });
});
