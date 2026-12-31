// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1863: a missing required attribute used to come back as a 400 the dialog
// never showed. Clicking "Ajouter" did nothing visible. The error now shows in
// the dialog, on the field when it can be named, and the input is kept.

import { describe, expect, it, vi, beforeEach } from 'vitest';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { AxiosError, AxiosHeaders, type AxiosResponse } from 'axios';

import type { AttributeDef } from '../../attackSurface/schemaTypes';
import { attributeForServerError, missingRequiredAttributes } from '../createAssetErrors';

const mutateAsync = vi.fn();
const toastSuccess = vi.fn();
let defs: AttributeDef[] = [];

vi.mock('../useAssets', () => ({
  useAssets: () => ({ createAsset: { mutateAsync: (...a: unknown[]) => mutateAsync(...a) } }),
}));
vi.mock('../../attackSurface/useAssetSchemas', () => ({
  useAssetSchemas: () => ({ defsFor: (category: string) => (category ? defs : []) }),
}));
vi.mock('../../../hooks/useToast', () => ({
  useToast: () => ({ success: toastSuccess, error: vi.fn() }),
}));

import { CreateAssetModal } from '../CreateAssetModal';

const engine: AttributeDef = {
  key: 'engine',
  label: 'Moteur',
  label_en: 'Engine',
  type: 'string',
  required: true,
};
const version: AttributeDef = { key: 'version', label: 'Version', type: 'string' };

function badRequest(message: string): AxiosError {
  const response = {
    status: 400,
    data: { error: message },
    statusText: '',
    headers: {},
    config: { headers: new AxiosHeaders() },
  } as AxiosResponse;
  return new AxiosError('request failed', '400', undefined, undefined, response);
}

async function fillNameAndCategory(onClose = vi.fn()) {
  const user = userEvent.setup();
  render(
    <QueryClientProvider client={new QueryClient()}>
      <CreateAssetModal isOpen onClose={onClose} />
    </QueryClientProvider>,
  );
  await user.type(screen.getByPlaceholderText('Production-DB-01'), 'DB-01');
  // One type field (#1868): choosing Database selects the database schema.
  await user.selectOptions(
    document.getElementById('create-asset-type') as HTMLSelectElement,
    'Database',
  );
  return user;
}

describe('createAssetErrors helpers', () => {
  it('lists required attributes left blank, as the server does', () => {
    expect(missingRequiredAttributes([engine, version], {})).toEqual(['engine']);
    expect(missingRequiredAttributes([engine], { engine: '  ' })).toEqual(['engine']);
    expect(missingRequiredAttributes([engine], { engine: 'postgres' })).toEqual([]);
    expect(missingRequiredAttributes([{ ...engine, type: 'boolean' }], { engine: false })).toEqual(
      [],
    );
  });

  it('maps a server message to the attribute it names, in either language', () => {
    expect(attributeForServerError([engine], 'Moteur is required')).toBe('engine');
    expect(attributeForServerError([engine], 'Engine is required')).toBe('engine');
    expect(attributeForServerError([engine], 'port must be at most 65535')).toBeNull();
  });
});

describe('asset creation dialog', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    defs = [engine, version];
  });

  it('names a missing required attribute in the dialog without calling the API', async () => {
    const onClose = vi.fn();
    const user = await fillNameAndCategory(onClose);
    await user.click(
      screen.getByRole('button', { name: /ajouter un actif|create asset|add asset/i }),
    );

    expect(await screen.findByTestId('create-asset-error')).toBeInTheDocument();
    expect(screen.getByText(/champ obligatoire|required field/i)).toBeInTheDocument();
    expect(mutateAsync).not.toHaveBeenCalled();
    expect(onClose).not.toHaveBeenCalled();
    expect(screen.getByPlaceholderText('Production-DB-01')).toHaveValue('DB-01');
  });

  it('shows the server 400 in the dialog and keeps the input', async () => {
    defs = [version];
    mutateAsync.mockRejectedValue(badRequest('port must be at most 65535'));
    const onClose = vi.fn();
    const user = await fillNameAndCategory(onClose);
    await user.click(
      screen.getByRole('button', { name: /ajouter un actif|create asset|add asset/i }),
    );

    const alert = await screen.findByTestId('create-asset-error');
    expect(alert).toHaveTextContent('port must be at most 65535');
    expect(alert).toHaveAttribute('role', 'alert');
    expect(onClose).not.toHaveBeenCalled();
    expect(screen.getByPlaceholderText('Production-DB-01')).toHaveValue('DB-01');
  });

  it('marks the field a server "is required" message names', async () => {
    // The client check passes (engine filled), the server still refuses on it.
    mutateAsync.mockRejectedValue(badRequest('Moteur is required'));
    const user = await fillNameAndCategory();
    await user.type(screen.getByLabelText(/Moteur/), 'x');
    await user.click(
      screen.getByRole('button', { name: /ajouter un actif|create asset|add asset/i }),
    );

    expect(await screen.findByTestId('create-asset-error')).toHaveTextContent('Moteur is required');
    expect(screen.getAllByText('Moteur is required')).toHaveLength(2);
  });
});
