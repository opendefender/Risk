// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

/** @vitest-environment jsdom */
// The unfinished "New risk" form is kept and offered back (#1966, criterion 1).
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useUIStore } from '../../../store/uiStore';
import { useAuthStore } from '../../../hooks/useAuthStore';
import { clearSessionScope } from '../../../lib/sessionScope';

const createRisk = vi.hoisted(() => vi.fn());
vi.mock('../../../services/riskService', () => ({ riskService: { createRisk } }));
vi.mock('../../../hooks/useAssetStore', () => ({
  useAssetStore: () => ({ assets: [], fetchAssets: vi.fn(), isLoading: false }),
}));
vi.mock('../useTaxonomy', () => ({
  IMPORTED_FRAMEWORKS_KEY: ['x'],
  useRiskCategories: () => ({ data: [] }),
  useImportedFrameworks: () => ({ data: [] }),
  useFrameworkControls: () => ({ data: [] }),
}));
vi.mock('../useRiskRegisterData', () => ({
  useRegisterMembers: () => ({ members: [], isLoading: false }),
}));
vi.mock('../../onboarding/useActivation', () => ({
  useOnboardingSuggestions: () => ({ data: undefined }),
  useInvalidateActivation: () => vi.fn(),
}));
vi.mock('../../../hooks/useScore', () => ({ useScorePreview: () => ({ data: undefined }) }));
const toast = vi.hoisted(() => ({
  success: vi.fn(),
  error: vi.fn(),
  warning: vi.fn(),
  info: vi.fn(),
}));
vi.mock('sonner', () => ({ toast }));

import { CreateRiskModal } from '../CreateRiskModal';

function signIn(id: string, tenant: string) {
  const user = {
    id,
    tenant_id: tenant,
    email: 'a@b.c',
    username: 'a',
    full_name: 'A',
    role: 'user',
  };
  useAuthStore.setState({ user });
  localStorage.setItem('auth_user', JSON.stringify(user));
}
function open(props: { initialTitle?: string } = {}) {
  cleanup();
  const onClose = vi.fn();
  render(
    <QueryClientProvider client={new QueryClient()}>
      <CreateRiskModal isOpen onClose={onClose} {...props} />
    </QueryClientProvider>,
  );
  return onClose;
}
const title = () => document.querySelector('input[name="title"]') as HTMLInputElement;
const type = (value: string) => fireEvent.change(title(), { target: { value } });
const offer = () => screen.queryByTestId('risk-draft');

describe('the draft of a new risk', () => {
  beforeEach(() => {
    localStorage.clear();
    vi.clearAllMocks();
    createRisk.mockResolvedValue({ id: 'r1' });
    useUIStore.setState({ lang: 'fr' });
    signIn('u1', 't1');
  });

  it('is kept on Escape and given back whole by "Reprendre"', () => {
    const onClose = open();
    type('Panne du prestataire');
    fireEvent.click(screen.getByTestId('create-risk-impact-5'));
    fireEvent.keyDown(document, { key: 'Escape' });
    expect(onClose).toHaveBeenCalled();
    expect(toast.info).toHaveBeenCalledWith(expect.stringContaining('Brouillon conservé'));

    open();
    expect(title().value).toBe('');
    expect(offer()).toHaveTextContent('Panne du prestataire');
    fireEvent.click(screen.getByTestId('risk-draft-resume'));
    expect(title().value).toBe('Panne du prestataire');
    expect(screen.getByTestId('create-risk-impact-5')).toHaveAttribute('aria-pressed', 'true');
    expect(offer()).toBeNull();
  });

  it('survives a reload: it is written while typing, not on close', () => {
    open();
    type('Coupure réseau');
    open(); // no close handler ran
    expect(offer()).toHaveTextContent('Coupure réseau');
  });

  it('is not made of an untouched form, prefilled or not', () => {
    open({ initialTitle: 'Depuis un fournisseur' });
    fireEvent.keyDown(document, { key: 'Escape' });
    expect(toast.info).not.toHaveBeenCalled();
    open();
    expect(offer()).toBeNull();
  });

  it('goes away when deleted, and when the risk is created', async () => {
    open();
    type('Coupure réseau');
    open();
    fireEvent.click(screen.getByTestId('risk-draft-delete'));
    open();
    expect(offer()).toBeNull();

    type('Coupure réseau');
    fireEvent.click(screen.getByTestId('create-risk-submit'));
    await waitFor(() => expect(toast.success).toHaveBeenCalled());
    open();
    expect(offer()).toBeNull();
  });

  it('is still there after another risk was created without it', async () => {
    open();
    type('Premier brouillon');
    open();
    type('Un autre risque');
    fireEvent.click(screen.getByTestId('create-risk-submit'));
    await waitFor(() => expect(toast.success).toHaveBeenCalled());
    open();
    expect(offer()).toHaveTextContent('Premier brouillon');
  });

  it('is not replaced by another form left unfinished: both are offered', () => {
    open();
    type('Premier brouillon');
    open();
    type('Second brouillon');
    fireEvent.keyDown(document, { key: 'Escape' });
    open();
    expect(offer()).toHaveTextContent('Second brouillon');
    expect(offer()).toHaveTextContent('1 autre brouillon attend.');
    fireEvent.click(screen.getByTestId('risk-draft-delete'));
    expect(offer()).toHaveTextContent('Premier brouillon');
  });

  it('keeps what was already typed when an earlier draft is resumed over it', () => {
    open();
    type('Premier brouillon');
    open();
    type('Commencé avant de voir le brouillon');
    fireEvent.click(screen.getByTestId('risk-draft-resume'));
    expect(title().value).toBe('Premier brouillon');
    fireEvent.keyDown(document, { key: 'Escape' });
    open();
    expect(offer()).toHaveTextContent('Premier brouillon');
    fireEvent.click(screen.getByTestId('risk-draft-delete'));
    expect(offer()).toHaveTextContent('Commencé avant de voir le brouillon');
  });

  it('belongs to one person in one organization, and is erased at sign-out', () => {
    open();
    type('Confidentiel');
    signIn('u2', 't1');
    open();
    expect(offer()).toBeNull();
    signIn('u1', 't2');
    open();
    expect(offer()).toBeNull();
    signIn('u1', 't1');
    open();
    expect(offer()).not.toBeNull();
    cleanup();
    clearSessionScope();
    signIn('u1', 't1');
    open();
    expect(offer()).toBeNull();
  });

  it('is not written back by a tab left open after a sign-out in another one', () => {
    open();
    type('Confidentiel');
    clearSessionScope();
    type('Confidentiel, suite');
    fireEvent.keyDown(document, { key: 'Escape' });
    expect(JSON.stringify({ ...localStorage })).not.toContain('Confidentiel');
    expect(Object.keys(localStorage).filter((k) => k.includes('draft'))).toEqual([]);
    expect(toast.info).not.toHaveBeenCalled();
    expect(toast.error).toHaveBeenCalled();
  });

  it('says so when the browser refuses to keep it', () => {
    const onClose = open();
    const spy = vi.spyOn(window.localStorage, 'setItem').mockImplementation(() => {
      throw new Error('quota');
    });
    type('Panne');
    fireEvent.keyDown(document, { key: 'Escape' });
    spy.mockRestore();
    expect(onClose).toHaveBeenCalled();
    expect(toast.info).not.toHaveBeenCalled();
    expect(toast.error).toHaveBeenCalled();
  });
});
