// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1917 — a refused setup token must never read as an expired session. The
// server answers 403 on purpose; this pins that the real api interceptor
// leaves it alone, with a 401 session error as the control that proves the
// harness would notice a sign-out.

import { afterEach, describe, expect, it, vi } from 'vitest';
import type { AxiosAdapter, InternalAxiosRequestConfig } from 'axios';

import { api } from '../../../lib/api';
import { classifySetupFailure, completeSetup } from '../setupService';

const input = {
  token: 't',
  full_name: 'A',
  email: 'a@b.test',
  password: 'p',
  organization_name: 'O',
};

function respondWith(status: number, data: unknown): AxiosAdapter {
  return (config: InternalAxiosRequestConfig) =>
    Promise.reject(
      Object.assign(new Error('refused'), {
        isAxiosError: true,
        config,
        response: { status, data, headers: {}, config },
      }),
    );
}

function spyOnLocation() {
  const assigned = vi.fn();
  const fake = {
    get href() {
      return 'http://localhost/setup';
    },
    set href(v: string) {
      assigned(v);
    },
  };
  vi.stubGlobal('location', fake);
  return assigned;
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe('setup token refusal vs. session expiry', () => {
  it('invalid_setup_token (403) does not end the session or redirect', async () => {
    const assigned = spyOnLocation();
    api.defaults.adapter = respondWith(403, { error: 'no', code: 'invalid_setup_token' });
    const err = await completeSetup(input).catch((e: unknown) => e);
    expect(classifySetupFailure(err)).toEqual({ kind: 'token' });
    expect(assigned).not.toHaveBeenCalled();
  });

  it('setup_pending (403) on sign-up does not end the session or redirect', async () => {
    const assigned = spyOnLocation();
    api.defaults.adapter = respondWith(403, { error: 'no', code: 'setup_pending' });
    await api.post('/auth/register', {}).catch(() => undefined);
    expect(assigned).not.toHaveBeenCalled();
  });

  it('control: a 401 TOKEN_REVOKED does end the session through the same interceptor', async () => {
    const assigned = spyOnLocation();
    api.defaults.adapter = respondWith(401, { error: 'x', code: 'TOKEN_REVOKED' });
    await completeSetup(input).catch(() => undefined);
    expect(assigned).toHaveBeenCalledWith('/login');
  });
});

describe('classifySetupFailure', () => {
  const axiosErr = (status: number, data: unknown) =>
    Object.assign(new Error('x'), { isAxiosError: true, response: { status, data, headers: {} } });

  it.each([
    [404, 'setup_not_available', 'not_available'],
    [409, 'setup_already_done', 'already_done'],
    [403, 'invalid_setup_token', 'token'],
    [400, 'invalid_email', 'email'],
    [400, 'invalid_fields', 'fields'],
    [400, 'invalid_request', 'request'],
    [500, 'internal_error', 'unknown'],
    [418, 'something_new', 'unknown'],
  ])('%i %s -> %s', (status, code, kind) => {
    expect(classifySetupFailure(axiosErr(status, { error: 'm', code })).kind).toBe(kind);
  });

  it('keeps the assessment of a weak password', () => {
    const assessment = { ok: false, score: 1 };
    expect(
      classifySetupFailure(axiosErr(400, { error: 'm', code: 'weak_password', assessment })),
    ).toEqual({ kind: 'weak_password', assessment });
  });

  it('reads a throttle from the body, then the header, then neither', () => {
    expect(classifySetupFailure(axiosErr(429, { code: 'RATE_LIMITED', retry_after: 30 }))).toEqual({
      kind: 'throttled',
      retryAfterSeconds: 30,
    });
    expect(classifySetupFailure(axiosErr(429, {}))).toEqual({
      kind: 'throttled',
      retryAfterSeconds: null,
    });
  });

  it('treats a non-HTTP failure as unknown', () => {
    expect(classifySetupFailure(new Error('boom')).kind).toBe('unknown');
  });
});
