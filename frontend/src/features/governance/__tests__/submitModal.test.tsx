// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1948: the governance windows are real forms. Enter sends them, once, and
// every field has a name.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { act, fireEvent, render, screen } from '@testing-library/react';

import { useUIStore } from '../../../store/uiStore';

const submit = vi.hoisted(() => vi.fn());
vi.mock('../useGovernance', async (original) => ({
  ...(await original<typeof import('../useGovernance')>()),
  useRequestTypes: () => ({ data: [{ key: 'policy', label: 'Politique', label_en: 'Policy' }] }),
  useGovernanceMutations: () => ({ submitApproval: { mutateAsync: submit } }),
}));
vi.mock('../../mitigations/RiskChoice', () => ({
  RiskChoice: () => <input type="search" aria-label="Chercher un risque" />,
}));

import { SubmitModal } from '../GovernancePage';

describe('the approval request window', () => {
  beforeEach(() => {
    submit.mockReset();
    useUIStore.setState({ lang: 'fr' });
  });

  it('sends once while the first request is on its way', async () => {
    let done = () => {};
    submit.mockReturnValue(new Promise<void>((resolve) => (done = resolve)));
    const onClose = vi.fn();
    render(<SubmitModal onClose={onClose} />);
    const title = screen.getByLabelText('Titre');
    fireEvent.change(title, { target: { value: 'Accepter le risque' } });
    const form = title.closest('form')!;
    fireEvent.submit(form);
    expect(screen.getByRole('button', { name: 'Soumettre' })).toBeDisabled();
    fireEvent.submit(form);
    expect(submit).toHaveBeenCalledTimes(1);
    await act(async () => done());
    expect(onClose).toHaveBeenCalled();
  });

  it('names its fields and keeps Enter in the risk search to the search', () => {
    render(<SubmitModal onClose={vi.fn()} />);
    expect(screen.getByLabelText('Description')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Soumettre' })).toHaveAttribute('type', 'submit');
    // fireEvent returns false when the default action was prevented.
    expect(fireEvent.keyDown(screen.getByLabelText('Chercher un risque'), { key: 'Enter' })).toBe(
      false,
    );
    expect(fireEvent.keyDown(screen.getByLabelText('Titre'), { key: 'Enter' })).toBe(true);
  });
});
