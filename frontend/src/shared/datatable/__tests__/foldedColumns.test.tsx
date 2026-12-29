// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { act, render } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { foldOrder, useFoldedColumns } from '../useFoldedColumns';

const COLS = [
  { key: 'title' },
  { key: 'score' },
  { key: 'status' },
  { key: 'pinned', hideable: false },
  { key: 'owner' },
  { key: 'review' },
];

describe('foldOrder', () => {
  it('folds from the right, essential columns last, identity columns never', () => {
    expect(foldOrder(COLS, ['title', 'score', 'status'])).toEqual([
      'review',
      'owner',
      'status',
      'score',
    ]);
  });
});

describe('useFoldedColumns', () => {
  /** A box `width` wide whose content needs 100px per column shown. */
  let width = 0;
  let resize: () => void = () => {};
  const ORDER = ['review', 'owner', 'status'];

  beforeEach(() => {
    vi.stubGlobal(
      'ResizeObserver',
      class {
        constructor(cb: () => void) {
          resize = cb;
        }
        observe() {}
        disconnect() {}
      },
    );
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockImplementation(() => width);
    vi.spyOn(HTMLElement.prototype, 'scrollWidth', 'get').mockImplementation(() => {
      const { textContent } = document.querySelector('[data-testid=box]')!;
      return Math.max(width, (4 - textContent.split(',').filter(Boolean).length) * 100);
    });
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  function Probe({ enabled = true }: { enabled?: boolean }) {
    const { boxRef, folded } = useFoldedColumns(ORDER, 'rows', enabled);
    return (
      <div ref={boxRef} data-testid="box">
        {folded.join()}
      </div>
    );
  }

  it('folds until the table fits, and unfolds when the room comes back', () => {
    width = 250;
    const { getByTestId } = render(<Probe />);
    expect(getByTestId('box').textContent).toBe('review,owner');
    width = 900;
    act(() => resize());
    expect(getByTestId('box').textContent).toBe('');
  });

  it('folds nothing when every column was asked for', () => {
    width = 250;
    const { getByTestId } = render(<Probe enabled={false} />);
    expect(getByTestId('box').textContent).toBe('');
  });
});
