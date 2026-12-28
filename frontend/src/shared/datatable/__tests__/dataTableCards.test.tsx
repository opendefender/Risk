// #1846: below 640px a DataTable that names its card columns shows each row as a
// card, so the columns that matter are on screen without a horizontal scroll.
// The breakpoint is matchMedia's answer, stubbed here; the geometry itself was
// checked in a browser at 375px (see the issue).

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, within } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { DataTable } from '../DataTable';
import { useTableState } from '../useTableState';
import type { Column } from '../types';

vi.mock('../../../services/savedViewService', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../../../services/savedViewService')>();
  return {
    ...actual,
    migrateLegacyViews: vi.fn(async () => 0),
    savedViewService: {
      list: vi.fn(async () => []),
      create: vi.fn(),
      update: vi.fn(async () => undefined),
      remove: vi.fn(async () => undefined),
    },
  };
});

interface Row {
  id: string;
  name: string;
  score: number;
  status: string;
  owner: string;
}

const ROWS: Row[] = [
  { id: 'a', name: 'Alpha', score: 9, status: 'Ouvert', owner: 'Awa' },
  { id: 'b', name: 'Bravo', score: 3, status: 'Clos', owner: 'Ben' },
];

const columns = (hideStatus = false): Column<Row>[] => [
  { key: 'name', header: 'Risque', hideable: false, render: (r) => <span>{r.name}</span> },
  { key: 'score', header: 'Score', render: (r) => <span>{r.score}</span> },
  {
    key: 'status',
    header: 'Statut',
    defaultHidden: hideStatus,
    render: (r) => <span>{r.status}</span>,
  },
  { key: 'owner', header: 'Propriétaire', render: (r) => <span>{r.owner}</span> },
];

function Harness({
  cardColumns,
  hideStatus,
  onRowClick,
}: {
  cardColumns?: string[];
  hideStatus?: boolean;
  onRowClick?: (r: Row) => void;
}) {
  const api = useTableState({ defaultPageSize: 25 });
  return (
    <DataTable
      id="cards"
      ariaLabel="Registre"
      rows={ROWS}
      columns={columns(hideStatus)}
      rowKey={(r) => r.id}
      api={api}
      mode="client"
      selectable
      onRowClick={onRowClick}
      cardColumns={cardColumns}
    />
  );
}

const renderAt = (narrow: boolean, props: Parameters<typeof Harness>[0] = {}) => {
  vi.stubGlobal(
    'matchMedia',
    vi.fn((query: string) => ({
      matches: narrow && query.includes('max-width'),
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    })),
  );
  return render(
    <MemoryRouter>
      <Harness {...props} />
    </MemoryRouter>,
  );
};

beforeEach(() => window.localStorage.clear());
afterEach(() => vi.unstubAllGlobals());

describe('DataTable card layout (#1846)', () => {
  it('shows each row as a card with the named columns on a narrow screen', () => {
    renderAt(true, { cardColumns: ['name', 'score', 'status'] });

    expect(screen.queryByRole('table')).toBeNull();
    const cards = screen.getAllByTestId('table-card');
    expect(cards).toHaveLength(2);
    const first = within(cards[0]);
    expect(first.getByText('Alpha')).toBeInTheDocument();
    // The values the register is read for, each under its column's name.
    expect(first.getByText('Score')).toBeInTheDocument();
    expect(first.getByText('9')).toBeInTheDocument();
    expect(first.getByText('Statut')).toBeInTheDocument();
    expect(first.getByText('Ouvert')).toBeInTheDocument();
    // A column not named for the card stays off it.
    expect(first.queryByText('Awa')).toBeNull();
    // Selection still works from a card.
    expect(first.getByTestId('row-select-a')).toBeInTheDocument();
  });

  it('opens a card on tap and on Enter, as a row does', () => {
    const onRowClick = vi.fn();
    renderAt(true, { cardColumns: ['name', 'score'], onRowClick });

    const card = within(screen.getAllByTestId('table-card')[1]);
    fireEvent.click(card.getByRole('button', { name: /Bravo/ }));
    fireEvent.keyDown(card.getByRole('button', { name: /Bravo/ }), { key: 'Enter' });

    expect(onRowClick).toHaveBeenCalledTimes(2);
    expect(onRowClick).toHaveBeenLastCalledWith(ROWS[1]);
  });

  it('keeps a column the user hid off the card', () => {
    renderAt(true, { cardColumns: ['name', 'score', 'status'], hideStatus: true });

    const first = within(screen.getAllByTestId('table-card')[0]);
    expect(first.queryByText('Statut')).toBeNull();
    expect(first.queryByText('Ouvert')).toBeNull();
    expect(first.getByText('9')).toBeInTheDocument();
  });

  it('keeps the table on a wide screen', () => {
    renderAt(false, { cardColumns: ['name', 'score'] });

    expect(screen.getByRole('table', { name: 'Registre' })).toBeInTheDocument();
    expect(screen.queryByTestId('table-card')).toBeNull();
  });

  it('keeps the table on a narrow screen when the caller named no card columns', () => {
    renderAt(true);

    expect(screen.getByRole('table', { name: 'Registre' })).toBeInTheDocument();
    expect(screen.queryByTestId('table-cards')).toBeNull();
  });
});
