// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { afterEach, describe, expect, it, vi } from 'vitest';

vi.mock('../../lib/api', async (original) => ({
  ...(await original<typeof import('../../lib/api')>()),
  api: { post: vi.fn(async () => ({ data: {} })), get: vi.fn() },
}));

import { useAuthStore } from '../useAuthStore';
import { browserLang, langChoice, useUIStore } from '../../store/uiStore';

afterEach(() => useUIStore.getState().followBrowserLang());

// #1923: the sign-in page follows the browser, and the next person inherits nothing.
describe('signing out', () => {
  it.each(['setLang', 'setProfileLang'] as const)('forgets a language set with %s', (set) => {
    const other = browserLang() === 'fr' ? 'en' : 'fr';
    useUIStore.getState()[set](other);
    expect(useUIStore.getState().lang).toBe(other);

    useAuthStore.getState().logout();

    expect(langChoice()).toBeNull();
    expect(useUIStore.getState().lang).toBe(browserLang());
  });
});
