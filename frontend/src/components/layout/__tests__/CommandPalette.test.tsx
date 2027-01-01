// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

/** @vitest-environment jsdom */
// ⌘K finds a page however it is typed, and a search that finds nothing can
// become a risk (#1966, criteria 4 and 5).
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { useUIStore } from '../../../store/uiStore';

const perms = vi.hoisted(() => ({ create: true }));
vi.mock('../../../hooks/usePermissions', () => ({
  usePermissions: () => ({
    can: (p: string) => (p === 'risks:create' ? perms.create : true),
    isAdmin: () => true,
  }),
}));
const universalSearch = vi.hoisted(() => vi.fn());
vi.mock('../../../services/searchService', () => ({ universalSearch }));

import { CommandPalette } from '../CommandPalette';

function search(text: string, lang: 'fr' | 'en' = 'fr') {
  useUIStore.setState({ lang, cmdkOpen: true });
  render(
    <MemoryRouter>
      <CommandPalette />
    </MemoryRouter>,
  );
  fireEvent.change(screen.getByRole('textbox'), { target: { value: text } });
}

describe('CommandPalette', () => {
  beforeEach(() => {
    perms.create = true;
    universalSearch.mockReset();
    universalSearch.mockResolvedValue([]);
  });

  it.each([
    ['parametres', 'fr', /Paramètres/],
    ['PARAMÈTRES', 'fr', /Paramètres/],
    ['conformite', 'fr', /Conformité/],
    ['reglages', 'fr', /Paramètres/],
    ['referentiels', 'fr', /Conformité/],
    ['settings', 'fr', /Paramètres/],
    ['parametres', 'en', /Settings/],
  ] as const)('"%s" (%s) finds the page', (text, lang, name) => {
    search(text, lang);
    expect(screen.getByRole('button', { name })).toBeInTheDocument();
  });

  it('offers a search with no result as a new risk, with its title', async () => {
    const asked = vi.fn();
    window.addEventListener('openrisk:new-risk', asked);
    search('Panne onduleur');
    expect(screen.queryByRole('button', { name: /Créer le risque/ })).not.toBeInTheDocument();
    await screen.findByRole('button', { name: /Créer le risque « Panne onduleur »/ });
    fireEvent.keyDown(screen.getByRole('textbox'), { key: 'Enter' });
    expect((asked.mock.calls[0][0] as CustomEvent).detail).toEqual({ title: 'Panne onduleur' });
    window.removeEventListener('openrisk:new-risk', asked);
  });

  it.each([
    ['DRAFT', 'fr', 'Ouvert'],
    ['ACTIVE', 'fr', 'En cours'],
    ['accepted', 'en', 'Accepted'],
  ] as const)('a risk stored as %s (%s) reads as in the register: %s', async (raw, lang, word) => {
    universalSearch.mockResolvedValue([
      { type: 'risk', id: 'r1', title: 'Panne onduleur', subtitle: raw, url: '/risks?focus=r1' },
    ]);
    search('panne', lang);
    expect(await screen.findByRole('button', { name: /Panne onduleur/ })).toHaveTextContent(word);
  });

  it('does not offer it to a member who may not create risks', async () => {
    perms.create = false;
    search('Panne onduleur');
    await screen.findByText(/Aucun résultat pour/);
    await waitFor(() => expect(universalSearch).toHaveBeenCalled());
    expect(screen.queryByRole('button', { name: /Créer le risque/ })).not.toBeInTheDocument();
  });
});
