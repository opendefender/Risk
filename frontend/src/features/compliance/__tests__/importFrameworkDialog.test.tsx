// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1892: what a catalogue leaves out is read before the import, in the picker.

import { describe, it, expect, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import axe from 'axe-core';
import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

vi.mock('../../../lib/api', async () => {
  const actual = await vi.importActual<typeof import('../../../lib/api')>('../../../lib/api');
  const catalog = (key: string, name: string, version: string, description: string) => ({
    key,
    name,
    version,
    description,
    available: true,
    control_count: 10,
  });
  const get = vi.fn((url: string) =>
    Promise.resolve({
      data: url.includes('/catalogs')
        ? [
            catalog('cobac', 'COBAC (CEMAC) — Contrôle interne', 'R-2016/04', ''),
            catalog(
              'cobac-r-2024-01',
              'COBAC (CEMAC) — Risque informatique',
              'R-2024/01',
              'Articles 35 et 41 non couverts.',
            ),
          ]
        : {},
    }),
  );
  return { ...actual, api: { ...actual.api, get } };
});

import { ImportFrameworkDialog } from '../ComplianceModals';

describe('ImportFrameworkDialog', () => {
  it('shows the description of a catalogue, gap included, next to its import button', async () => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const { container } = render(
      <QueryClientProvider client={client}>
        <MemoryRouter>
          <ImportFrameworkDialog onClose={() => {}} />
        </MemoryRouter>
      </QueryClientProvider>,
    );
    expect(await screen.findByText('Articles 35 et 41 non couverts.')).toBeInTheDocument();
    expect(screen.getByText(/Contrôle interne/)).toBeInTheDocument();
    expect(screen.getByText(/Risque informatique/)).toBeInTheDocument();
    const { violations } = await axe.run(container, {
      rules: { 'color-contrast': { enabled: false } },
    });
    const blocking = violations.filter((v) => v.impact === 'serious' || v.impact === 'critical');
    expect(blocking.map((v) => v.id)).toEqual([]);
  });
});
