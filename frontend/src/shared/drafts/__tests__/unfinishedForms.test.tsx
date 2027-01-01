// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

/** @vitest-environment jsdom */
// The forms that lost what was typed on Escape or on leaving the page (#2036).
import { beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useState, type ReactElement } from 'react';
import { useAuthStore } from '../../../hooks/useAuthStore';
import { useUIStore } from '../../../store/uiStore';
import { loadCatalog, loadScreenCatalogs } from '../../../i18n/catalog';

const WEIGHTS = {
  business_criticality: 0.2,
  internet_exposure: 0.1,
  vulnerabilities: 0.2,
  control_maturity: 0.1,
  incident_history: 0.1,
  exploitability: 0.1,
  financial_value: 0.1,
  threat_intel: 0.1,
};
const PROFILE = {
  id: 'u1',
  email: 'a@b.c',
  username: 'a',
  full_name: 'Alice',
  job_title: '',
  phone: '',
  bio: '',
  timezone: '',
  locale: 'fr',
  date_format: '',
  theme_mode: '',
  has_avatar: false,
  effective: { locale: 'fr', timezone: 'Africa/Douala' },
  updated_at: '2026-09-17T00:00:00Z',
};
const server = vi.hoisted(() => ({ profile: {} as object, weights: {} as object }));
const send = vi.hoisted(() => vi.fn());
vi.mock('../../../lib/api', () => ({
  api: {
    get: (url: string) => {
      if (url === '/risks')
        return Promise.resolve({
          data: { items: [{ id: 'r1', title: 'VPN obsolète' }], total: 1 },
        });
      if (url === '/assets')
        return Promise.resolve({ data: [{ id: 'a1', name: 'srv-facturation', type: 'Server' }] });
      if (url === '/risk-scoring/weights') return Promise.resolve({ data: server.weights });
      if (url.startsWith('/ownership')) return Promise.resolve({ data: { users: [] } });
      if (url === '/users/me') return Promise.resolve({ data: server.profile });
      if (url.startsWith('/organization')) return Promise.resolve({ data: org() });
      return Promise.resolve({ data: {} });
    },
    post: send,
    put: send,
    patch: send,
    delete: send,
    interceptors: { request: { use: () => 0 }, response: { use: () => 0 } },
  },
  onMFARequired: () => () => undefined,
}));
const toast = vi.hoisted(() => ({ success: vi.fn(), error: vi.fn(), info: vi.fn() }));
vi.mock('sonner', () => ({ toast }));

import { DeclareIncidentModal } from '../../../features/incidents/DeclareIncidentModal';
import { CreateMitigationModal } from '../../../features/mitigations/CreateMitigationModal';
import { RiskWeightsSettings } from '../../../features/risks/RiskWeightsSettings';
import { ProfileTab } from '../../../features/profile/ProfileTab';
import { OrganizationProfileForm } from '../../../features/settings/OrganizationProfileForm';
import { useOrganization } from '../../../features/organization/useOrganization';
import type { OrganizationView } from '../../../features/organization/organizationService';

const fr = (text: string) => text;
const org = (over: Partial<OrganizationView> = {}): OrganizationView => ({
  id: 'o1',
  name: 'Banque Atlantique',
  slug: 'ba',
  plan: 'professional',
  is_active: true,
  owner_id: 'u1',
  created_at: '',
  updated_at: '',
  counts: {
    total_members: 1,
    active_members: 1,
    deactivated_members: 0,
    revoked_members: 0,
    admins: 1,
    pending_invitations: 0,
  },
  can_edit: true,
  has_logo: false,
  ...over,
});

/** A fresh visit: whatever was open goes away first. */
function open(ui: ReactElement) {
  cleanup();
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter>{ui}</MemoryRouter>
    </QueryClientProvider>,
  );
}
function Opened({ children }: { children: (close: () => void) => ReactElement }) {
  const [shown, setShown] = useState(true);
  return shown ? children(() => setShown(false)) : <p>closed</p>;
}
const openIncident = () =>
  open(<Opened>{(close) => <DeclareIncidentModal onClose={close} />}</Opened>);
const openMitigation = (riskId?: string) =>
  open(
    <Opened>{(close) => <CreateMitigationModal isOpen riskId={riskId} onClose={close} />}</Opened>,
  );

const escape = () => fireEvent.keyDown(document, { key: 'Escape' });
const scrim = () => fireEvent.mouseDown(document.querySelector('.or-scrim')!);
const cancel = () => fireEvent.click(screen.getByRole('button', { name: 'Annuler' }));
const cross = () => fireEvent.click(screen.getByRole('button', { name: 'Fermer' }));
const field = (name: string) =>
  document.querySelector<HTMLInputElement>(`[name="${name}"]`) as HTMLInputElement;
const type = (el: Element, value: string) => fireEvent.change(el, { target: { value } });
const resume = (id: string) => fireEvent.click(screen.getByTestId(`${id}-resume`));

