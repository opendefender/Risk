// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// When the open register reads its rows again (#2024): once per burst, never
// during the user's own change, and again after a failure.

import { act, renderHook } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const bus = vi.hoisted(() => ({
  event: new Set<(e: { aggregate: { type: string } }) => void>(),
  resync: new Set<(reason: string) => void>(),
}));
vi.mock('../../../lib/realtime', () => ({
  realtime: {
    onEvent: (l: (e: { aggregate: { type: string } }) => void) => {
      bus.event.add(l);
      return () => bus.event.delete(l);
    },
    onResync: (l: (reason: string) => void) => {
      bus.resync.add(l);
      return () => bus.resync.delete(l);
    },
  },
}));

import type { QuietRead } from '../../../hooks/useRiskStore';
import { LIVE_DELAY_MS, LIVE_RETRY_MS, useLiveRegister } from '../useLiveRegister';

const emit = (type: string) => bus.event.forEach((l) => l({ aggregate: { type } }));
const wait = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));

const read = vi.fn<(signal: AbortSignal) => Promise<QuietRead>>();
const mount = (busy = false) =>
  renderHook((p: { busy: boolean }) => useLiveRegister(read, p.busy), { initialProps: { busy } });

beforeEach(() => {
  vi.useFakeTimers();
  read.mockReset().mockResolvedValue('applied');
});
afterEach(() => vi.useRealTimers());

describe('useLiveRegister', () => {
  it('reads once for a burst of events', async () => {
    mount();
    for (let i = 0; i < 200; i += 1) emit('risk');
    expect(read).not.toHaveBeenCalled();
    await wait(LIVE_DELAY_MS * 5);
    expect(read).toHaveBeenCalledTimes(1);
  });

  it.each(['risk', 'mitigation', 'asset'])('listens to %s events', async (type) => {
    mount();
    emit(type);
    await wait(LIVE_DELAY_MS);
    expect(read).toHaveBeenCalledTimes(1);
  });

  it('ignores what a row does not show', async () => {
    mount();
    emit('incident');
    await wait(LIVE_DELAY_MS * 2);
    expect(read).not.toHaveBeenCalled();
  });

  it('reads again for an event that arrives during a read', async () => {
    let answer: (v: QuietRead) => void = () => undefined;
    read.mockImplementationOnce(() => new Promise((resolve) => (answer = resolve)));
    mount();
    emit('risk');
    await wait(LIVE_DELAY_MS);
    emit('risk');
    await wait(LIVE_DELAY_MS * 3);
    expect(read).toHaveBeenCalledTimes(1);
    answer('applied');
    await wait(LIVE_DELAY_MS);
    expect(read).toHaveBeenCalledTimes(2);
  });

  it('waits for the end of the user’s own change', async () => {
    const { rerender } = mount(true);
    emit('risk');
    await wait(LIVE_DELAY_MS * 3);
    expect(read).not.toHaveBeenCalled();
    rerender({ busy: false });
    await wait(LIVE_DELAY_MS);
    expect(read).toHaveBeenCalledTimes(1);
  });

  it('drops the read under way when the user starts a change, and reads after it', async () => {
    read.mockImplementationOnce(() => new Promise(() => undefined));
    const { rerender } = mount();
    emit('risk');
    await wait(LIVE_DELAY_MS);
    rerender({ busy: true });
    expect(read.mock.calls[0]?.[0].aborted).toBe(true);
    await wait(LIVE_DELAY_MS * 3);
    expect(read).toHaveBeenCalledTimes(1);
    rerender({ busy: false });
    await wait(LIVE_DELAY_MS);
    expect(read).toHaveBeenCalledTimes(2);
  });

  it('reads again when the rows moved under the answer', async () => {
    read.mockResolvedValueOnce('superseded');
    mount();
    emit('risk');
    await wait(LIVE_DELAY_MS * 2);
    expect(read).toHaveBeenCalledTimes(2);
  });

  it('tries again after a failure, then waits for the next event', async () => {
    read.mockResolvedValue('failed');
    mount();
    emit('risk');
    await wait(LIVE_DELAY_MS);
    for (const delay of LIVE_RETRY_MS) await wait(delay);
    expect(read).toHaveBeenCalledTimes(1 + LIVE_RETRY_MS.length);
    await wait(60_000);
    expect(read).toHaveBeenCalledTimes(1 + LIVE_RETRY_MS.length);
    emit('risk');
    await wait(LIVE_DELAY_MS);
    expect(read).toHaveBeenCalledTimes(2 + LIVE_RETRY_MS.length);
  });

  it('reads again when the stream says events were lost', async () => {
    mount();
    bus.resync.forEach((l) => l('sequence_gap'));
    await wait(LIVE_DELAY_MS);
    expect(read).toHaveBeenCalledTimes(1);
  });

  it('drops the read under way when the organization changes', async () => {
    read.mockImplementationOnce(() => new Promise(() => undefined));
    mount();
    emit('risk');
    await wait(LIVE_DELAY_MS);
    const signal = read.mock.calls[0]?.[0];
    bus.resync.forEach((l) => l('tenant_changed'));
    expect(signal?.aborted).toBe(true);
    await wait(LIVE_DELAY_MS);
    expect(read).toHaveBeenCalledTimes(2);
  });

  it('stops with the page', async () => {
    const { unmount } = mount();
    emit('risk');
    unmount();
    await wait(LIVE_DELAY_MS * 2);
    expect(read).not.toHaveBeenCalled();
    expect(bus.event.size + bus.resync.size).toBe(0);
  });
});
