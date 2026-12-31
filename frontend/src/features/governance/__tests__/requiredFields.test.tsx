// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1987: an incomplete governance window sends nothing and says, on each field,
// what is missing. It used to answer with one toast for the whole form.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';

import { useUIStore } from '../../../store/uiStore';

const send = vi.hoisted(() => ({ approval: vi.fn(), delegation: vi.fn(), workflow: vi.fn() }));
vi.mock('../useGovernance', async (original) => ({
  ...(await original<typeof import('../useGovernance')>()),
  useRequestTypes: () => ({ data: [{ key: 'policy', label: 'Politique', label_en: 'Policy' }] }),
  useGovernanceMutations: () => ({
    submitApproval: { mutateAsync: send.approval },
    createDelegation: { mutateAsync: send.delegation },
    createWorkflow: { mutateAsync: send.workflow },
  }),
}));
vi.mock('../../../hooks/usePermissions', () => ({ usePermissions: () => ({ can: () => true }) }));
vi.mock('../../rbac/useRbac', async (original) => ({
  ...(await original<object>()),
  useRbacCatalog: () => ({
    data: { permissions: [{ key: 'risks:read', label_fr: 'Lire les risques', label_en: 'Read' }] },
  }),
}));
vi.mock('../../billing/PlanCapNotice', async (original) => ({
  ...(await original<object>()),
  PlanCapNotice: () => null,
}));
vi.mock('../../mitigations/RiskChoice', () => ({ RiskChoice: () => null }));
vi.mock('../../../shared/UserAvatar', () => ({ UserAvatar: () => null }));
vi.mock('../../../shared/people/useDirectory', () => ({ useDirectory: () => ({ members: [] }) }));
vi.mock('../../../services/ownershipService', async (original) => {
  const real = await original<typeof import('../../../services/ownershipService')>();
  return {
    ...real,
    ownershipService: {
      ...real.ownershipService,
      listAssignable: async () => ({
        users: [{ user_id: 'u-1', full_name: 'Awa Diop', email: 'awa@example.org', can_act: true }],
        groups: [],
      }),
    },
  };
});

import { CreateDelegationModal, CreateWorkflowModal, SubmitModal } from '../GovernancePage';

const press = (name: string) => fireEvent.click(screen.getByRole('button', { name }));
const inOneDay = () => new Date(Date.now() + 86_400_000).toISOString().slice(0, 16);

beforeEach(() => {
  Object.values(send).forEach((fn) => fn.mockReset().mockResolvedValue({}));
  useUIStore.setState({ lang: 'fr' });
});

describe('the approval request window', () => {
  it('marks the missing title, takes the focus there, and clears once filled', async () => {
    const onClose = vi.fn();
    render(<SubmitModal onClose={onClose} />);
    const title = screen.getByLabelText('Titre');
    expect(title).toBeValid();
    press('Soumettre');

    expect(title).toBeInvalid();
    expect(title).toHaveAccessibleDescription('Donnez un titre à la demande.');
    await waitFor(() => expect(title).toHaveFocus());
    expect(send.approval).not.toHaveBeenCalled();

    fireEvent.change(title, { target: { value: 'Accepter' } });
    expect(title).toBeValid();
    press('Soumettre');
    await waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(send.approval).toHaveBeenCalledTimes(1);
  });
});

describe('the delegation window', () => {
  it('names every missing field at once and starts with the first', async () => {
    render(<CreateDelegationModal onClose={vi.fn()} />);
    press('Créer');

    expect(screen.getAllByRole('alert').map((e) => e.textContent)).toEqual([
      'Choisissez la personne qui reçoit les droits.',
      'Choisissez au moins un droit.',
      'Indiquez la date de fin.',
    ]);
    const person = screen.getByRole('button', { name: 'Exécutant' });
    expect(person).toHaveAccessibleDescription('Choisissez la personne qui reçoit les droits.');
    await waitFor(() => expect(person).toHaveFocus());
    expect(send.delegation).not.toHaveBeenCalled();
  });

  it('clears each message as its field is filled, then sends', async () => {
    const onClose = vi.fn();
    render(<CreateDelegationModal onClose={onClose} />);
    press('Créer');

    fireEvent.click(screen.getByLabelText('Lire les risques'));
    expect(screen.queryByText('Choisissez au moins un droit.')).toBeNull();

    const end = screen.getByLabelText('Fin de la délégation');
    fireEvent.change(end, { target: { value: '2020-01-01T10:00' } });
    expect(end).toHaveAccessibleDescription('La date de fin doit être dans le futur.');
    fireEvent.change(end, { target: { value: inOneDay() } });
    expect(end).toBeValid();

    fireEvent.click(screen.getByText('Choisir une personne'));
    fireEvent.click(await screen.findByRole('option', { name: /Awa Diop/ }));
    expect(screen.queryByRole('alert')).toBeNull();

    press('Créer');
    await waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(send.delegation).toHaveBeenCalledTimes(1);
  });
});

describe('the workflow window', () => {
  it('marks the name and the empty steps apart, in the reader’s language', async () => {
    useUIStore.setState({ lang: 'en' });
    render(<CreateWorkflowModal onClose={vi.fn()} />);
    press('Remove step 2');
    press('Remove step 1');
    press('Create');

    const name = screen.getByLabelText('Name');
    expect(name).toHaveAccessibleDescription('Give the workflow a name.');
    expect(screen.getByText('Add at least one step.')).toHaveAttribute('role', 'alert');
    await waitFor(() => expect(name).toHaveFocus());
    expect(send.workflow).not.toHaveBeenCalled();

    fireEvent.change(name, { target: { value: 'Policy' } });
    expect(name).toBeValid();
    press('Add');
    fireEvent.change(screen.getByLabelText('Name of step 1'), { target: { value: 'CISO' } });
    expect(screen.queryByRole('alert')).toBeNull();
    press('Create');
    await waitFor(() => expect(send.workflow).toHaveBeenCalledTimes(1));
  });

  it('points at the first step when the steps are there but blank', async () => {
    render(<CreateWorkflowModal onClose={vi.fn()} />);
    fireEvent.change(screen.getByLabelText('Nom'), { target: { value: 'Politique' } });
    for (const n of [1, 2]) {
      fireEvent.change(screen.getByLabelText(`Nom de l’étape ${n}`), { target: { value: '' } });
      fireEvent.change(screen.getByLabelText(`Rôle de l’étape ${n}`), { target: { value: '' } });
    }
    press('Créer');
    const step = screen.getByLabelText('Nom de l’étape 1');
    expect(step).toBeInvalid();
    expect(step).toHaveAccessibleDescription('Ajoutez au moins une étape.');
    await waitFor(() => expect(step).toHaveFocus());
    expect(send.workflow).not.toHaveBeenCalled();
  });
});