beforeAll(async () => {
  await loadCatalog('fr');
  await loadScreenCatalogs();
});
beforeEach(() => {
  cleanup();
  localStorage.clear();
  vi.clearAllMocks();
  useUIStore.setState({ lang: 'fr' });
  server.profile = PROFILE;
  server.weights = WEIGHTS;
  send.mockResolvedValue({ data: { id: 7 } });
  const user = {
    id: 'u1',
    tenant_id: 't1',
    email: 'a@b.c',
    username: 'a',
    full_name: 'A',
    role: 'admin',
    org_roles: { t1: 'admin' },
  };
  useAuthStore.setState({ user });
  localStorage.setItem('auth_user', JSON.stringify(user));
});

describe('"Déclarer un incident"', () => {
  const title = () => screen.getByLabelText<HTMLInputElement>(/Que se passe-t-il/);

  it.each([
    ['Escape', escape],
    ['the scrim', scrim],
    ['Cancel', cancel],
    ['the cross', cross],
  ])('is kept when closed by %s', (_name, leave) => {
    openIncident();
    type(title(), 'Exfiltration');
    leave();
    expect(screen.getByText('closed')).toBeInTheDocument();
    expect(toast.info).toHaveBeenCalledExactlyOnceWith(
      expect.stringContaining('prochaine déclaration'),
    );
    openIncident();
    expect(screen.getByTestId('incident-draft')).toHaveTextContent('Exfiltration');
  });

  it('comes back whole, links and people included, and is sent so', async () => {
    openIncident();
    type(title(), 'Exfiltration');
    type(screen.getByLabelText(/Ce que l’on sait/), 'Trafic sortant anormal');
    type(screen.getByLabelText('Gravité'), 'critical');
    fireEvent.click(await screen.findByLabelText(/srv-facturation/));
    fireEvent.click(await screen.findByLabelText(/VPN obsolète/));
    fireEvent.click(screen.getByLabelText('Retirer'));
    escape();

    openIncident();
    expect(title().value).toBe('');
    resume('incident-draft');
    expect(title().value).toBe('Exfiltration');
    fireEvent.click(screen.getByRole('button', { name: 'Déclarer' }));
    await waitFor(() => expect(send).toHaveBeenCalled());
    expect(send.mock.calls[0]?.[1]).toMatchObject({
      title: 'Exfiltration',
      description: 'Trafic sortant anormal',
      severity: 'critical',
      asset_ids: ['a1'],
      risk_ids: ['r1'],
      stakeholders: [],
    });
    await screen.findByText('closed');
    openIncident();
    expect(screen.queryByTestId('incident-draft')).toBeNull();
  });

  it('says nothing when nothing was typed', () => {
    openIncident();
    escape();
    expect(toast.info).not.toHaveBeenCalled();
    openIncident();
    expect(screen.queryByTestId('incident-draft')).toBeNull();
  });
});

describe('"Créer une mitigation"', () => {
  it('is kept on Escape, with the chosen risk', async () => {
    openMitigation();
    type(field('title'), 'Activer le MFA');
    type(field('due_date'), '2027-03-01');
    fireEvent.click(await screen.findByRole('radio', { name: 'VPN obsolète' }));
    escape();
    expect(toast.info).toHaveBeenCalledOnce();

    openMitigation();
    expect(field('title').value).toBe('');
    resume('mitigation-draft');
    expect(field('title').value).toBe('Activer le MFA');
    expect(field('due_date').value).toBe('2027-03-01');
    expect(await screen.findByRole('radio', { name: 'VPN obsolète' })).toBeChecked();
    fireEvent.submit(document.querySelector('form')!);
    await waitFor(() => expect(toast.success).toHaveBeenCalled());
    openMitigation();
    expect(screen.queryByTestId('mitigation-draft')).toBeNull();
  });

  it('is offered on its own risk only', () => {
    openMitigation('r1');
    type(field('title'), 'Pour r1');
    scrim();
    openMitigation('r2');
    expect(screen.queryByTestId('mitigation-draft')).toBeNull();
    openMitigation();
    expect(screen.queryByTestId('mitigation-draft')).toBeNull();
    openMitigation('r1');
    expect(screen.getByTestId('mitigation-draft')).toHaveTextContent('Pour r1');
  });
});

describe('the risk weighting', () => {
  const slider = async () => (await screen.findAllByRole<HTMLInputElement>('slider'))[0]!;

  it('says on leaving that it is not saved, and offers the settings back', async () => {
    open(<RiskWeightsSettings />);
    type(await slider(), '0.35');
    cleanup();
    expect(toast.info).toHaveBeenCalledExactlyOnceWith(
      expect.stringContaining('n’est pas enregistrée'),
    );
    open(<RiskWeightsSettings />);
    expect((await slider()).value).toBe('0.2');
    resume('weights-draft');
    expect((await slider()).value).toBe('0.35');
    send.mockResolvedValue({ data: { ...WEIGHTS, business_criticality: 0.35 } });
    fireEvent.click(screen.getByText('Enregistrer'));
    await waitFor(() => expect(toast.success).toHaveBeenCalled());
    toast.info.mockClear();
    open(<RiskWeightsSettings />);
    await slider();
    expect(toast.info).not.toHaveBeenCalled();
    expect(screen.queryByTestId('weights-draft')).toBeNull();
  });

  it('does not put back a factor somebody else changed meanwhile', async () => {
    open(<RiskWeightsSettings />);
    type(await slider(), '0.35');
    server.weights = { ...WEIGHTS, threat_intel: 0.9 };
    open(<RiskWeightsSettings />);
    await slider();
    resume('weights-draft');
    const all = screen.getAllByRole<HTMLInputElement>('slider').map((s) => s.value);
    expect(all[0]).toBe('0.35');
    expect(all).toContain('0.9');
  });

  it('says nothing when nothing was moved', async () => {
    open(<RiskWeightsSettings />);
    await slider();
    cleanup();
    expect(toast.info).not.toHaveBeenCalled();
  });
});

