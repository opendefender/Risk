// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

/** @vitest-environment jsdom */
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { vi, describe, it, expect, beforeEach } from 'vitest';
import { CreateMitigationModal } from '../CreateMitigationModal';

const createMock = vi.hoisted(() => vi.fn());
const navigateMock = vi.hoisted(() => vi.fn());
const getMock = vi.hoisted(() => vi.fn());

vi.mock('../../../services/mitigationService', () => ({
  mitigationService: { createMitigation: createMock },
}));
vi.mock('../../../lib/api', () => ({ api: { get: getMock } }));
vi.mock('react-router', async () => ({
  ...(await vi.importActual<typeof import('react-router')>('react-router')),
  useNavigate: () => navigateMock,
}));

function setup(riskId?: string) {
  const qc = new QueryClient();
  const spy = vi.spyOn(qc, 'invalidateQueries');
  const onCreated = vi.fn();
  const onClose = vi.fn();
  render(
    <QueryClientProvider client={qc}>
      <MemoryRouter>
        <CreateMitigationModal isOpen onClose={onClose} onCreated={onCreated} riskId={riskId} />
      </MemoryRouter>
    </QueryClientProvider>,
  );
  fireEvent.change(document.querySelector('input[name="title"]') as HTMLInputElement, {
    target: { value: 'Activer le MFA' },
  });
  fireEvent.submit(document.querySelector('form') as HTMLFormElement);
  return { spy, onCreated, onClose };
}

describe('CreateMitigationModal navigation', () => {
  beforeEach(() => {
    createMock.mockReset();
    navigateMock.mockReset();
    createMock.mockResolvedValue({ id: 'm1', title: 'Activer le MFA' });
  });

  it('stays on the risk when opened from a risk, and refreshes its queries', async () => {
    const { spy, onCreated, onClose } = setup('r1');
    await waitFor(() => expect(onCreated).toHaveBeenCalled());
    expect(onClose).toHaveBeenCalled();
    expect(navigateMock).not.toHaveBeenCalled();
    expect(createMock.mock.calls[0][0]).toMatchObject({ risk_id: 'r1' });
    const keys = spy.mock.calls.map((c) => JSON.stringify(c[0]?.queryKey));
    expect(keys).toContain(JSON.stringify(['risks', 'detail', 'r1']));
    expect(keys).toContain(JSON.stringify(['mitigations']));
    expect(screen.queryByText('Revenir au risque')).toBeNull();
  });

  // The API refuses a plan without a risk: the board used to send an empty one.
  it('asks for the risk when opened from the board, then lands on the new plan', async () => {
    getMock.mockResolvedValue({ data: { items: [{ id: 'r7', title: 'VPN obsolète' }], total: 1 } });
    setup();
    expect(
      await screen.findByText(/riskRequired|Choisissez le risque|Choose the risk/),
    ).toBeTruthy();
    expect(createMock).not.toHaveBeenCalled();

    fireEvent.click(await screen.findByRole('radio', { name: 'VPN obsolète' }));
    fireEvent.submit(document.querySelector('form') as HTMLFormElement);
    await waitFor(() => expect(createMock).toHaveBeenCalled());
    expect(createMock.mock.calls[0][0]).toMatchObject({ risk_id: 'r7' });
    await waitFor(() => expect(navigateMock).toHaveBeenCalledWith('/risks/mitigations/m1'));
  });
});
