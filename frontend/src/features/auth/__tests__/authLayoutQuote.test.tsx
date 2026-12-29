// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1868: the sign-in quote must not change while the person is typing, and its
// attribution follows the UI language.

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, fireEvent, render, screen } from '@testing-library/react';

import { useUIStore } from '../../../store/uiStore';
import { AuthLayout } from '../AuthLayout';

function quoteText(): string {
  return document.querySelector('blockquote')?.textContent ?? '';
}

describe('AuthLayout quote', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });
  afterEach(() => {
    vi.useRealTimers();
    useUIStore.setState({ lang: 'fr' });
  });

  it('rotates while idle', () => {
    render(
      <AuthLayout>
        <input aria-label="email" />
      </AuthLayout>,
    );
    const first = quoteText();
    act(() => {
      vi.advanceTimersByTime(8400);
    });
    expect(quoteText()).not.toBe(first);
  });

  it('stops rotating once the user types in the form', () => {
    render(
      <AuthLayout>
        <input aria-label="email" />
      </AuthLayout>,
    );
    const first = quoteText();
    fireEvent.keyDown(screen.getByLabelText('email'), { key: 'a' });
    act(() => {
      vi.advanceTimersByTime(8000 * 5);
    });
    expect(quoteText()).toBe(first);
  });

  it('shows the English attribution on the English screen', () => {
    useUIStore.setState({ lang: 'en' });
    // Walk the rotation until the Linus quote is up.
    render(
      <AuthLayout>
        <input aria-label="email" />
      </AuthLayout>,
    );
    for (let i = 0; i < 20 && !/Raymond/.test(document.body.textContent ?? ''); i++) {
      act(() => {
        vi.advanceTimersByTime(8400);
      });
    }
    expect(document.querySelector('figcaption')?.textContent).toContain('Linus’s law');
    expect(document.body.textContent).not.toContain('Loi de Linus');
  });
});
