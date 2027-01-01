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
import {
  hasAttributes,
  sameAttributes,
  missingRequiredAttributes,
  serverAttributeErrors,
} from '../createAssetErrors';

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
const host: AttributeDef = {
  key: 'hostname',
  label: "Nom d'hôte",
  label_en: 'Hostname',
  type: 'hostname',
  required: true,
};
const version: AttributeDef = { key: 'version', label: 'Version', type: 'string' };

function badRequest(message: string, errors?: object[]): AxiosError {
  const response = {
    status: 400,
    data: { error: message, errors },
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

  it('marks every field the server refused, in words of the catalogue', () => {
    const port: AttributeDef = { key: 'port', label: 'Port', type: 'integer', min: 1, max: 65535 };
    const t = (key: string, p?: Record<string, string | number>) =>
      p ? `${key} ${JSON.stringify(p)}` : key;
    const err = badRequest('invalid attributes', [
      { field: 'engine', message: 'engine is required', code: 'required' },
      { field: 'port', message: 'port must be at most 65535', code: 'invalid' },
      { field: 'unknown', message: 'x', code: 'invalid' },
    ]);
    expect(serverAttributeErrors(err, [engine, port], t)).toEqual({
      engine: 'assets.form.requiredAttribute',
      port: 'assets.form.invalid.between {"min":1,"max":65535}',
    });
  });

  it('tells an untouched bag from one with an answer in it', () => {
    expect(hasAttributes({})).toBe(false);
    expect(hasAttributes({ engine: ' ' })).toBe(false);
    expect(hasAttributes({ exposed: false })).toBe(true);
  });
});

describe('asset creation dialog', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    defs = [engine, version];
  });

  const submit = (user: ReturnType<typeof userEvent.setup>) =>
    user.click(screen.getByRole('button', { name: /ajouter un actif|create asset|add asset/i }));
  const openDetails = (user: ReturnType<typeof userEvent.setup>) =>
    user.click(screen.getByRole('button', { name: /ajouter les détails/i }));

  // #1976: name, type and criticality are enough.
  it('creates an asset without its details, and sends none', async () => {
    mutateAsync.mockResolvedValue({});
    const onClose = vi.fn();
    const user = await fillNameAndCategory(onClose);
    expect(screen.queryByLabelText(/Moteur/)).not.toBeInTheDocument();
    await submit(user);

    expect(mutateAsync).toHaveBeenCalledTimes(1);
    expect(mutateAsync.mock.calls[0][0]).toMatchObject({
      name: 'DB-01',
      type: 'Database',
      category: 'database',
    });
    expect(mutateAsync.mock.calls[0][0]).not.toHaveProperty('attributes');
    expect(onClose).toHaveBeenCalled();
  });

  it('marks every missing field at once when some details are filled', async () => {
    defs = [engine, host, version];
    const onClose = vi.fn();
    const user = await fillNameAndCategory(onClose);
    await openDetails(user);
    await user.type(screen.getByLabelText(/Version/), '16');
    await submit(user);

    expect(await screen.findByTestId('create-asset-error')).toHaveAttribute('role', 'alert');
    expect(screen.getAllByText('Champ obligatoire')).toHaveLength(2);
    expect(screen.getByLabelText(/Moteur/)).toHaveAttribute('aria-invalid', 'true');
    expect(screen.getByLabelText(/Nom d'hôte/)).toHaveAttribute('aria-invalid', 'true');
    expect(mutateAsync).not.toHaveBeenCalled();
    expect(onClose).not.toHaveBeenCalled();
    expect(screen.getByPlaceholderText('Production-DB-01')).toHaveValue('DB-01');

    // Filling one field clears its own mark only.
    await user.type(screen.getByLabelText(/Moteur/), 'postgres');
    expect(screen.getAllByText('Champ obligatoire')).toHaveLength(1);
  });

  it('marks the fields the server refuses, without its English', async () => {
    mutateAsync.mockRejectedValue(
      badRequest('invalid attributes: engine is required', [
        { field: 'engine', message: 'engine is required', code: 'required' },
      ]),
    );
    const user = await fillNameAndCategory();
    await openDetails(user);
    await user.type(screen.getByLabelText(/Moteur/), 'x');
    await submit(user);

    expect(await screen.findByText('Champ obligatoire')).toBeInTheDocument();
    expect(screen.getByTestId('create-asset-error')).toHaveTextContent(
      'Corrigez les champs signalés en rouge.',
    );
    expect(screen.queryByText(/is required/)).not.toBeInTheDocument();
  });

  it('shows any other refusal in the dialog and keeps the input', async () => {
    mutateAsync.mockRejectedValue(badRequest('asset limit reached'));
    const onClose = vi.fn();
    const user = await fillNameAndCategory(onClose);
    await submit(user);

    expect(await screen.findByTestId('create-asset-error')).toHaveTextContent(
      'asset limit reached',
    );
    expect(onClose).not.toHaveBeenCalled();
    expect(screen.getByPlaceholderText('Production-DB-01')).toHaveValue('DB-01');
  });
});

describe('sameAttributes (#833)', () => {
  it('ignores the order of the keys and the emptied fields', () => {
    expect(sameAttributes({ a: 'x', b: 1 }, { b: 1, a: 'x', c: '' })).toBe(true);
    expect(sameAttributes({ a: 'x' }, { a: 'y' })).toBe(false);
    expect(sameAttributes({ a: 'x' }, {})).toBe(false);
  });
});
