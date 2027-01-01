// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Regression tests for the api client's transparent refresh-and-retry on an
// expired access token (audit-2026 #242): without it, every fetch-on-mount
// widget rendered zeros the moment the 15-minute access token lapsed.

import axios from 'axios';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { api, refreshSessionOutcome, replacingSession } from '../api';
import * as connection from '../connection';
import { getAccessToken, setAccessToken } from '../session';

type MockCall = (config: unknown) => Promise<unknown>;

const origAdapter = api.defaults.adapter;

beforeEach(() => {
  setAccessToken(null);
  // Stub window.location so the failure path's redirect does not blow up jsdom.
  Object.defineProperty(window, 'location', {
    configurable: true,
    value: { href: '' },
    writable: true,
  });
});

afterEach(() => {
  api.defaults.adapter = origAdapter;
  vi.restoreAllMocks();
});

function expired(config: unknown, code = 'TOKEN_EXPIRED') {
  const err = new Error('401') as Error & { response?: unknown; config?: unknown };
  err.response = {
    status: 401,
    data: { code },
    headers: {},
    config,
    statusText: '',
  };
  err.config = config;
  return err;
}

function ok(config: unknown, data: unknown) {
  return { status: 200, statusText: 'OK', headers: {}, data, config };
}

describe('api interceptor — refresh & retry on TOKEN_EXPIRED', () => {
  it('refreshes once and replays the request with the new token', async () => {
    const post = vi.spyOn(axios, 'post').mockResolvedValue({
      status: 200,
      data: { token_pair: { access_token: 'fresh-token' } },
    } as never);

    let calls = 0;
    const adapter: MockCall = async (config) => {
      calls += 1;
      if (calls === 1) throw expired(config);
      return ok(config, { total_risks: 11 });
    };
    api.defaults.adapter = adapter as never;

    const res = await api.get('/stats');

    expect(calls).toBe(2); // original 401 + one retry
    expect(post).toHaveBeenCalledTimes(1); // exactly one refresh
    expect((res.data as { total_risks: number }).total_risks).toBe(11);
    expect(getAccessToken()).toBe('fresh-token'); // in-memory token updated
  });

  it('shares a single refresh across concurrent expired requests', async () => {
    const post = vi
      .spyOn(axios, 'post')
      .mockResolvedValue({ status: 200, data: { token_pair: { access_token: 't' } } } as never);

    const seen: Record<string, number> = {};
    const adapter: MockCall = async (config) => {
      const url = (config as { url: string }).url;
      seen[url] = (seen[url] ?? 0) + 1;
      if (seen[url] === 1) throw expired(config);
      return ok(config, { url });
    };
    api.defaults.adapter = adapter as never;

    await Promise.all([api.get('/a'), api.get('/b'), api.get('/c')]);

    // Three requests expired together but only ONE refresh was issued.
    expect(post).toHaveBeenCalledTimes(1);
  });

  it('redirects to /login when the refresh itself fails', async () => {
    vi.spyOn(axios, 'post').mockRejectedValue(new Error('refresh 401'));

    const adapter: MockCall = async (config) => {
      throw expired(config);
    };
    api.defaults.adapter = adapter as never;

    await expect(api.get('/stats')).rejects.toBeTruthy();
    expect(window.location.href).toBe('/login');
  });
});

