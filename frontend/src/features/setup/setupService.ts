// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// First-administrator setup (#1917): the two public calls behind /setup.
//
// Both routes are unauthenticated. A wrong setup token answers 403, never 401,
// on purpose: the api interceptor ends the session on a 401 carrying a session
// error code and on nothing else, so a refused token cannot sign anyone out.

import axios from 'axios';

import { api } from '../../lib/api';
import type { PasswordAssessment } from '../auth/authService';
import type { components } from '../../types/openapi.generated';

export type SetupStatus = components['schemas']['SetupStatus'];
export type SetupAdminInput = components['schemas']['SetupAdminInput'];
export type SetupAdminCreated = components['schemas']['SetupAdminCreated'];
export type SetupErrorBody = components['schemas']['SetupError'];
export type SetupErrorCode = SetupErrorBody['code'];

/** Whether the install still has no administrator and a setup token is waiting. */
export async function fetchSetupNeeded(): Promise<boolean> {
  const { data } = await api.get<SetupStatus>('/setup/status');
  return data.needs_setup === true;
}

/** Creates the first administrator. No session is issued; the caller signs in. */
export async function completeSetup(input: SetupAdminInput): Promise<SetupAdminCreated> {
  const { data } = await api.post<SetupAdminCreated>('/setup/admin', input);
  return data;
}

/** What a refused setup call means for the screen, already classified. */
export type SetupFailure =
  | { kind: 'not_available' }
  | { kind: 'already_done' }
  | { kind: 'token' }
  | { kind: 'email' }
  | { kind: 'fields' }
  | { kind: 'weak_password'; assessment: PasswordAssessment | undefined }
  | { kind: 'request' }
  | { kind: 'throttled'; retryAfterSeconds: number | null }
  | { kind: 'unknown' };

const CODES: readonly string[] = [
  'setup_not_available',
  'invalid_setup_token',
  'invalid_email',
  'invalid_fields',
  'weak_password',
  'setup_already_done',
  'invalid_request',
  'internal_error',
];

function isSetupCode(value: unknown): value is SetupErrorCode {
  return typeof value === 'string' && CODES.includes(value);
}

/**
 * Reads a failed call. Unknown codes and non-HTTP failures fall to `unknown`
 * (a generic, retryable message) rather than throwing: this runs inside a
 * catch block.
 */
export function classifySetupFailure(err: unknown): SetupFailure {
  if (!axios.isAxiosError(err) || !err.response) return { kind: 'unknown' };
  const { status, data } = err.response;
  const body = (data ?? {}) as { code?: unknown; assessment?: PasswordAssessment } & {
    retry_after?: unknown;
  };

  if (status === 429 || body.code === 'RATE_LIMITED') {
    const header = Number(err.response.headers?.['retry-after']);
    const seconds =
      typeof body.retry_after === 'number' && body.retry_after > 0
        ? body.retry_after
        : Number.isFinite(header) && header > 0
          ? header
          : null;
    return { kind: 'throttled', retryAfterSeconds: seconds };
  }

  const code = isSetupCode(body.code) ? body.code : null;
  switch (code) {
    case 'setup_not_available':
      return { kind: 'not_available' };
    case 'setup_already_done':
      return { kind: 'already_done' };
    case 'invalid_setup_token':
      return { kind: 'token' };
    case 'invalid_email':
      return { kind: 'email' };
    case 'invalid_fields':
      return { kind: 'fields' };
    case 'weak_password':
      return { kind: 'weak_password', assessment: body.assessment };
    case 'invalid_request':
      return { kind: 'request' };
    case 'internal_error':
    case null:
      return { kind: 'unknown' };
    default:
      return { kind: 'unknown' };
  }
}
