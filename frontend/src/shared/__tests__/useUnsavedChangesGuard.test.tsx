// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

/** @vitest-environment jsdom */
import { useState } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { BrowserRouter, Link, Route, Routes, useNavigate } from 'react-router';
import { Modal } from '../ds';
import { NavigationGuard } from '../NavigationGuard';
import { useUnsavedChangesGuard } from '../useUnsavedChangesGuard';

const KEEP = 'Continuer la saisie';
const DISCARD = 'Abandonner la saisie';
const SAVE = 'Enregistrer et quitter';

/** A page form, as the questionnaire editor: one field, a link out, a save. */
function PageForm({ onSave }: { onSave?: () => Promise<boolean> }) {
  const [name, setName] = useState('départ');
  const navigate = useNavigate();
  const guard = useUnsavedChangesGuard(name !== 'départ', { onSave });
  return (
    <>
      <input aria-label="Nom" value={name} onChange={(e) => setName(e.target.value)} />
      <Link to="/ailleurs">Ailleurs</Link>
      <Link to="/?onglet=2">Autre onglet</Link>
      <button
        type="button"
        onClick={() => {
          guard.disarm();
          navigate('/ailleurs');
        }}
      >
        Enregistrer
      </button>
      {guard.dialog}
    </>
  );
}

function renderPage(onSave?: () => Promise<boolean>) {
  window.history.pushState(null, '', '/');
  render(
    <BrowserRouter>
      <NavigationGuard>
        <Routes>
          <Route path="/" element={<PageForm onSave={onSave} />} />
          <Route path="/ailleurs" element={<Link to="/">Retour</Link>} />
        </Routes>
      </NavigationGuard>
    </BrowserRouter>,
  );
}

const type = (value: string) =>
  fireEvent.change(screen.getByLabelText('Nom'), { target: { value } });
const go = (name: string) => userEvent.click(screen.getByRole('link', { name }));
const prompt = () => screen.queryByRole('alertdialog');

describe('useUnsavedChangesGuard, on a page', () => {
  it('TestUnsavedGuard_Success: saving leaves without a question', async () => {
    renderPage();
    type('modifié');
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await screen.findByText('Retour');
    expect(prompt()).not.toBeInTheDocument();
  });

  it('TestUnsavedGuard_Blocks: leaving asks, and keeping the edit stays', async () => {
    renderPage();
    type('modifié');
    await go('Ailleurs');
    await waitFor(() => expect(screen.getByRole('button', { name: KEEP })).toHaveFocus());
    await userEvent.click(screen.getByRole('button', { name: KEEP }));
    await waitFor(() => expect(prompt()).not.toBeInTheDocument());
    expect(window.location.pathname).toBe('/');
    expect(screen.getByLabelText('Nom')).toHaveValue('modifié');
    // The guard is still there the next time.
    await go('Autre onglet');
    expect(await screen.findByRole('alertdialog')).toBeInTheDocument();
  });

  it('asks on the browser back button too, and goes back only if told to', async () => {
    renderPage();
    await go('Ailleurs');
    await go('Retour');
    type('modifié');
    act(() => window.history.back());
    await userEvent.click(await screen.findByRole('button', { name: KEEP }));
    await waitFor(() => expect(prompt()).not.toBeInTheDocument());
    expect(window.location.pathname).toBe('/');
    expect(screen.getByLabelText('Nom')).toHaveValue('modifié');

    act(() => window.history.back());
    await userEvent.click(await screen.findByRole('button', { name: DISCARD }));
    await screen.findByText('Retour');
    expect(window.location.pathname).toBe('/ailleurs');
  });

  it('TestUnsavedGuard_Discard: discarding leaves, and the next visit is clean', async () => {
    renderPage();
    type('modifié');
    await go('Ailleurs');
    await userEvent.click(await screen.findByRole('button', { name: DISCARD }));
    await userEvent.click(await screen.findByText('Retour'));
    expect(screen.getByLabelText('Nom')).toHaveValue('départ');
    await go('Ailleurs');
    await screen.findByText('Retour');
  });

  it('TestUnsavedGuard_Pristine: no question when nothing changed, or when it was put back', async () => {
    renderPage();
    type('modifié');
    type('départ');
    await go('Ailleurs');
    await screen.findByText('Retour');
    expect(prompt()).not.toBeInTheDocument();
  });

  it('saves, then leaves', async () => {
    const onSave = vi.fn(() => Promise.resolve(true));
    renderPage(onSave);
    type('modifié');
    await go('Ailleurs');
    await userEvent.click(await screen.findByRole('button', { name: SAVE }));
    await screen.findByText('Retour');
    expect(onSave).toHaveBeenCalledTimes(1);
  });

  it('stays on the form when saving fails', async () => {
    renderPage(() => Promise.resolve(false));
    type('modifié');
    await go('Ailleurs');
    await userEvent.click(await screen.findByRole('button', { name: SAVE }));
    await waitFor(() => expect(prompt()).not.toBeInTheDocument());
    expect(window.location.pathname).toBe('/');
    expect(screen.getByLabelText('Nom')).toHaveValue('modifié');
  });

  it('can still be kept while the save gets no answer', async () => {
    let answer: (saved: boolean) => void = () => {};
    renderPage(() => new Promise((resolve) => (answer = resolve)));
    type('modifié');
    await go('Ailleurs');
    await userEvent.click(await screen.findByRole('button', { name: SAVE }));
    await userEvent.click(screen.getByRole('button', { name: KEEP }));
    await waitFor(() => expect(prompt()).not.toBeInTheDocument());
    await act(async () => answer(true));
    expect(window.location.pathname).toBe('/');
    expect(screen.getByLabelText('Nom')).toHaveValue('modifié');
  });

  it('lets the browser ask on closing the tab, only while something is unsaved', () => {
    renderPage();
    const unload = () => {
      const e = new Event('beforeunload', { cancelable: true });
      window.dispatchEvent(e);
      return e.defaultPrevented;
    };
    expect(unload()).toBe(false);
    type('modifié');
    expect(unload()).toBe(true);
    type('départ');
    expect(unload()).toBe(false);
  });
});

