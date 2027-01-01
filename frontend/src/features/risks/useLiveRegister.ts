// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Keeps the open register in step with changes made elsewhere (#2024).
//
// The shared realtime sync (features/realtime) invalidates React Query keys, and
// the register's rows live in the risk store: nothing told it to read again. This
// hook listens to the same events and asks the page for a quiet read.
//
// One read at a time, a second after the first event, whatever the number of
// events: a bulk change or an asset tied to many risks announces each risk.

import { useEffect, useRef } from 'react';

import type { QuietRead } from '../../hooks/useRiskStore';
import { realtime } from '../../lib/realtime';

/** What a row shows: the risk, its plans (their count) and its assets (their names). */
const ROW_AGGREGATES: readonly string[] = ['risk', 'mitigation', 'asset'];

export const LIVE_DELAY_MS = 1_000;
/** Waits after a failed read. After the last one, the next event starts again. */
export const LIVE_RETRY_MS: readonly number[] = [2_000, 5_000, 15_000];

/**
 * @param read One quiet read of the rows on screen. It must not reject.
 * @param busy The user's own change, or a visible load, is under way. The read
 *   waits for its end: the server could still answer with the old value.
 */
export function useLiveRegister(
  read: (signal: AbortSignal) => Promise<QuietRead>,
  busy: boolean,
): void {
  const latest = useRef({ read, busy });
  const resume = useRef<() => void>(() => undefined);
  const pause = useRef<() => void>(() => undefined);

  useEffect(() => {
    latest.current = { read, busy };
    if (busy) pause.current();
    else resume.current();
  }, [read, busy]);

  useEffect(() => {
    let timer: ReturnType<typeof setTimeout> | null = null;
    let reading: AbortController | null = null;
    let wanted = false;
    let failures = 0;

    const schedule = (delay: number) => {
      if (timer === null && reading === null) timer = setTimeout(() => void run(), delay);
    };
    const run = async () => {
      timer = null;
      // `resume` schedules again when the user's change is done.
      if (latest.current.busy) return;
      wanted = false;
      const controller = new AbortController();
      reading = controller;
      const outcome = await latest.current.read(controller.signal);
      if (controller.signal.aborted) return;
      reading = null;
      if (outcome === 'failed') {
        const delay = LIVE_RETRY_MS[failures];
        failures += 1;
        if (delay !== undefined) {
          wanted = true;
          schedule(delay);
          return;
        }
      }
      failures = 0;
      if (outcome === 'superseded') wanted = true;
      if (wanted) schedule(LIVE_DELAY_MS);
    };
    const request = () => {
      wanted = true;
      schedule(LIVE_DELAY_MS);
    };
    const abort = () => {
      reading?.abort();
      reading = null;
    };

    pause.current = () => {
      if (reading === null) return;
      abort();
      wanted = true;
    };
    resume.current = () => {
      if (wanted) schedule(LIVE_DELAY_MS);
    };
    const offEvent = realtime.onEvent((event) => {
      if (ROW_AGGREGATES.includes(event.aggregate.type)) request();
    });
    const offResync = realtime.onResync((reason) => {
      // The read under way belongs to the organization just left.
      if (reason === 'tenant_changed') abort();
      request();
    });
    return () => {
      offEvent();
      offResync();
      resume.current = () => undefined;
      pause.current = () => undefined;
      if (timer !== null) clearTimeout(timer);
      abort();
    };
  }, []);
}
