// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1965: cancelling a mitigation takes a reason.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useUIStore } from '../../../store/uiStore';
import type { Mitigation } from '../../../types/mitigation';
import { MitigationCancel } from '../MitigationCancel';
import { mapMitigation } from '../useMitigations';

const patch = vi.hoisted(() => vi.fn());
vi.mock('../../../lib/api', () => ({ api: { patch } }));

const miti = (over: Partial<Mitigation>) =>
  mapMitigation({ id: 'm1', title: 'Chiffrer', status: 'IN_PROGRESS', ...over } as Mitigation);

const mount = (m: ReturnType<typeof miti>, canUpdate = true) =>
  render(
    <QueryClientProvider client={new QueryClient()}>
      <MitigationCancel miti={m} canUpdate={canUpdate} />
    </QueryClientProvider>,
  );

beforeEach(() => {
  patch.mockReset().mockResolvedValue({ data: {} });
  useUIStore.setState({ lang: 'fr' });
});

describe('MitigationCancel', () => {
  it('asks for a reason before cancelling', async () => {
    mount(miti({}));
    await userEvent.click(screen.getByRole('button', { name: 'Annuler le plan de traitement' }));
    await userEvent.click(screen.getByRole('button', { name: 'Confirmer l’annulation' }));
    expect(await screen.findByText('Indiquez le motif d’annulation.')).toBeInTheDocument();
    expect(patch).not.toHaveBeenCalled();

    await userEvent.type(screen.getByLabelText(/Motif d’annulation/), 'Actif retiré');
    await userEvent.click(screen.getByRole('button', { name: 'Confirmer l’annulation' }));
    await waitFor(() =>
      expect(patch).toHaveBeenCalledWith(
        '/mitigations/m1',
        { status: 'CANCELLED', cancel_reason: 'Actif retiré' },
        { params: { locale: 'fr' } },
      ),
    );
  });

  it('shows the reason of a cancelled plan', () => {
    mount(miti({ status: 'CANCELLED', cancel_reason: 'Actif retiré' }));
    expect(screen.getByTestId('mitigation-cancelled')).toHaveTextContent('Annulé · Actif retiré');
  });

  it('asks for the reason a plan cancelled earlier never got', () => {
    mount(miti({ status: 'CANCELLED' }));
    expect(screen.getByRole('button', { name: 'Enregistrer le motif' })).toBeInTheDocument();
  });

  it('offers nothing to a reader', () => {
    mount(miti({}), false);
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
  });
});
