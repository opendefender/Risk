// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1967: the parts of a drawer section that open on demand or fail on their own.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';

import { useUIStore } from '../../../store/uiStore';
import type { UiRisk } from '../riskMap';

const mappings = vi.hoisted(() => ({ current: {} as Record<string, unknown> }));
const refetch = vi.hoisted(() => vi.fn());

vi.mock('../useSmartScore', () => ({
  useRiskSmartScore: () => ({
    isLoading: false,
    isError: false,
    data: {
      score: 64,
      criticality: 'high',
      explanation: '',
      factors: [
        ['threat_intel', 2],
        ['vulnerabilities', 18],
        ['business_criticality', 21],
        ['financial_value', 5],
        ['internet_exposure', 12],
      ].map(([key, contribution]) => ({
        key,
        label: '',
        weight: 0.1,
        value: 0.5,
        contribution,
        detail: '',
      })),
    },
  }),
}));
vi.mock('../useTaxonomy', () => ({
  useRiskMappings: () => mappings.current,
  useCreateMapping: () => ({ mutateAsync: vi.fn(), isPending: false }),
  useDeleteMapping: () => ({ mutate: vi.fn() }),
}));

import { DrawerControls, DrawerSmart } from '../RiskDrawerSections';

const risk = { id: 'r1', name: 'Rançongiciel', raw: {} } as unknown as UiRisk;
const show = (node: React.ReactNode) => render(<MemoryRouter>{node}</MemoryRouter>);

beforeEach(() => {
  useUIStore.setState({ lang: 'fr' });
  refetch.mockClear();
});

describe('SmartScore section', () => {
  it('shows the three strongest factors, and the rest on demand', async () => {
    show(<DrawerSmart r={risk} />);
    expect(screen.getByRole('heading', { name: 'Priorité (SmartScore)' })).toBeInTheDocument();
    for (const f of ['Criticité métier', 'Vulnérabilités', 'Exposition Internet'])
      expect(screen.getByText(f)).toBeInTheDocument();
    expect(screen.queryByText('Valeur financière')).not.toBeInTheDocument();
    expect(screen.queryByText('Configurer les pondérations')).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'Voir les 5 facteurs' }));
    expect(screen.getAllByText('Valeur financière').length).toBeGreaterThan(0);
    expect(screen.getByRole('button', { name: 'Configurer les pondérations' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Réduire le détail' })).toHaveAttribute(
      'aria-expanded',
      'true',
    );
  });
});

describe('controls section', () => {
  it('says the controls failed to load, with a retry, instead of "none"', async () => {
    mappings.current = { isError: true, refetch };
    show(<DrawerControls r={risk} />);
    expect(screen.getByText(/n’ont pas pu être chargés/)).toBeInTheDocument();
    expect(screen.queryByText('Aucun contrôle associé')).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Réessayer' }));
    expect(refetch).toHaveBeenCalled();
  });

  it('says there is none when the list is empty', () => {
    mappings.current = { data: [], refetch };
    show(<DrawerControls r={risk} />);
    expect(screen.getByText('Aucun contrôle associé')).toBeInTheDocument();
  });
});
