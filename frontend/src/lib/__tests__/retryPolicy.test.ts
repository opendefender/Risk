// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #783 criterion 15 — a 402 is never retried, by a query or by a mutation. The
// effect is asserted: how many times the service was called.

import { afterEach, describe, it, expect } from 'vitest';
import { QueryClient, onlineManager } from '@tanstack/react-query';
import { retryUnlessPlanRefusal, writeDefaults } from '../retryPolicy';

const refusal = {
  response: { status: 402, data: { code: 'limit_reached', limit_key: 'frameworks' } },
};
const outage = { response: { status: 503 } };

function client() {
  return new QueryClient({
    defaultOptions: {
      queries: { retry: retryUnlessPlanRefusal(2), retryDelay: 0 },
      // The app's own defaults, only without the wait.
      mutations: { ...writeDefaults, retryDelay: 0 },
    },
  });
}

describe('retryUnlessPlanRefusal', () => {
  it('calls a capped create exactly once', async () => {
    let calls = 0;
    const qc = client();
    const m = qc.getMutationCache().build(qc, {
      mutationFn: async () => {
        calls++;
        throw refusal;
      },
    });
    await expect(m.execute(undefined)).rejects.toBe(refusal);
    expect(calls).toBe(1);
  });

  it('still retries a mutation that failed for another reason', async () => {
    let calls = 0;
    const qc = client();
    const m = qc.getMutationCache().build(qc, {
      mutationFn: async () => {
        calls++;
        throw outage;
      },
    });
    await expect(m.execute(undefined)).rejects.toBe(outage);
    expect(calls).toBe(4);
  });

  it('TestRetryPolicy_ValidationRefusal — calls a refused close exactly once (#1937)', async () => {
    let calls = 0;
    const qc = client();
    const refused = { response: { status: 400, data: { error: 'publish its post-mortem first' } } };
    const m = qc.getMutationCache().build(qc, {
      mutationFn: async () => {
        calls++;
        throw refused;
      },
    });
    await expect(m.execute(undefined)).rejects.toBe(refused);
    expect(calls).toBe(1);
  });

  it('still retries a rate-limited mutation (429 means not now, not no)', async () => {
    let calls = 0;
    const qc = client();
    const limited = { response: { status: 429 } };
    const m = qc.getMutationCache().build(qc, {
      mutationFn: async () => {
        calls++;
        throw limited;
      },
    });
    await expect(m.execute(undefined)).rejects.toBe(limited);
    expect(calls).toBe(4);
  });

  it('calls a gated query exactly once', async () => {
    let calls = 0;
    const qc = client();
    await expect(
      qc.fetchQuery({
        queryKey: ['cti', 'threats'],
        queryFn: async () => {
          calls++;
          throw refusal;
        },
      }),
    ).rejects.toBe(refusal);
    expect(calls).toBe(1);
  });
});

describe('writeDefaults: a create is never sent twice on its own (#1987)', () => {
  /** Runs a write that always fails this way, and counts how often it left. */
  async function attempts(failure: unknown): Promise<number> {
    let calls = 0;
    const qc = client();
    const m = qc.getMutationCache().build(qc, {
      mutationFn: async () => {
        calls++;
        throw failure;
      },
    });
    await expect(m.execute(undefined)).rejects.toBe(failure);
    return calls;
  }

  it.each([500, 502, 503, 504])('sends a POST answered %i once', async (status) => {
    expect(await attempts({ config: { method: 'post' }, response: { status } })).toBe(1);
  });

  it('sends a POST whose answer was lost once', async () => {
    expect(await attempts({ config: { method: 'post' }, code: 'ERR_NETWORK' })).toBe(1);
  });

  it.each([408, 429])('still retries a POST answered %i: it was not processed', async (status) => {
    expect(await attempts({ config: { method: 'post' }, response: { status } })).toBe(4);
  });

  it.each(['put', 'patch', 'delete'])('still retries a %s after an outage', async (method) => {
    expect(await attempts({ config: { method }, response: { status: 503 } })).toBe(4);
  });

  afterEach(() => onlineManager.setOnline(true));

  it('holds a create made offline and sends it once on reconnection', async () => {
    let calls = 0;
    const qc = client();
    qc.mount();
    onlineManager.setOnline(false);
    const m = qc.getMutationCache().build(qc, {
      mutationFn: async () => {
        calls++;
        return 'stored';
      },
    });
    const done = m.execute(undefined);
    await Promise.resolve();
    expect(m.state.isPaused).toBe(true);
    expect(calls).toBe(0);
    onlineManager.setOnline(true);
    await expect(done).resolves.toBe('stored');
    expect(calls).toBe(1);
    qc.unmount();
  });
});