// #691: the access cookie expires with its token, so after 15 minutes the API
// sees no credential and answers UNAUTHORIZED — never TOKEN_EXPIRED.
describe('api interceptor — an expired access cookie (issue 691)', () => {
  it('refreshes and replays when the API reports no credential (UNAUTHORIZED)', async () => {
    const post = vi.spyOn(axios, 'post').mockResolvedValue({
      status: 200,
      data: { token_pair: { access_token: 'fresh-token' } },
    } as never);

    let calls = 0;
    const adapter: MockCall = async (config) => {
      calls += 1;
      if (calls === 1) throw expired(config, 'UNAUTHORIZED');
      return ok(config, { unread: 3 });
    };
    api.defaults.adapter = adapter as never;

    const res = await api.get('/notifications/unread-count');

    expect(post).toHaveBeenCalledTimes(1);
    expect(calls).toBe(2);
    expect((res.data as { unread: number }).unread).toBe(3);
    expect(window.location.href).toBe('');
  });

  it('does not try to refresh a revoked token', async () => {
    const post = vi.spyOn(axios, 'post');
    const adapter: MockCall = async (config) => {
      throw expired(config, 'TOKEN_REVOKED');
    };
    api.defaults.adapter = adapter as never;

    await expect(api.get('/stats')).rejects.toBeTruthy();
    expect(post).not.toHaveBeenCalled();
    expect(window.location.href).toBe('/login');
  });

  it('sends the user to /login once, without looping, when the replay is still refused', async () => {
    const post = vi
      .spyOn(axios, 'post')
      .mockResolvedValue({ status: 200, data: { token_pair: { access_token: 't' } } } as never);
    let calls = 0;
    const adapter: MockCall = async (config) => {
      calls += 1;
      throw expired(config, 'UNAUTHORIZED');
    };
    api.defaults.adapter = adapter as never;

    await expect(api.get('/stats')).rejects.toBeTruthy();
    expect(post).toHaveBeenCalledTimes(1);
    expect(calls).toBe(2); // the original and one replay, nothing more
    expect(window.location.href).toBe('/login');
  });
});

// #2025 — a password change ends every session and gives the browser a new one in
// its cookies. The other tabs still hold the revoked token in memory.
describe('api interceptor — a revoked token in memory (issue 2025)', () => {
  type Sent = { url: string; headers: { get(name: string): unknown } };

  /** Refuses the given bearer tokens, and requests on the cookie unless it is valid. */
  function server(revoked: string[], cookie: () => boolean): (string | undefined)[] {
    const seen: (string | undefined)[] = [];
    api.defaults.adapter = (async (config: Sent) => {
      const bearer = config.headers.get('Authorization') as string | undefined;
      seen.push(bearer ?? undefined);
      const allowed = bearer ? !revoked.includes(bearer) : cookie();
      if (!allowed) throw expired(config, 'TOKEN_REVOKED');
      return ok(config, { fine: true });
    }) as never;
    return seen;
  }

  it('replays on the cookie and keeps the tab signed in', async () => {
    setAccessToken('old');
    const post = vi.spyOn(axios, 'post');
    const seen = server(['Bearer old'], () => true);

    await expect(api.get('/risks')).resolves.toMatchObject({ data: { fine: true } });
    await api.get('/assets');

    expect(seen).toEqual(['Bearer old', undefined, undefined]);
    expect(post).not.toHaveBeenCalled();
    expect(window.location.href).toBe('');
  });

  it('goes to /login after one replay when the device was really signed out', async () => {
    setAccessToken('old');
    const seen = server(['Bearer old'], () => false);

    await expect(api.get('/risks')).rejects.toBeTruthy();

    expect(seen).toHaveLength(2);
    expect(window.location.href).toBe('/login');
  });

  it('keeps a token renewed while the request was in flight', async () => {
    setAccessToken('old');
    api.defaults.adapter = (async (config: Sent) => {
      if (config.headers.get('Authorization') === 'Bearer old') {
        setAccessToken('new');
        throw expired(config, 'TOKEN_REVOKED');
      }
      return ok(config, {});
    }) as never;

    await api.get('/risks');
    expect(getAccessToken()).toBe('new');
  });

  it('waits for a password change in progress before replaying', async () => {
    let cookieIsNew = false;
    let finish: () => void = () => undefined;
    const change = replacingSession(new Promise<void>((resolve) => (finish = resolve)));
    const seen = server([], () => cookieIsNew);

    const poll = api.get('/notifications/unread-count');
    await vi.waitFor(() => expect(seen).toHaveLength(1));
    await Promise.resolve();
    expect(seen).toHaveLength(1);

    cookieIsNew = true;
    finish();
    await change;
    await expect(poll).resolves.toMatchObject({ data: { fine: true } });
    expect(window.location.href).toBe('');
  });

  it('does not make the password change wait for itself', async () => {
    setAccessToken('old');
    server(['Bearer old'], () => false);

    await expect(replacingSession(api.post('/auth/password/change', {}))).rejects.toBeTruthy();
    expect(window.location.href).toBe('/login');
  });
});

