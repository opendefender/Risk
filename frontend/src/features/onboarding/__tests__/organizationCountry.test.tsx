// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1868: choosing a country fills its currency and time zone; both stay editable.

import { describe, it, expect, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

vi.mock('../../../services/activationService', async () => {
  const actual = await vi.importActual<typeof import('../../../services/activationService')>(
    '../../../services/activationService',
  );
  return {
    ...actual,
    activationService: {
      getState: vi.fn(),
      markCelebrated: vi.fn(),
      getOnboardingState: vi.fn().mockResolvedValue({
        current_step: 'organization',
        steps: ['organization', 'goal', 'framework', 'score', 'cover'],
        skipped_steps: [],
        step_index: 0,
        completed: false,
        percent: 0,
        answers: {},
        landing: '/dashboard',
      }),
      saveStep: vi.fn(),
      complete: vi.fn(),
      getSuggestions: vi.fn().mockResolvedValue({}),
      getPosture: vi.fn(),
    },
  };
});

import { OrganizationStep } from '../wizard/steps';
import { COUNTRIES, guessCountry } from '../countries';
import { SUPPORTED_CURRENCIES } from '../../financial/financialService';

function renderStep() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={['/onboarding/organization']}>
        <OrganizationStep />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

describe('OrganizationStep country', () => {
  it('fills currency and time zone, which stay editable', async () => {
    const user = userEvent.setup();
    renderStep();
    const country = await screen.findByTestId('org-country');
    await user.selectOptions(country, 'CM');

    const currency = screen.getByLabelText(/devise/i) as HTMLSelectElement;
    const tz = screen.getByLabelText(/fuseau horaire/i) as HTMLInputElement;
    await waitFor(() => expect(currency.value).toBe('XAF'));
    expect(tz.value).toBe('Africa/Douala');

    await user.selectOptions(currency, 'EUR');
    expect(currency.value).toBe('EUR');
    await user.clear(tz);
    await user.type(tz, 'Europe/Paris');
    expect(tz.value).toBe('Europe/Paris');
  });

  // #1821: a currency offered here and unknown to the calculation reads as FCFA.
  // The Go test TestSupportedCurrencies_MatchTheFrontend holds the other half.
  it('offers exactly the currencies the calculation supports', async () => {
    renderStep();
    const currency = (await screen.findByLabelText(/devise/i)) as HTMLSelectElement;
    const offered = Array.from(currency.options)
      .map((o) => o.value)
      .filter(Boolean);
    expect(offered).toEqual([...SUPPORTED_CURRENCIES]);
    for (const c of COUNTRIES) expect(offered).toContain(c.currency);
  });
});

describe('guessCountry (#1923)', () => {
  it('preselects the country of the time zone', async () => {
    const real = Intl.DateTimeFormat.prototype.resolvedOptions;
    const spy = vi
      .spyOn(Intl.DateTimeFormat.prototype, 'resolvedOptions')
      .mockImplementation(function (this: Intl.DateTimeFormat) {
        return { ...real.call(this), timeZone: 'Africa/Douala' };
      });
    try {
      renderStep();
      expect(await screen.findByTestId('org-country')).toHaveValue('CM');
    } finally {
      spy.mockRestore();
    }
  });
  it('suggests the country of the time zone', () => {
    expect(guessCountry('Africa/Douala')).toBe('CM');
  });
  it('suggests nothing it does not know', () => {
    expect(guessCountry('Asia/Tokyo')).toBe('');
  });
});
