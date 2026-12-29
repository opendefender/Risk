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

/** Retry up to `max` times, never on a refusal the server will repeat (4xx but 408/429). */
export function retryUnlessPlanRefusal(max: number) {
  return (failures: number, err: unknown): boolean =>
    !isDefinitiveRefusal(err) && failures < max;
}
