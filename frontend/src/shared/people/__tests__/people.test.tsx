// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { fireEvent, render, screen, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useState, type ReactNode } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import type { Assignee } from '../../../services/ownershipService';
import { useUIStore } from '../../../store/uiStore';
import { People } from '../People';
import { PersonInput } from '../PersonInput';
import { initialsOf, profileColor, resolvePeople, resolvePerson } from '../people';

const { listAssignable } = vi.hoisted(() => ({ listAssignable: vi.fn() }));
vi.mock('../../../services/ownershipService', async (original) => ({
  ...(await original<typeof import('../../../services/ownershipService')>()),
  ownershipService: { listAssignable },
}));

const member = (n: number, full_name: string): Assignee => ({
  user_id: `00000000-0000-4000-8000-00000000000${n}`,
  email: `${full_name.split(' ')[0].toLowerCase()}@x.io`,
  full_name,
  initials: '',
  has_avatar: false,
  org_role: 'user',
  is_active: true,
  can_act: true,
});
const awa = member(1, 'Awa Diop');
const ben = member(2, 'Ben Sarr');
const members = [awa, ben, member(3, 'Cam Roy'), member(4, 'Dia Ly'), member(5, 'Eva Kane')];
const ids = members.map((m) => ({ id: m.user_id }));

const show = (node: ReactNode) =>
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      {node}
    </QueryClientProvider>,
  );

beforeEach(() => {
  useUIStore.setState({ lang: 'fr' });
  listAssignable.mockReset().mockResolvedValue({ users: members, groups: [] });
});

describe('profile colour', () => {
  it('is stable for an account, and absent without one', () => {
    expect(profileColor(awa.user_id)).toBe(profileColor(awa.user_id.toUpperCase()));
    expect(profileColor(awa.user_id)).toMatch(/^var\(--profile-[1-8]\)$/);
    expect(profileColor(undefined)).toBeUndefined();
  });

  it('uses every colour across many accounts', () => {
    const used = new Set(Array.from({ length: 200 }, (_, i) => profileColor(`account-${i}`)));
    expect(used.size).toBe(8);
  });
});

describe('who a record names', () => {
  it('reads initials from a name or an email', () => {
    expect(initialsOf('Awa Diop')).toBe('AD');
    expect(initialsOf('awa.diop@x.io')).toBe('AD');
    expect(initialsOf('')).toBe('?');
  });

  it('finds a member by id or email, never by name alone', () => {
    expect(resolvePerson(members, { id: ben.user_id })?.name).toBe('Ben Sarr');
    expect(resolvePerson(members, { name: 'AWA@x.io' })?.id).toBe(awa.user_id);
    expect(resolvePerson(members, { name: 'Awa Diop' })).toEqual({ name: 'Awa Diop' });
    expect(resolvePerson(members, { name: ' ' })).toBeNull();
  });

  it('keeps one bubble for somebody who holds two roles', () => {
    const got = resolvePeople(members, [
      { id: awa.user_id, role: 'Responsable' },
      { email: awa.email, role: 'Validateur' },
    ]);
    expect(got).toHaveLength(1);
    expect(got[0].role).toBe('Responsable, Validateur');
  });
});

describe('<People>', () => {
  it('shows one person as a bubble and a name', async () => {
    show(<People of={[{ email: awa.email }]} />);
    expect(await screen.findByText('Awa Diop')).toBeInTheDocument();
    expect(screen.getByText('AD')).toHaveStyle({ background: profileColor(awa.user_id) });
  });

  it('keeps a free-text owner, on a neutral bubble', () => {
    show(<People of={[{ name: 'Équipe réseau' }]} />);
    expect(screen.getByText('Équipe réseau')).toBeInTheDocument();
    expect(screen.getByText('ÉR').getAttribute('style')).not.toContain('--profile');
  });

  it('lines several people up and names them all', async () => {
    show(<People of={ids} max={4} />);
    const row = await screen.findByRole('img', { name: /^5 personnes : Awa Diop, .*Eva Kane$/ });
    expect(row).toHaveAttribute('tabindex', '0');
    expect(row.querySelectorAll('.or-people-slot')).toHaveLength(4);
    expect(within(row).getByText('+2')).toBeInTheDocument();
    fireEvent.focus(row);
    expect(await screen.findByRole('tooltip')).toHaveTextContent('Eva Kane');
  });

  it('keeps the email beside a name that anybody could take', async () => {
    show(<People showEmail of={[{ id: awa.user_id }]} />);
    expect(await screen.findByText('(awa@x.io)')).toBeInTheDocument();
  });

  it('says so when nobody is named', () => {
    show(<People of={[{ name: '' }]} empty="Personne" />);
    expect(screen.getByText('Personne')).toBeInTheDocument();
  });
});

describe('<PersonInput>', () => {
  function Host({ onEscape }: { onEscape?: () => void }) {
    const [v, set] = useState('');
    return (
      <div onKeyDown={(e) => e.key === 'Escape' && onEscape?.()}>
        <PersonInput value={v} onChange={set} aria-label="Assigné à" />
      </div>
    );
  }

  it('writes the email of the member picked with the keyboard', async () => {
    show(<Host />);
    const input = screen.getByRole('combobox', { name: 'Assigné à' });
    fireEvent.focus(input);
    fireEvent.change(input, { target: { value: 'sarr' } });
    expect(await screen.findAllByRole('option')).toHaveLength(1);
    fireEvent.keyDown(input, { key: 'ArrowDown' });
    fireEvent.keyDown(input, { key: 'Enter' });
    expect(input).toHaveValue(ben.email);
    expect(screen.queryByRole('listbox')).toBeNull();
    expect(screen.getByText('B')).toBeInTheDocument();
    fireEvent.blur(input);
    expect(input).toHaveValue('Ben Sarr');
  });

  it('finds a member whatever the accents (#2035)', async () => {
    show(<Host />);
    const input = screen.getByRole('combobox', { name: 'Assigné à' });
    fireEvent.focus(input);
    fireEvent.change(input, { target: { value: 'sàrr' } });
    expect(await screen.findAllByRole('option')).toHaveLength(1);
  });

  it('accepts a name that is not a member', async () => {
    show(<Host />);
    const input = screen.getByRole('combobox');
    fireEvent.change(input, { target: { value: 'Prestataire' } });
    expect(input).toHaveValue('Prestataire');
    expect(screen.queryByRole('option')).toBeNull();
  });
});
