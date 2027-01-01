// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

/** @vitest-environment jsdom */
// What every form that keeps a draft relies on (#2036).
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { useEffect, useState } from 'react';
import { z } from 'zod';
import { useAuthStore } from '../../../hooks/useAuthStore';
import { clearSessionScope } from '../../../lib/sessionScope';

const toast = vi.hoisted(() => ({ success: vi.fn(), error: vi.fn(), info: vi.fn() }));
vi.mock('sonner', () => ({ toast }));

import { useFormDraft } from '../useFormDraft';
import { DraftOffer } from '../DraftOffer';

const user = (id: string, tenant_id: string) => ({
  id,
  tenant_id,
  email: 'a@b.c',
  username: 'a',
  full_name: 'A',
  role: 'user',
});
function signIn(id: string, tenant: string) {
  useAuthStore.setState({ user: user(id, tenant) });
  localStorage.setItem('auth_user', JSON.stringify(user(id, tenant)));
}

const schema = z.object({ text: z.string() });
let clear: () => void = () => undefined;
function Form({ name = 'f', saving = false }: { name?: string; saving?: boolean }) {
  const [text, setText] = useState('');
  const draft = useFormDraft({
    form: name,
    schema,
    content: { text },
    dirty: text !== '',
    saving,
    keptMessage: 'kept',
    restore: (kept) => setText(kept.text),
  });
  useEffect(() => {
    clear = draft.clear;
  });
  return (
    <>
      <DraftOffer draft={draft} name={draft.offered?.text ?? ''} testId="d" />
      <input aria-label="text" value={text} onChange={(e) => setText(e.target.value)} />
    </>
  );
}
const input = () => screen.getByLabelText<HTMLInputElement>('text');
const type = (value: string) => fireEvent.change(input(), { target: { value } });
const offer = () => screen.queryByTestId('d');

describe('useFormDraft', () => {
  beforeEach(() => {
    localStorage.clear();
    signIn('u1', 't1');
    vi.clearAllMocks();
  });

  it('says the work is kept when the form goes away, and offers it back', () => {
    const view = render(<Form />);
    type('half');
    view.unmount();
    expect(toast.info).toHaveBeenCalledExactlyOnceWith('kept');
    render(<Form />);
    expect(offer()).toHaveTextContent('half');
    fireEvent.click(screen.getByTestId('d-resume'));
    expect(input().value).toBe('half');
    expect(offer()).toBeNull();
  });

  it('is written while typing, not on leaving, over an unreadable store too', () => {
    localStorage.setItem('openrisk.draft.f.t1.u1', '{broken');
    render(<Form />);
    type('half');
    expect(localStorage.getItem('openrisk.draft.f.t1.u1')).toContain('half');
  });

  it('keeps nothing and says nothing for an untouched or emptied form', () => {
    const view = render(<Form />);
    type('x');
    type('');
    view.unmount();
    expect(toast.info).not.toHaveBeenCalled();
    render(<Form />);
    expect(offer()).toBeNull();
  });

  it('leaves no draft when the save succeeds after the person left', () => {
    const view = render(<Form />);
    type('sent');
    view.rerender(<Form saving />);
    view.unmount();
    expect(toast.info).not.toHaveBeenCalled();
    clear();
    render(<Form />);
    expect(offer()).toBeNull();
  });

  it('still has the work when that save is refused', () => {
    const view = render(<Form />);
    type('sent');
    view.rerender(<Form saving />);
    view.unmount();
    render(<Form />);
    expect(offer()).toHaveTextContent('sent');
  });

  it('never offers the draft of one form in another', () => {
    render(<Form name="one" />);
    type('of one');
    cleanup();
    render(<Form name="two" />);
    expect(offer()).toBeNull();
  });

  it('does not lose the draft another tab wrote meanwhile', () => {
    render(
      <>
        <div data-testid="tab-1">
          <Form />
        </div>
        <div data-testid="tab-2">
          <Form />
        </div>
      </>,
    );
    const [one, two] = screen.getAllByLabelText('text');
    fireEvent.change(one!, { target: { value: 'from one' } });
    fireEvent.change(two!, { target: { value: 'from two' } });
    fireEvent.change(one!, { target: { value: 'from one again' } });
    cleanup();
    render(<Form />);
    fireEvent.click(screen.getByTestId('d-delete'));
    expect(offer()).not.toBeNull();
    fireEvent.click(screen.getByTestId('d-delete'));
    expect(offer()).toBeNull();
  });

  it('reads and deletes a draft stored before drafts had an id', () => {
    const old = [{ savedAt: '2026-12-31T10:00:00Z', text: 'old one' }];
    localStorage.setItem('openrisk.draft.f.t1.u1', JSON.stringify(old));
    render(<Form />);
    expect(offer()).toHaveTextContent('old one');
    fireEvent.click(screen.getByTestId('d-delete'));
    expect(localStorage.getItem('openrisk.draft.f.t1.u1')).toBeNull();
  });

  it('never writes the work of one organization under the next one', () => {
    const view = render(<Form />);
    type('secret of t1');
    clearSessionScope();
    signIn('u1', 't2');
    type('secret of t1, more');
    view.unmount();
    expect(JSON.stringify({ ...localStorage })).not.toContain('secret');
    expect(Object.keys(localStorage).filter((k) => k.includes('draft'))).toEqual([]);
    expect(toast.info).not.toHaveBeenCalled();
    expect(toast.error).not.toHaveBeenCalled();
  });

  it('says the work is lost when the browser refuses to store it', () => {
    const view = render(<Form />);
    const spy = vi.spyOn(window.localStorage, 'setItem').mockImplementation(() => {
      throw new Error('quota');
    });
    type('half');
    view.unmount();
    spy.mockRestore();
    expect(toast.info).not.toHaveBeenCalled();
    expect(toast.error).toHaveBeenCalledOnce();
  });
});
