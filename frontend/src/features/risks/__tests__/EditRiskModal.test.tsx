// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).

/** @vitest-environment jsdom */
import type { RiskPayload } from '../../../hooks/useRiskStore';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { vi, describe, it, expect, beforeEach } from 'vitest';
import { useRef } from 'react';
import { useDismissableLayer } from '../../../shared/ds';

const onSave = vi.fn<(patch: RiskPayload, before: RiskPayload) => Promise<boolean>>(() =>
  Promise.resolve(true),
);
const fetchAssetsMock = vi.fn(() => Promise.resolve());

const frameworks = vi.hoisted(() => ({ names: ['ISO/IEC 27001:2022', 'COBAC R-2024/01'] }));
vi.mock('../useTaxonomy', () => ({
  useImportedFrameworks: () => ({
    data: frameworks.names.map((name) => ({ id: name, name })),
    isLoading: false,
    isError: false,
    isSuccess: true,
    refetch: vi.fn(),
  }),
}));

vi.mock('../../../hooks/useAssetStore', () => ({
  useAssetStore: () => ({ assets: [], fetchAssets: fetchAssetsMock }),
}));

import { EditRiskModal } from '../components/EditRiskModal';

// Stands in for the risk drawer the modal opens from: a layer on the shared
// stack, already open underneath.
function LayerBelow({ onClose }: { onClose: () => void }) {
  const ref = useRef<HTMLDivElement>(null);
  useDismissableLayer(ref, { open: true, onClose });
  return (
    <div ref={ref} role="dialog" aria-label="drawer">
      <button type="button">inside the drawer</button>
    </div>
  );
}