describe('useUnsavedChangesGuard, in a window', () => {
  function Host({ onClose }: { onClose: () => void }) {
    const [name, setName] = useState('');
    const guard = useUnsavedChangesGuard(name !== '');
    return (
      <>
        <Modal open onClose={() => guard.leave(onClose)} title="Fenêtre">
          <input aria-label="Nom" value={name} onChange={(e) => setName(e.target.value)} />
        </Modal>
        {guard.dialog}
      </>
    );
  }

  it('a page change that keeps the page still closes the window', async () => {
    window.history.pushState(null, '', '/');
    const onClose = vi.fn();
    function Form() {
      const guard = useUnsavedChangesGuard(true, { close: onClose });
      return (
        <>
          <Link to="/?focus=1">Panneau</Link>
          {guard.dialog}
        </>
      );
    }
    render(
      <BrowserRouter>
        <NavigationGuard>
          <Form />
        </NavigationGuard>
      </BrowserRouter>,
    );
    await go('Panneau');
    expect(onClose).not.toHaveBeenCalled();
    await userEvent.click(await screen.findByRole('button', { name: DISCARD }));
    expect(onClose).toHaveBeenCalledTimes(1);
    expect(window.location.search).toBe('?focus=1');
  });

  it('Escape closes a pristine window at once', async () => {
    const onClose = vi.fn();
    render(<Host onClose={onClose} />);
    await userEvent.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalled();
  });

  it('Escape asks; Escape again returns to the field', async () => {
    const onClose = vi.fn();
    render(<Host onClose={onClose} />);
    const field = screen.getByLabelText('Nom');
    await userEvent.type(field, 'abc');
    await userEvent.keyboard('{Escape}');
    await waitFor(() => expect(screen.getByRole('button', { name: KEEP })).toHaveFocus());
    await userEvent.keyboard('{Escape}');
    await waitFor(() => expect(field).toHaveFocus());
    expect(onClose).not.toHaveBeenCalled();
    await userEvent.keyboard('{Escape}');
    await userEvent.click(await screen.findByRole('button', { name: DISCARD }));
    expect(onClose).toHaveBeenCalledTimes(1);
  });
});
