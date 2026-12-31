// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

function statusOf(err: unknown): number | undefined {
  return (err as { response?: { status?: number } } | null)?.response?.status;
}

// A 402 is the plan saying no (#783): asking again cannot change the answer.
// Queries and mutations share this so neither replays a plan refusal — a
// tenant at a cap would otherwise wait out the backoff before the cap notice.
export function isPlanRefusal(err: unknown): boolean {
  return statusOf(err) === 402;
}

// Any 4xx is the server's answer to this exact request, and the same request
// gets the same answer (#1937): a critical incident refused closure for a
// missing post-mortem waited out three retries, ~9 s, before the user read
// anything. 408 and 429 are the exceptions — they mean "not now", not "no".
export function isDefinitiveRefusal(err: unknown): boolean {
  const status = statusOf(err);
  if (status === undefined) return false;
  return status >= 400 && status < 500 && status !== 408 && status !== 429;
}

// A POST adds a row each time it is received. After a 5xx or a lost connection
// the first one may already be stored, so sending it again could file the same
// record twice (#1987). 408 and 429 are safe: the server did not process it.
// A key that would make the replay safe is #517.
function mayAlreadyBeStored(err: unknown): boolean {
  const method = (err as { config?: { method?: string } } | null)?.config?.method;
  const status = statusOf(err);
  return method?.toLowerCase() === 'post' && status !== 408 && status !== 429;
}

/** The policy for writes: as below, and a POST that may be stored is never replayed. */
export function retryWrite(max: number) {
  const retry = retryUnlessPlanRefusal(max);
  return (failures: number, err: unknown): boolean =>
    !mayAlreadyBeStored(err) && retry(failures, err);
}

/** Retry up to `max` times, never on a refusal the server will repeat (4xx but 408/429). */
export function retryUnlessPlanRefusal(max: number) {
  return (failures: number, err: unknown): boolean => !isDefinitiveRefusal(err) && failures < max;
}

/**
 * The app-wide defaults for writes, used by main.tsx and tested from here.
 * Never a 4xx (#783, #1937): a refused write would wait ~9-14 s before the user
 * reads why. Nor a POST that may already be stored (#1987).
 */
export const writeDefaults = {
  networkMode: 'online' as const,
  retry: retryWrite(3),
  retryDelay: (attempt: number) => Math.min(1000 * 2 ** attempt, 15_000),
};