// #872 — the MFA challenge and mandated enrolment are authenticated by a
// short-lived token of their own, not by the session. Their 401s say "this
// sign-in attempt is over", which the screen explains. Refreshing an unrelated
// session or reloading /login wiped that explanation and left the user on a
// blank password form. The request says so with `ownCredential`, set by
// authService when it sends an MFA token.
describe('api interceptor — requests with their own credential keep their 401s (issue 872)', () => {
  for (const code of ['TOKEN_REVOKED', 'TOKEN_EXPIRED', 'TOKEN_INVALID', 'UNAUTHORIZED']) {
    it(`neither refreshes nor redirects on ${code}`, async () => {
      const post = vi.spyOn(axios, 'post');
      let calls = 0;
      const adapter: MockCall = async (config) => {
        calls += 1;
        throw expired(config, code);
      };
      api.defaults.adapter = adapter as never;

      const err = await api
        .post('/auth/mfa/verify', { code: '123456' }, { ownCredential: true })
        .catch((e: unknown) => e);
      expect((err as { response?: { data?: { code?: string } } }).response?.data?.code).toBe(code);
      expect(post).not.toHaveBeenCalled();
      expect(calls).toBe(1);
      expect(window.location.href).toBe('');
    });
  }

  it('still refreshes the same endpoint when it runs on the session (Settings)', async () => {
    const post = vi
      .spyOn(axios, 'post')
      .mockResolvedValue({ status: 200, data: { token_pair: { access_token: 't' } } } as never);
    let calls = 0;
    const adapter: MockCall = async (config) => {
      calls += 1;
      if (calls === 1) throw expired(config, 'TOKEN_EXPIRED');
      return ok(config, { verified: true });
    };
    api.defaults.adapter = adapter as never;

    await api.post('/auth/mfa/verify', { code: '123456' });
    expect(post).toHaveBeenCalledTimes(1);
    expect(calls).toBe(2);
  });

  it('still sends an ordinary request with a revoked token to /login', async () => {
    const adapter: MockCall = async (config) => {
      throw expired(config, 'TOKEN_REVOKED');
    };
    api.defaults.adapter = adapter as never;

    await expect(api.get('/auth/mfa/status')).rejects.toBeTruthy();
    expect(window.location.href).toBe('/login');
  });
});

// #701 — the realtime client renews in the background and must not sign a user
// out over a refresh that never reached the server.
describe('api interceptor — a request with its own credential keeps it (GHSA-45mr-j2w6-m4jv)', () => {
  // An organisation switch reaches the MFA step while a session token is in
  // memory. The MFA token must be the one the server sees.
  it('does not replace the MFA token with the session token', async () => {
    setAccessToken('session-token-for-a');
    let sent: unknown;
    api.defaults.adapter = (async (config: { headers: { Authorization?: string } }) => {
      sent = config.headers.Authorization;
      return ok(config, {});
    }) as never;

    await api.post(
      '/auth/mfa/setup',
      {},
      {
        headers: { Authorization: 'Bearer mfa-token-for-b' },
        ownCredential: true,
      },
    );

    expect(sent).toBe('Bearer mfa-token-for-b');
  });

  it('still sends the session token on an ordinary request', async () => {
    setAccessToken('session-token-for-a');
    let sent: unknown;
    api.defaults.adapter = (async (config: { headers: { Authorization?: string } }) => {
      sent = config.headers.Authorization;
      return ok(config, {});
    }) as never;

    await api.get('/risks');

    expect(sent).toBe('Bearer session-token-for-a');
  });
});

