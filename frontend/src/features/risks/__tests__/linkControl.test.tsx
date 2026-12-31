// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1976: linking a risk to a control took two lists, "Ajouter" then "Enregistrer
// le mapping", with 45 controls and no search. The real hooks run here; only the
// API is stubbed.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { useUIStore } from '../../../store/uiStore';

const api = vi.hoisted(() => ({
  listImportedFrameworks: vi.fn(),
  listFrameworkControls: vi.fn(),
  listMappings: vi.fn(),
  createMapping: vi.fn(),
  deleteMapping: vi.fn(),
}));
vi.mock('../../../services/taxonomyService', () => ({ taxonomyService: api }));
const toast = vi.hoisted(() => ({ success: vi.fn(), error: vi.fn() }));
vi.mock('sonner', () => ({ toast }));

import { ComplianceMappingField } from '../ComplianceMappingField';
import { LinkControl } from '../LinkControl';

const control = (id: string, code: string, name: string) => ({
  id,
  reference_code: code,
  name,
  framework_id: 'iso',
});

function show(node: React.ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter>{node}</MemoryRouter>
    </QueryClientProvider>,
  );
}

beforeEach(() => {
  vi.clearAllMocks();
  useUIStore.setState({ lang: 'fr' });
  api.listImportedFrameworks.mockResolvedValue([{ id: 'iso', name: 'ISO 27001' }]);
  api.listFrameworkControls.mockResolvedValue([
    control('c1', 'A.5.1', 'Politiques de sécurité'),
    control('c2', 'A.8.13', 'Sauvegarde des informations'),
  ]);
  api.listMappings.mockResolvedValue([]);
  api.createMapping.mockResolvedValue({ id: 'm1' });
  api.deleteMapping.mockResolvedValue(undefined);
});

describe('LinkControl', () => {
  it('suggests the close control first and links it in one click, with an undo', async () => {
    show(<LinkControl riskId="r1" about="Perte des sauvegardes" />);
    const group = await screen.findByRole('group', { name: 'Proches de ce risque' });
    const rows = group.querySelectorAll('button');
    expect(rows).toHaveLength(1);
    fireEvent.click(rows[0]);

    await waitFor(() =>
      expect(api.createMapping).toHaveBeenCalledWith('r1', {
        framework_id: 'iso',
        control_id: 'c2',
      }),
    );
    await waitFor(() => expect(toast.success).toHaveBeenCalled());
    const [message, options] = toast.success.mock.calls[0];
    expect(message).toBe('ISO 27001 · A.8.13 rattaché');
    options.action.onClick();
    await waitFor(() => expect(api.deleteMapping).toHaveBeenCalledWith('r1', 'm1'));
  });

  it('finds a control by code and does not offer it twice', async () => {
    api.listMappings.mockResolvedValue([{ id: 'm0', framework_id: 'iso', control_id: 'c1' }]);
    show(<LinkControl riskId="r1" about="" />);
    await userEvent.type(await screen.findByRole('searchbox'), 'a.5');
    const row = screen.getByRole('button', { name: /A\.5\.1/ });
    await waitFor(() => expect(row).toHaveAttribute('aria-disabled', 'true'));
    fireEvent.click(row);
    expect(api.createMapping).not.toHaveBeenCalled();
  });

  it('says so when nothing matches, and when the link is refused', async () => {
    api.createMapping.mockRejectedValue(new Error('boom'));
    show(<LinkControl riskId="r1" about="" />);
    const box = await screen.findByRole('searchbox');
    await userEvent.type(box, 'zzz');
    expect(screen.getByText('Aucun contrôle ne correspond à « zzz ».')).toBeInTheDocument();
    await userEvent.clear(box);
    fireEvent.click(screen.getByRole('button', { name: /A\.8\.13/ }));
    await waitFor(() =>
      expect(toast.error).toHaveBeenCalledWith('ISO 27001 · A.8.13 n’a pas pu être rattaché'),
    );
  });

  it('offers the import when no framework is there', async () => {
    api.listImportedFrameworks.mockResolvedValue([]);
    show(<LinkControl riskId="r1" about="" />);
    expect(await screen.findByText('Aucun référentiel importé')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Importer un référentiel' })).toBeInTheDocument();
  });

  it('offers a retry when the controls cannot be read', async () => {
    api.listFrameworkControls.mockRejectedValueOnce(new Error('boom'));
    show(<LinkControl riskId="r1" about="" />);
    fireEvent.click(await screen.findByRole('button', { name: 'Réessayer' }));
    expect(await screen.findByRole('searchbox')).toBeInTheDocument();
  });

  it('walks the rows with the arrows', async () => {
    show(<LinkControl riskId="r1" about="" />);
    const box = await screen.findByRole('searchbox');
    box.focus();
    await userEvent.keyboard('{ArrowDown}');
    expect(screen.getByRole('button', { name: /A\.5\.1/ })).toHaveFocus();
    await userEvent.keyboard('{ArrowUp}');
    expect(box).toHaveFocus();
  });
});

describe('ComplianceMappingField', () => {
  it('keeps the pick in the form, and Enter in the search does not submit it', async () => {
    const onChange = vi.fn();
    const onSubmit = vi.fn((e: React.FormEvent) => e.preventDefault());
    show(
      <form onSubmit={onSubmit}>
        <ComplianceMappingField value={[]} onChange={onChange} about="" />
        <button type="submit">ok</button>
      </form>,
    );
    await userEvent.type(await screen.findByRole('searchbox'), 'sauv{Enter}');
    expect(onSubmit).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole('button', { name: /A\.8\.13/ }));
    expect(onChange).toHaveBeenCalledWith([
      { framework_id: 'iso', control_id: 'c2', label: 'ISO 27001 · A.8.13' },
    ]);
    expect(api.createMapping).not.toHaveBeenCalled();
  });
});
