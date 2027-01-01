// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1980: the server words its messages in the language of the interface, so the
// client names that language on every request.

import { AxiosError, AxiosHeaders, type InternalAxiosRequestConfig } from 'axios';
import { afterEach, describe, expect, it } from 'vitest';

import { useUIStore } from '../../store/uiStore';
import { api } from '../api';
import { apiErrorMessage } from '../apiError';

const origAdapter = api.defaults.adapter;

afterEach(() => {
  api.defaults.adapter = origAdapter;
  useUIStore.setState({ lang: 'fr' });
});

function failure(data: unknown): AxiosError {
  const config = { headers: new AxiosHeaders() } as InternalAxiosRequestConfig;
  return new AxiosError('400', 'ERR_BAD_REQUEST', config, null, {
    status: 400,
    statusText: '',
    headers: {},
    config,
    data,
  });
}

describe('interface language sent to the server', () => {
  it.each(['fr', 'en'] as const)('sends %s as Accept-Language', async (lang) => {
    useUIStore.setState({ lang });
    let sent: unknown;
    api.defaults.adapter = async (config) => {
      sent = config.headers['Accept-Language'];
      return { status: 200, statusText: 'OK', headers: {}, data: {}, config };
    };

    await api.get('/risks');

    expect(sent).toBe(lang);
  });
});

describe('apiErrorMessage', () => {
  it('never shows a machine code', () => {
    expect(apiErrorMessage(failure({ error: 'validation_failed' }))).toBe('');
    expect(apiErrorMessage(failure({ error: 'evidence_required', message: 'Ajoutez.' }))).toBe(
      'Ajoutez.',
    );
  });

  it('returns a sentence as it came', () => {
    expect(apiErrorMessage(failure({ error: 'Risque introuvable.' }))).toBe('Risque introuvable.');
  });
});
