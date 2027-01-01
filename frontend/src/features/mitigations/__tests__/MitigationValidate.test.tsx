// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #2001: a mitigation is finished once somebody other than its author validates it.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useUIStore } from '../../../store/uiStore';
import type { Mitigation, MitigationValidation } from '../../../types/mitigation';
import { MitigationValidate } from '../MitigationValidate';
import { mapMitigation } from '../useMitigations';

const patch = vi.hoisted(() => vi.fn());
vi.mock('../../../lib/api', () => ({
  api: { patch, get: vi.fn().mockResolvedValue({ data: [] }) },
}));

const mount = (
  validation: MitigationValidation,
  over: Partial<Mitigation> = {},
  canUpdate = true,
) =>
  render(
    <QueryClientProvider client={new QueryClient()}>
      <MitigationValidate
        miti={mapMitigation({
          id: 'm1',
          title: 'Chiffrer',
          status: 'REVIEW',
          validation,
          ...over,
        } as Mitigation)}
        canUpdate={canUpdate}
      />
    </QueryClientProvider>,
  );

beforeEach(() => {
  patch.mockReset().mockResolvedValue({ data: {} });
  useUIStore.setState({ lang: 'fr' });
});

describe('MitigationValidate', () => {
  it('submits an unfinished plan for validation', async () => {
    mount(
      { validated: false, can_validate: false, blocker: 'not_submitted' },
      { status: 'IN_PROGRESS' },
    );
    await userEvent.click(screen.getByRole('button', { name: 'Soumettre à validation' }));
    await waitFor(() =>
      expect(patch).toHaveBeenCalledWith(
        '/mitigations/m1',
        { status: 'REVIEW' },
        { params: { locale: 'fr' } },
      ),
    );
  });

  it('lets a second person validate', async () => {
    mount({ validated: false, can_validate: true });
    await userEvent.click(screen.getByRole('button', { name: 'Valider le plan de traitement' }));
    await waitFor(() =>
      expect(patch).toHaveBeenCalledWith(
        '/mitigations/m1/validate',
        {},
        { params: { locale: 'fr' } },
      ),
    );
  });

  it('tells its author that somebody else has to, without a button', () => {
    mount({ validated: false, can_validate: false, blocker: 'is_author' });
    expect(screen.getByTestId('mitigation-waiting')).toHaveTextContent(
      'une autre personne doit le valider',
    );
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
  });

  it('offers nothing to a reader', () => {
    mount({ validated: false, can_validate: true }, {}, false);
    expect(screen.getByTestId('mitigation-waiting')).toHaveTextContent('En attente de validation');
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
  });

  it('says when it was validated', () => {
    mount(
      { validated: true, can_validate: false, blocker: 'already_validated' },
      { status: 'DONE', approved_at: '2027-01-01T10:00:00Z' },
    );
    expect(screen.getByTestId('mitigation-validated')).toHaveTextContent('Validé le 1 janv. 2027');
  });
});
