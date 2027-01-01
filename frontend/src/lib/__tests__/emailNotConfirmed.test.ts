// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { AxiosError, type AxiosResponse } from 'axios';
import { describe, expect, it, vi } from 'vitest';

import { api, onEmailNotConfirmed } from '../api';

describe('the refusal of an unconfirmed address', () => {
  it('is signalled, whether the request asked for JSON or for a file, and still rejects', async () => {
    const heard = vi.fn();
    const stop = onEmailNotConfirmed(heard);
    const refuse = (status: number, data: unknown) =>
      expect(
        api.get('/x', {
          adapter: (config) =>
            Promise.reject(
              new AxiosError('refused', 'ERR_BAD_REQUEST', config, null, {
                status,
                statusText: '',
                headers: {},
                config,
                data,
              } as AxiosResponse),
            ),
        }),
      ).rejects.toThrow();
    const body = { code: 'EMAIL_NOT_CONFIRMED' };
    await refuse(403, body);
    expect(heard).toHaveBeenCalledTimes(1);
    await refuse(403, new Blob([JSON.stringify(body)]));
    expect(heard).toHaveBeenCalledTimes(2);

    await refuse(400, body);
    await refuse(403, { code: 'FORBIDDEN' });
    await refuse(403, new Blob(['%PDF']));
    expect(heard).toHaveBeenCalledTimes(2);
    stop();
  });
});