describe('refreshSessionOutcome', () => {
  it('reports a refusal when the server answers', async () => {
    const err = Object.assign(new axios.AxiosError('401'), {
      response: { status: 401, data: {}, headers: {}, statusText: '', config: {} },
    });
    vi.spyOn(axios, 'post').mockRejectedValue(err);
    await expect(refreshSessionOutcome()).resolves.toBe('refused');
  });

  it('reports the server unreachable when no answer came back', async () => {
    vi.spyOn(axios, 'post').mockRejectedValue(new axios.AxiosError('Network Error'));
    await expect(refreshSessionOutcome()).resolves.toBe('unreachable');
  });

  it('reports a renewal and records the new token', async () => {
    vi.spyOn(axios, 'post').mockResolvedValue({
      status: 200,
      data: { token_pair: { access_token: 'renewed-token' } },
    } as never);
    await expect(refreshSessionOutcome()).resolves.toBe('renewed');
    expect(getAccessToken()).toBe('renewed-token');
  });
});

// #1924: the instance defaults to application/json, and axios serialises a
// FormData sent under that type to JSON, where a File is `{}`. The evidence
// library lost every file that way.
describe('api interceptor: FormData bodies (issue 1924)', () => {
  interface Sent {
    data: unknown;
    contentType: string;
  }

  function capture(failFirst = false): Sent[] {
    const sent: Sent[] = [];
    const adapter = async (config: { data: unknown; headers: { getContentType(): unknown } }) => {
      sent.push({ data: config.data, contentType: String(config.headers.getContentType() ?? '') });
      if (failFirst && sent.length === 1) throw expired(config);
      return ok(config, {});
    };
    api.defaults.adapter = adapter as never;
    return sent;
  }

  function formWithFile(): { form: FormData; file: File } {
    const file = new File(['%PDF-1.4'], 'proof.pdf', { type: 'application/pdf' });
    const form = new FormData();
    form.append('file', file);
    return { form, file };
  }

  it('sends the form itself, file included, when the caller sets no header', async () => {
    const sent = capture();
    const { form, file } = formWithFile();

    await api.post('/evidence', form);

    expect(sent[0].data).toBeInstanceOf(FormData);
    expect((sent[0].data as FormData).get('file')).toBe(file);
    expect(sent[0].contentType).not.toContain('application/json');
  });

  it('keeps the file on the replay that follows a session refresh', async () => {
    vi.spyOn(axios, 'post').mockResolvedValue({
      status: 200,
      data: { token_pair: { access_token: 't' } },
    } as never);
    const sent = capture(true);
    const { form, file } = formWithFile();

    await api.post('/evidence', form);

    expect(sent).toHaveLength(2);
    expect((sent[1].data as FormData).get('file')).toBe(file);
    expect(sent[1].contentType).not.toContain('application/json');
  });

  it('still sends a plain object as JSON', async () => {
    const sent = capture();

    await api.post('/evidence', { title: 'A link' });

    expect(sent[0].data).toBe('{"title":"A link"}');
    expect(sent[0].contentType).toContain('application/json');
  });
});

describe('api interceptor: connection state (issue 1924)', () => {
  it('ignores a request we cancelled, and reports one that got no answer', async () => {
    const failed = vi.spyOn(connection, 'markApiFailure');

    api.defaults.adapter = (async () => {
      throw new axios.CanceledError();
    }) as never;
    await expect(api.get('/evidence')).rejects.toBeTruthy();
    expect(failed).not.toHaveBeenCalled();

    api.defaults.adapter = (async () => {
      throw new axios.AxiosError('Network Error');
    }) as never;
    await expect(api.get('/evidence')).rejects.toBeTruthy();
    expect(failed).toHaveBeenCalledTimes(1);
  });
});
