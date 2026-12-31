// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import axe from 'axe-core';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { useUIStore } from '../../../store/uiStore';
import { ImportFrameworkDialog } from '../ImportFrameworkDialog';

const mutateAsync = vi.fn();
const catalogs = vi.fn();
const toastError = vi.fn();
vi.mock('sonner', () => ({
  toast: { success: vi.fn(), error: (...a: unknown[]) => toastError(...a) },
}));
vi.mock('../../billing/PlanCapNotice', () => ({ PlanCapNotice: () => null }));
vi.mock('../useCompliance', () => ({
  useCatalogs: () => catalogs(),
  useFrameworks: () => ({ frameworks: [{ id: 'f0', name: 'ISO', catalog_key: 'iso27001-2022' }] }),
  useImportCatalogAsFramework: () => ({ mutateAsync }),
}));

const cat = (key: string, name: string, control_count: number, available = true) => ({
  key,
  name,
  version: '1',
  description: `Texte ${name}`,
  available,
  control_count,
});
const LIST = [
  cat('cobac', 'COBAC (CEMAC) — Contrôle interne', 45),
  cat('dora-2022-2554', 'DORA', 105),
  cat('iso27001-2022', 'ISO/IEC 27001', 93),
  cat('cm-loi-2024-017', 'Cameroun — Protection des données', 0, false),
];

beforeEach(() => {
  mutateAsync.mockReset();
  toastError.mockReset();
  catalogs.mockReturnValue({ data: LIST, isLoading: false, error: null, refetch: vi.fn() });
  useUIStore.getState().setLang('fr');
});

const submit = () => screen.getByTestId('framework-import-submit');
const box = (key: string) => screen.getByTestId(`catalog-${key}`).querySelector('input')!;

describe('ImportFrameworkDialog', () => {
  it('imports every ticked framework with one button', async () => {
    mutateAsync.mockImplementation(async (c: { key: string }) => ({
      framework: { id: `id-${c.key}`, name: c.key },
      result: { imported: 10, renumbered: [] },
    }));
    const onImported = vi.fn();
    const onClose = vi.fn();
    render(<ImportFrameworkDialog onClose={onClose} onImported={onImported} />);
    expect(submit()).toBeDisabled();
    await userEvent.click(box('cobac'));
    await userEvent.click(box('dora-2022-2554'));
    expect(screen.getByRole('dialog')).toHaveTextContent('2 référentiels choisis · 150 contrôles');
    await userEvent.click(submit());
    await waitFor(() => expect(onImported).toHaveBeenCalledWith(['id-cobac', 'id-dora-2022-2554']));
    expect(onClose).toHaveBeenCalled();
  });

  it('stops on a refusal, says which one, and keeps it ticked', async () => {
    mutateAsync
      .mockResolvedValueOnce({
        framework: { id: 'a', name: 'COBAC' },
        result: { imported: 45, renumbered: [] },
      })
      .mockRejectedValueOnce(new Error('boom'));
    const onClose = vi.fn();
    render(<ImportFrameworkDialog onClose={onClose} />);
    await userEvent.click(box('cobac'));
    await userEvent.click(box('dora-2022-2554'));
    await userEvent.click(submit());
    await waitFor(() => expect(toastError).toHaveBeenCalledWith(expect.stringContaining('DORA')));
    expect(onClose).not.toHaveBeenCalled();
    expect(box('cobac')).not.toBeChecked();
    expect(box('dora-2022-2554')).toBeChecked();
  });

  it('finds without accents, filters by region, and hides what cannot be imported', async () => {
    render(<ImportFrameworkDialog onClose={vi.fn()} />);
    expect(screen.queryByTestId('catalog-cm-loi-2024-017')).toBeNull();
    await userEvent.type(screen.getByRole('searchbox'), 'controle');
    expect(screen.getByTestId('catalog-cobac')).toBeInTheDocument();
    expect(screen.queryByTestId('catalog-dora-2022-2554')).toBeNull();
    await userEvent.clear(screen.getByRole('searchbox'));
    await userEvent.click(screen.getByRole('button', { name: 'Europe' }));
    expect(screen.getByTestId('catalog-dora-2022-2554')).toBeInTheDocument();
    expect(screen.queryByTestId('catalog-cobac')).toBeNull();
  });

  it('shows what a catalogue leaves out before the import (#1892)', () => {
    render(<ImportFrameworkDialog onClose={vi.fn()} />);
    expect(screen.getByTestId('catalog-cobac')).toHaveTextContent('Texte COBAC');
  });

  it('has no serious accessibility violation, list and error state (#1892)', async () => {
    const blocking = async () => {
      // The dialog is portalled: the render container would be empty.
      const { violations } = await axe.run(screen.getByRole('dialog'), {
        rules: { 'color-contrast': { enabled: false } },
      });
      return violations
        .filter((v) => v.impact === 'serious' || v.impact === 'critical')
        .map((v) => v.id);
    };
    const { unmount } = render(<ImportFrameworkDialog onClose={vi.fn()} />);
    expect(screen.getByTestId('catalog-cobac')).toBeInTheDocument();
    expect(await blocking()).toEqual([]);
    unmount();
    catalogs.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: new Error(),
      refetch: vi.fn(),
    });
    render(<ImportFrameworkDialog onClose={vi.fn()} />);
    expect(screen.getByRole('alert')).toBeInTheDocument();
    expect(await blocking()).toEqual([]);
  });

  it('says what is already imported, and shows an error with a retry', () => {
    const { unmount } = render(<ImportFrameworkDialog onClose={vi.fn()} />);
    expect(screen.getByTestId('catalog-iso27001-2022')).toHaveTextContent('Déjà importé');
    unmount();
    catalogs.mockReturnValue({
      data: undefined,
      isLoading: false,
      error: new Error(),
      refetch: vi.fn(),
    });
    render(<ImportFrameworkDialog onClose={vi.fn()} />);
    expect(screen.getByRole('alert')).toHaveTextContent('Impossible de charger');
    expect(screen.getByRole('button', { name: 'Réessayer' })).toBeInTheDocument();
  });
});
