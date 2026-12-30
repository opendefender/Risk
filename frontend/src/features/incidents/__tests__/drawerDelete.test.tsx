// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1948: the drawer deletes the way the list does, and only for who may delete.

import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { useUIStore } from '../../../store/uiStore';
import type { Incident } from '../incidentService';

const del = vi.hoisted(() => vi.fn());
vi.mock('../../../lib/api', () => ({
  api: { get: () => Promise.resolve({ data: {} }), delete: del },
}));

import { IncidentDrawer } from '../IncidentDrawer';

const incident = {
  id: 7,
  title: 'Panne',
  severity: 'high',
  status: 'open',
  incident_type: 'other',
  created_at: '2026-12-30T08:00:00Z',
  updated_at: '2026-12-30T08:00:00Z',
} as unknown as Incident;

function show(onDelete?: () => void) {
  useUIStore.setState({ lang: 'fr' });
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <MemoryRouter>
        <IncidentDrawer incident={incident} canWrite onDelete={onDelete} onClose={vi.fn()} />
      </MemoryRouter>
    </QueryClientProvider>,
  );
}

describe('deleting from the incident drawer', () => {
  it('hands over to the list, which can undo, and sends nothing itself', () => {
    const onDelete = vi.fn();
    show(onDelete);
    fireEvent.click(screen.getByTitle('Supprimer'));
    expect(onDelete).toHaveBeenCalledTimes(1);
    expect(del).not.toHaveBeenCalled();
  });

  it('offers no delete without the right to', () => {
    show();
    expect(screen.queryByTitle('Supprimer')).toBeNull();
  });
});
