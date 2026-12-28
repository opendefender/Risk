// #1846: on a phone the page title row wraps, so a long title keeps the full
// width and its count and badge go under it instead of squeezing it to a column
// and pushing the badge off screen. jsdom has no layout, so this pins the classes
// that make it wrap; the geometry was checked in a browser at 375px.

import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';
import { PageHeader } from '../ui';

describe('PageHeader title row (#1846)', () => {
  it('wraps the title, count and badge instead of squeezing the title', () => {
    render(
      <PageHeader
        title="COBAC (CEMAC) — Contrôle interne"
        count="0/45 contrôles"
        badge={<span data-testid="badge">Version du catalogue : R-2016/04</span>}
      />,
    );

    const row = screen.getByTestId('page-title-row');
    expect(row.className).toContain('flex-wrap');
    const title = screen.getByRole('heading', { level: 1 });
    expect(title.className).toContain('min-w-0');
    expect(title.className).toContain('break-words');
    // The count never splits over two lines once it moves under the title.
    expect(screen.getByText('0/45 contrôles').className).toContain('whitespace-nowrap');
    expect(row).toContainElement(screen.getByTestId('badge'));
  });
});
