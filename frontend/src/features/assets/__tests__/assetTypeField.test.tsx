// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

// #1868 criteria 14 and 15: the asset form asks for the type once, and enum
// values are shown with their accents while the stored value stays the key.

import { describe, it, expect, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { CreateAssetModal } from '../CreateAssetModal';
import { AttributeForm } from '../../attackSurface/AttributeForm';
import type { AttributeDef } from '../../attackSurface/schemaTypes';

vi.mock('../useAssets', () => ({
  useAssets: () => ({ createAsset: { mutateAsync: vi.fn() } }),
}));
vi.mock('../../attackSurface/useAssetSchemas', () => ({
  useAssetSchemas: () => ({ defsFor: () => [] }),
}));

describe('CreateAssetModal — one type field', () => {
  it('has a type select and no second "typed category" select', () => {
    render(
      <QueryClientProvider client={new QueryClient()}>
        <CreateAssetModal isOpen onClose={() => undefined} />
      </QueryClientProvider>,
    );
    expect(document.getElementById('create-asset-type')).not.toBeNull();
    expect(document.getElementById('create-asset-category')).toBeNull();
    expect(screen.queryByText(/catégorie typée/i)).not.toBeInTheDocument();
  });
});

describe('AttributeForm — enum labels', () => {
  const def: AttributeDef = {
    key: 'environment',
    label: 'Environnement',
    type: 'enum',
    enum: ['developpement', 'inconnu-tenant'],
    enum_labels: { developpement: { fr: 'Développement', en: 'Development' } },
  };

  it('shows the accented label and keeps the stored key as the option value', () => {
    render(<AttributeForm defs={[def]} values={{}} onChange={() => undefined} />);
    const opt = screen.getByRole('option', { name: 'Développement' }) as HTMLOptionElement;
    expect(opt.value).toBe('developpement');
    // A value the server has no label for falls back to its key.
    expect(screen.getByRole('option', { name: 'inconnu-tenant' })).toBeInTheDocument();
  });
});