describe('EditRiskModal', () => {
  beforeEach(() => {
    onSave.mockClear();
  });

  const saved = {
    id: '5',
    title: 'Fuite de données',
    description: 'Description suffisamment longue',
    impact: 9,
    probability: 0.9,
    score: 8.1,
    tags: [],
  };

  // #1976: ISO27001, CIS, NIST and OWASP were offered whatever was imported.
  it('offers the imported frameworks and nothing else', () => {
    render(<EditRiskModal onSave={onSave} isOpen onClose={vi.fn()} risk={saved} />);
    expect(screen.getByRole('button', { name: 'COBAC R-2024/01' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'OWASP' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'CIS' })).not.toBeInTheDocument();
  });

  it('keeps a reference saved earlier, says it is not imported, and lets it go', async () => {
    render(
      <EditRiskModal
        onSave={onSave}
        isOpen
        onClose={vi.fn()}
        risk={{ ...saved, frameworks: ['OWASP'] }}
      />,
    );
    const old = screen.getByRole('button', { name: 'OWASP, non importé' });
    expect(old).toHaveAttribute('aria-pressed', 'true');
    fireEvent.click(old);
    fireEvent.click(screen.getByRole('button', { name: /Enregistrer/i }));
    await waitFor(() =>
      expect(onSave).toHaveBeenCalledWith({ frameworks: [] }, { frameworks: ['OWASP'] }),
    );
  });

  // #2035: every field went out at each save, over what someone else had changed.
  it('sends the changed fields only, with what they were', async () => {
    const onClose = vi.fn();
    const risk = { ...saved, tags: ['rgpd'], assets: [{ id: 'a1' }] as never };
    render(<EditRiskModal onSave={onSave} isOpen onClose={onClose} risk={risk} />);
    fireEvent.click(screen.getByTestId('edit-risk-impact-2'));
    fireEvent.click(screen.getByRole('button', { name: /Enregistrer/i }));
    await waitFor(() => expect(onClose).toHaveBeenCalled());
    const [patch, before] = onSave.mock.calls[0];
    expect(Object.keys(patch)).toEqual(['impact']);
    expect(before).toEqual({ impact: 9 });
  });

  // #833: a box ticked is work too, and unticked again it is not.
  it('asks before a change of assets or frameworks is lost', async () => {
    const onClose = vi.fn();
    const risk = { ...saved, frameworks: [frameworks.names[1], frameworks.names[0]] };
    render(<EditRiskModal onSave={onSave} isOpen onClose={onClose} risk={risk} />);
    const box = () => screen.getByText(frameworks.names[1]);
    fireEvent.click(box());
    fireEvent.click(screen.getByRole('button', { name: 'Annuler' }));
    fireEvent.click(await screen.findByRole('button', { name: 'Continuer la saisie' }));
    expect(onClose).not.toHaveBeenCalled();
    fireEvent.click(box());
    fireEvent.click(screen.getByRole('button', { name: 'Annuler' }));
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('closes without a request when nothing changed', async () => {
    const onClose = vi.fn();
    render(<EditRiskModal onSave={onSave} isOpen onClose={onClose} risk={saved} />);
    fireEvent.click(screen.getByRole('button', { name: /Enregistrer/i }));
    await waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(onSave).not.toHaveBeenCalled();
  });

  it('stays open when the server refuses', async () => {
    onSave.mockResolvedValueOnce(false);
    const onClose = vi.fn();
    render(<EditRiskModal onSave={onSave} isOpen onClose={onClose} risk={saved} />);
    fireEvent.change(screen.getByLabelText('Intitulé'), { target: { value: 'Autre titre' } });
    fireEvent.click(screen.getByRole('button', { name: /Enregistrer/i }));
    await waitFor(() => expect(onSave).toHaveBeenCalled());
    await waitFor(() => expect(screen.getByRole('button', { name: /Enregistrer/i })).toBeEnabled());
    expect(onClose).not.toHaveBeenCalled();
  });

  it('renders existing risk and updates', async () => {
    const onClose = vi.fn();
    // Values on the Score Engine scales: probability 0.0-1.0, impact 0.0-10.0.
    // description must satisfy the form's Zod min(10) so submit is not blocked.
    const risk = {
      id: '1',
      title: 'Old title',
      description: 'Old description text',
      impact: 7,
      probability: 0.4,
      tags: [],
    };
    render(<EditRiskModal onSave={onSave} isOpen={true} onClose={onClose} risk={risk} />);

    const title = screen.getByLabelText('Intitulé');
    fireEvent.change(title, { target: { value: 'Updated Title' } });

    const submit = screen.getByRole('button', { name: /Enregistrer/i });
    fireEvent.click(submit);

    await waitFor(() =>
      expect(onSave).toHaveBeenCalledWith({ title: 'Updated Title' }, { title: 'Old title' }),
    );
    await waitFor(() => expect(onClose).toHaveBeenCalled());
  });

  // The bug this guards: the form declared probability/impact as 1-5 while the
  // Score Engine (and the server) use 0.0-1.0 and 0.0-10.0. Loading any real
  // risk therefore failed the resolver, handleSubmit never ran, and the Save
  // button did nothing at all — no error, no request, no clue.
  it('saves a risk whose probability is a real Score Engine value', async () => {
    const onClose = vi.fn();
    const risk = {
      id: '42',
      title: 'Fuite de données',
      description: 'Description suffisamment longue',
      impact: 9.5,
      probability: 0.7,
      tags: ['rgpd'],
    };
    render(<EditRiskModal onSave={onSave} isOpen={true} onClose={onClose} risk={risk} />);

    fireEvent.change(screen.getByLabelText('Intitulé'), {
      target: { value: 'Fuite de données 2' },
    });
    fireEvent.click(screen.getByRole('button', { name: /Enregistrer/i }));

    await waitFor(() =>
      expect(onSave).toHaveBeenCalledWith(
        { title: 'Fuite de données 2' },
        { title: 'Fuite de données' },
      ),
    );
    await waitFor(() => expect(onClose).toHaveBeenCalled());
  });

  // The tag field moved from a comma-separated text box to TagInput (#631).
  // Two things had to survive that: the tags a risk already carries must load as
  // chips, and saving without touching them must not drop or re-split them —
  // the previous shape round-tripped through `join(',')` and `split(',')`, so a
  // tag containing a comma came back as two.
  it('loads existing tags as chips and leaves them alone on save', async () => {
    const risk = {
      id: '7',
      title: 'Fuite de données',
      description: 'Description suffisamment longue',
      impact: 5,
      probability: 0.5,
      tags: ['rgpd', 'Sinistres, graves'],
    };
    const onClose = vi.fn();
    render(<EditRiskModal onSave={onSave} isOpen={true} onClose={onClose} risk={risk} />);

    expect(screen.getByRole('button', { name: /Retirer.*rgpd/i })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /Sinistres, graves/i })).toBeInTheDocument();

    fireEvent.click(screen.getByRole('button', { name: /Enregistrer/i }));

    await waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(onSave).not.toHaveBeenCalled();
  });

  // Review defect (#751 phase 2): flashSuccess() and onClose() fired in the
  // same batch, and Modal renders nothing once closed, so the drawn check
  // glyph was dead code. The fix drops the wiring; the toast is the only
  // confirmation left.
  it('never wires the drawn success check — the toast is the only confirmation', async () => {
    const risk = {
      id: '9',
      title: 'Fuite de données',
      description: 'Description suffisamment longue',
      impact: 5,
      probability: 0.5,
      tags: [],
    };
    render(<EditRiskModal onSave={onSave} isOpen={true} onClose={vi.fn()} risk={risk} />);

    fireEvent.change(screen.getByLabelText('Intitulé'), { target: { value: 'Autre titre' } });
    fireEvent.click(screen.getByRole('button', { name: /Enregistrer/i }));

    await waitFor(() => expect(onSave).toHaveBeenCalled());

    // Button's feedback="success" renders a drawn check as an svg <path>
    // with pathLength=1 / stroke-dasharray=1 (see shared/ds/Button.tsx). It
    // must never appear, because this component never passes `feedback`.
    expect(document.querySelector('path[stroke-dasharray="1"]')).not.toBeInTheDocument();
  });

  it('removing a chip drops exactly that tag from the payload', async () => {
    const risk = {
      id: '8',
      title: 'Fuite de données',
      description: 'Description suffisamment longue',
      impact: 5,
      probability: 0.5,
      tags: ['rgpd', 'cyber'],
    };
    render(<EditRiskModal onSave={onSave} isOpen={true} onClose={vi.fn()} risk={risk} />);

    fireEvent.click(screen.getByRole('button', { name: /Retirer.*rgpd/i }));
    fireEvent.click(screen.getByRole('button', { name: /Enregistrer/i }));

    await waitFor(() =>
      expect(onSave).toHaveBeenCalledWith({ tags: ['cyber'] }, { tags: ['rgpd', 'cyber'] }),
    );
  });

  // #793: the modal opens over the risk drawer. Escape must close the modal
  // and leave the drawer standing, and close the drawer on the next press.
  it('closes itself on Escape and leaves the drawer below it open', () => {
    const closeModal = vi.fn();
    const closeDrawer = vi.fn();
    const risk = {
      id: '7',
      title: 'Titre',
      description: 'Description suffisamment longue',
      impact: 5,
      probability: 0.5,
      tags: [],
    };
    const { rerender } = render(
      <>
        <LayerBelow onClose={closeDrawer} />
        <EditRiskModal onSave={onSave} isOpen={true} onClose={closeModal} risk={risk} />
      </>,
    );

    fireEvent.keyDown(document, { key: 'Escape' });
    expect(closeModal).toHaveBeenCalledTimes(1);
    expect(closeDrawer).not.toHaveBeenCalled();

    rerender(
      <>
        <LayerBelow onClose={closeDrawer} />
        <EditRiskModal onSave={onSave} isOpen={false} onClose={closeModal} risk={risk} />
      </>,
    );
    fireEvent.keyDown(document, { key: 'Escape' });
    expect(closeDrawer).toHaveBeenCalledTimes(1);
    expect(closeModal).toHaveBeenCalledTimes(1);
  });
});