describe('"Mon profil"', () => {
  it('keeps the edited fields only', async () => {
    open(<ProfileTab tr={fr} />);
    type(await screen.findByLabelText('Téléphone'), '+237699000000');
    cleanup();
    expect(toast.info).toHaveBeenCalledOnce();

    // The name changed elsewhere meanwhile: resuming does not undo it.
    server.profile = { ...PROFILE, full_name: 'Alice Mbarga' };
    open(<ProfileTab tr={fr} />);
    await screen.findByTestId('profile-draft');
    resume('profile-draft');
    expect(screen.getByLabelText('Téléphone')).toHaveValue('+237699000000');
    expect(screen.getByLabelText(/^Nom complet/)).toHaveValue('Alice Mbarga');
    send.mockResolvedValue({ data: { ...PROFILE, phone: '+237699000000' } });
    fireEvent.click(screen.getByTestId('profile-save'));
    await waitFor(() => expect(send).toHaveBeenCalled());
    expect(send.mock.calls[0]?.[1]).toEqual({ phone: '+237699000000' });
  });

  it('leaves no draft when the save ends after the person left', async () => {
    let answer: (v: unknown) => void = () => undefined;
    send.mockReturnValue(new Promise((resolve) => (answer = resolve)));
    open(<ProfileTab tr={fr} />);
    type(await screen.findByLabelText('Téléphone'), '+237699000000');
    fireEvent.click(screen.getByTestId('profile-save'));
    await waitFor(() => expect(send).toHaveBeenCalled());
    cleanup();
    expect(toast.info).not.toHaveBeenCalled();
    answer({ data: { ...PROFILE, phone: '+237699000000' } });
    await waitFor(() => expect(toast.success).toHaveBeenCalled());
    open(<ProfileTab tr={fr} />);
    await screen.findByLabelText('Téléphone');
    expect(screen.queryByTestId('profile-draft')).toBeNull();
  });
});

describe('the organization profile', () => {
  it('keeps the edited fields only', () => {
    open(<OrganizationProfileForm org={org()} tr={fr} />);
    type(field('industry'), 'Banque');
    cleanup();
    expect(toast.info).toHaveBeenCalledOnce();
    open(<OrganizationProfileForm org={org({ name: 'Renommée ailleurs' })} tr={fr} />);
    resume('organization-draft');
    expect(field('industry').value).toBe('Banque');
    expect(field('name').value).toBe('Renommée ailleurs');
    expect(screen.getByTestId('org-profile-save')).toBeEnabled();
  });

  // The page reads the cache, which the save changes before the answer and puts
  // back after a refusal: a static prop would not show what that does to the form.
  function FromCache() {
    const { data } = useOrganization();
    return data ? <OrganizationProfileForm org={data} tr={fr} /> : null;
  }

  it('says where the work is when the refusal comes after the person left', async () => {
    let refuse: (e: Error) => void = () => undefined;
    send.mockReturnValue(new Promise((_, reject) => (refuse = reject)));
    open(<FromCache />);
    type(await screen.findByLabelText('Secteur'), 'Banque');
    fireEvent.click(screen.getByTestId('org-profile-save'));
    await waitFor(() => expect(send).toHaveBeenCalled());
    expect(field('industry')).toBeDisabled();
    cleanup();
    expect(toast.info).not.toHaveBeenCalled();
    refuse(new Error('400'));
    await waitFor(() => expect(toast.error).toHaveBeenCalledOnce());
    expect(toast.error.mock.calls[0]?.[1]).toEqual({
      description: expect.stringContaining('conservées') as string,
    });
    open(<FromCache />);
    await screen.findByTestId('organization-draft');
    resume('organization-draft');
    expect(field('industry').value).toBe('Banque');
  });

  it('keeps what was typed on screen after a refused save', async () => {
    send.mockRejectedValue(new Error('400'));
    open(<FromCache />);
    await screen.findByTestId('org-profile-form');
    type(field('industry'), 'Banque');
    fireEvent.click(screen.getByTestId('org-profile-save'));
    await waitFor(() => expect(toast.error).toHaveBeenCalled());
    expect(field('industry').value).toBe('Banque');
    await waitFor(() => expect(screen.getByTestId('org-profile-save')).toBeEnabled());
  });
});
