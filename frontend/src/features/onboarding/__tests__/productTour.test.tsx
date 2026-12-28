// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The guided tour (#1844).
//
// The defect: the tour opened at 2/3 (the first render read "not measured yet"
// as "anchor missing" and skipped step 1), it stayed over the page content when
// the user clicked elsewhere or changed page, and it was only marked seen once
// closed, so it came back.

import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import { act, fireEvent, render, screen } from '@testing-library/react';
import { Link, MemoryRouter } from 'react-router';
import { StrictMode } from 'react';

import { ProductTour } from '../ProductTour';
import { useUIStore } from '../../../store/uiStore';

const SEEN_KEY = 'openrisk_tour_seen_v1';

function Shell({ anchors = ['new-risk', 'search', 'nav-compliance'] }: { anchors?: string[] }) {
  return (
    <StrictMode>
      <MemoryRouter initialEntries={['/']}>
        <Link to="/risks">risks</Link>
        {anchors.map((a) => (
          <button key={a} type="button" data-tour={a}>
            {a}
          </button>
        ))}
        <p data-testid="page-content">page</p>
        <ProductTour />
      </MemoryRouter>
    </StrictMode>
  );
}

async function startFirstRun() {
  await act(async () => {
    vi.advanceTimersByTime(1000);
  });
  // Let the skip-forward microtasks and the layout measurement settle.
  await act(async () => {
    await Promise.resolve();
  });
}

describe('ProductTour (#1844)', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    localStorage.clear();
    useUIStore.setState({ lang: 'fr' });
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('opens on step 1/3 when the first anchor exists', async () => {
    render(<Shell />);
    await startFirstRun();
    expect(screen.getByTestId('product-tour')).toBeInTheDocument();
    expect(screen.getByRole('dialog', { name: 'Commencez ici' })).toBeInTheDocument();
    expect(screen.getByText('1/3')).toBeInTheDocument();
  });

  it('still skips a step whose anchor is really absent', async () => {
    render(<Shell anchors={['search', 'nav-compliance']} />);
    await startFirstRun();
    await act(async () => {
      await Promise.resolve();
    });
    expect(screen.getByRole('dialog', { name: 'Tout retrouver' })).toBeInTheDocument();
    expect(screen.getByText('2/3')).toBeInTheDocument();
  });

  it('"Passer" ends the whole tour and it does not come back after a remount', async () => {
    const { unmount } = render(<Shell />);
    await startFirstRun();
    fireEvent.click(screen.getByTestId('tour-skip'));
    expect(screen.queryByTestId('product-tour')).not.toBeInTheDocument();
    expect(localStorage.getItem(SEEN_KEY)).toBe('1');

    unmount();
    render(<Shell />);
    await startFirstRun();
    expect(screen.queryByTestId('product-tour')).not.toBeInTheDocument();
  });

  it('a press outside the card closes the tour', async () => {
    render(<Shell />);
    await startFirstRun();
    fireEvent.pointerDown(screen.getByTestId('page-content'));
    expect(screen.queryByTestId('product-tour')).not.toBeInTheDocument();
  });

  it('a press inside the card does not close it, and Next advances', async () => {
    render(<Shell />);
    await startFirstRun();
    const next = screen.getByTestId('tour-next');
    fireEvent.pointerDown(next);
    fireEvent.click(next);
    await act(async () => {
      await Promise.resolve();
    });
    expect(screen.getByRole('dialog', { name: 'Tout retrouver' })).toBeInTheDocument();
    expect(screen.getByText('2/3')).toBeInTheDocument();
  });

  it('a route change closes the tour', async () => {
    render(<Shell />);
    await startFirstRun();
    expect(screen.getByTestId('product-tour')).toBeInTheDocument();
    // A click, not a pointer press: this isolates the route change from the
    // outside-press dismissal.
    fireEvent.click(screen.getByRole('link', { name: 'risks' }));
    expect(screen.queryByTestId('product-tour')).not.toBeInTheDocument();
  });

  it('is marked seen as soon as it is shown', async () => {
    render(<Shell />);
    await startFirstRun();
    expect(screen.getByTestId('product-tour')).toBeInTheDocument();
    expect(localStorage.getItem(SEEN_KEY)).toBe('1');
  });

  it('replay from the Help menu starts at 1/3 even once seen', async () => {
    localStorage.setItem(SEEN_KEY, '1');
    render(<Shell />);
    await startFirstRun();
    expect(screen.queryByTestId('product-tour')).not.toBeInTheDocument();

    await act(async () => {
      window.dispatchEvent(new CustomEvent('openrisk:tour'));
    });
    await act(async () => {
      await Promise.resolve();
    });
    expect(screen.getByRole('dialog', { name: 'Commencez ici' })).toBeInTheDocument();
    expect(screen.getByText('1/3')).toBeInTheDocument();
  });

  it('a replay after a skipped first step starts at 1/3 once the anchor exists', async () => {
    const { rerender } = render(<Shell anchors={['search', 'nav-compliance']} />);
    await startFirstRun();
    await act(async () => {
      await Promise.resolve();
    });
    expect(screen.getByText('2/3')).toBeInTheDocument();
    fireEvent.click(screen.getByTestId('tour-skip'));

    rerender(<Shell />);
    await act(async () => {
      window.dispatchEvent(new CustomEvent('openrisk:tour'));
    });
    await act(async () => {
      await Promise.resolve();
    });
    expect(screen.getByRole('dialog', { name: 'Commencez ici' })).toBeInTheDocument();
    expect(screen.getByText('1/3')).toBeInTheDocument();
  });
});
