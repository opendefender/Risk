// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1333 — the "To do" queue and the dashboard that carries it: what each source
// puts in it, that one failing source never takes the others with it, that an
// empty queue is not rendered, and who is offered what. Permissions are the real
// ones, read from the auth store.

import { describe, it, expect, vi, beforeEach } from 'vitest';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { MemoryRouter } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

import { ActionQueue } from '../console/ActionQueue';
import { ScoreTrendCard } from '../console/ScoreTrendCard';
import { ConsoleDashboard } from '../ConsoleDashboard';
import { useAuthStore } from '../../../hooks/useAuthStore';
import { useUIStore } from '../../../store/uiStore';

const listIncidents = vi.fn();
const fetchMFAStatus = vi.fn();
const getState = vi.fn();
const history = vi.hoisted(() => ({
  points: [] as { month: string; day: string; value: number; band: string }[],
}));

vi.mock('../../incidents/incidentService', async () => {
  const actual = await vi.importActual<typeof import('../../incidents/incidentService')>(
    '../../incidents/incidentService',
  );
  return {
    ...actual,
    incidentService: {
      ...actual.incidentService,
      list: (...a: unknown[]) => listIncidents(...a),
    },
  };
});
vi.mock('../../auth/mfaPolicyService', async () => {
  const actual = await vi.importActual<typeof import('../../auth/mfaPolicyService')>(
    '../../auth/mfaPolicyService',
  );
  return { ...actual, fetchMFAStatus: (...a: unknown[]) => fetchMFAStatus(...a) };
});
vi.mock('../../../services/activationService', async () => {
  const actual = await vi.importActual<typeof import('../../../services/activationService')>(
    '../../../services/activationService',
  );
  return {
    ...actual,
    activationService: { getState: (...a: unknown[]) => getState(...a), markCelebrated: vi.fn() },
  };
});
// Only the trend's own endpoint matters here; every other block of the dashboard
// renders whatever it renders for a request that never answers.
vi.mock('../../../lib/api', () => ({
  api: {
    get: (url: string) =>
      url === '/score/history'
        ? Promise.resolve({ data: { points: history.points, since: '2026-12-03' } })
        : new Promise(() => undefined),
    post: () => Promise.resolve({ data: {} }),
    interceptors: { request: { use: () => 0 }, response: { use: () => 0 } },
  },
  onMFARequired: () => () => undefined,
}));

const INCIDENT = {
  id: 12,
  title: 'Exfiltration en cours',
  severity: 'critical',
  status: 'open',
  created_at: new Date(Date.now() - 5 * 60_000).toISOString(),
};
const STEP = {
  key: 'first_risk',
  label_i18n: { fr: 'Créez votre premier risque' },
  hint_i18n: { fr: 'Le cœur du produit.' },
  completed: false,
  deep_link: '/risks',
  order: 1,
  primary: true,
  celebrate: false,
};

function signIn(permissions: string[]) {
  useAuthStore.setState({
    user: {
      id: 'u1',
      email: 'u@example.test',
      username: 'u',
      full_name: 'U',
      role: 'user',
      permissions,
    },
  });
}

function mount(node: React.ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <MemoryRouter>{node}</MemoryRouter>
    </QueryClientProvider>,
  );
}

beforeEach(() => {
  sessionStorage.clear();
  useUIStore.setState({ lang: 'fr', checklistHidden: false });
  signIn(['incidents:read']);
  history.points = [];
  listIncidents.mockReset().mockResolvedValue({ incidents: [INCIDENT], total: 1 });
  fetchMFAStatus.mockReset().mockResolvedValue({ state: 'recommended' });
  getState.mockReset().mockResolvedValue({ steps: [STEP], percent: 0, aha_reached_at: null });
});

describe('ActionQueue', () => {
  it('lists the incident, then security, then onboarding, and counts them', async () => {
    mount(<ActionQueue />);
    await waitFor(() => expect(screen.getAllByRole('listitem')).toHaveLength(3));
    const [incident, mfa, onboarding] = screen.getAllByRole('listitem');
    expect(incident).toHaveTextContent('Exfiltration en cours');
    expect(mfa).toHaveTextContent('Sécurisez votre compte');
    expect(onboarding).toHaveTextContent('Créez votre premier risque');
    expect(screen.getByRole('heading', { level: 2, name: 'À traiter' })).toBeInTheDocument();
    expect(screen.getByText('3 éléments')).toBeInTheDocument();
    expect(within(incident).getByRole('link', { name: 'Rejoindre la war room' })).toHaveAttribute(
      'href',
      '/incidents/12/war-room',
    );
  });

  it('renders nothing at all when there is nothing to do', async () => {
    listIncidents.mockResolvedValue({ incidents: [], total: 0 });
    fetchMFAStatus.mockResolvedValue({ state: 'configured' });
    getState.mockResolvedValue({ steps: [], percent: 0, aha_reached_at: null });
    const { container } = mount(<ActionQueue />);
    await waitFor(() => expect(container).toBeEmptyDOMElement());
  });

  it('shows a skeleton until a first row is ready, then the rows that are', async () => {
    fetchMFAStatus.mockReturnValue(new Promise(() => undefined));
    listIncidents.mockReturnValue(new Promise(() => undefined));
    let answer: (value: unknown) => void = () => undefined;
    getState.mockReturnValue(new Promise((resolve) => (answer = resolve)));
    mount(<ActionQueue />);
    expect(screen.getByTestId('dash-queue-loading')).toBeInTheDocument();
    answer({ steps: [STEP], percent: 0, aha_reached_at: null });
    expect(await screen.findByTestId('checklist-next-step')).toBeInTheDocument();
    expect(screen.queryByTestId('dash-queue-loading')).toBeNull();
  });

  it('keeps the other rows when a source fails, and retries only that one', async () => {
    listIncidents.mockRejectedValueOnce(new Error('boom'));
    mount(<ActionQueue />);
    const line = await screen.findByTestId('dash-queue-error');
    expect(line).toHaveTextContent('les incidents');
    expect(await screen.findByTestId('mfa-enrollment-banner')).toBeInTheDocument();
    expect(await screen.findByTestId('checklist-next-step')).toBeInTheDocument();

    fireEvent.click(within(line).getByRole('button', { name: 'Réessayer' }));
    expect(await screen.findByTestId('dash-incident-banner')).toBeInTheDocument();
    expect(screen.queryByTestId('dash-queue-error')).toBeNull();
    expect(listIncidents).toHaveBeenCalledTimes(2);
    expect(fetchMFAStatus).toHaveBeenCalledTimes(1);
    expect(getState).toHaveBeenCalledTimes(1);
  });

  it('names an MFA state the server could not resolve', async () => {
    fetchMFAStatus.mockResolvedValue(null);
    mount(<ActionQueue />);
    expect(await screen.findByTestId('dash-queue-error')).toHaveTextContent('MFA');
    expect(screen.queryByTestId('mfa-enrollment-banner')).toBeNull();
  });

  it('neither requests nor reports incidents for a member who may not read them', async () => {
    signIn(['risks:read']);
    listIncidents.mockRejectedValue(new Error('403'));
    mount(<ActionQueue />);
    await screen.findByTestId('checklist-next-step');
    expect(listIncidents).not.toHaveBeenCalled();
    expect(screen.queryByTestId('dash-incident-banner')).toBeNull();
    expect(screen.queryByTestId('dash-queue-error')).toBeNull();
  });
});

describe('dashboard header — new risk', () => {
  it('has a single accent-filled button, the header one', async () => {
    signIn(['risks:create', 'incidents:read']);
    const { container } = mount(<ConsoleDashboard />);
    await waitFor(() => expect(screen.getByTestId('dash-queue')).toHaveTextContent('Sécurité'));
    const filled = [...container.querySelectorAll('button, a')].filter((b) =>
      /(^|\s)bg-accent(-solid)?(\s|$)|--accent-solid/.test(
        `${b.className} ${b.getAttribute('style') ?? ''}`,
      ),
    );
    expect(filled).toEqual([screen.getByTestId('dash-new-risk')]);
  });

  it('offers it to a member who may create a risk, through the sidebar event', () => {
    signIn(['risks:create']);
    const opened = vi.fn();
    window.addEventListener('openrisk:new-risk', opened);
    mount(<ConsoleDashboard />);
    fireEvent.click(screen.getByRole('button', { name: 'Nouveau risque' }));
    expect(opened).toHaveBeenCalledTimes(1);
    window.removeEventListener('openrisk:new-risk', opened);
  });

  it('does not offer it otherwise', () => {
    signIn(['risks:read']);
    mount(<ConsoleDashboard />);
    expect(screen.queryByRole('button', { name: 'Nouveau risque' })).toBeNull();
  });
});

describe('ScoreTrendCard with a single reading', () => {
  it('draws that reading as a dot on a 0-100 axis, and says the history is building', async () => {
    history.points = [{ month: '2026-12', day: '2026-12-03', value: 50, band: 'medium' }];
    const { container } = mount(<ScoreTrendCard />);
    const chart = await screen.findByRole('img', { name: /50 sur 100/ });
    expect(screen.getByText(/L'historique se construit/)).toBeInTheDocument();
    expect(chart.querySelector('path')).toBeNull();
    const dot = container.querySelector('circle');
    // Half of the 0-100 scale is half of the plot height (20 to 160).
    expect(dot).toHaveAttribute('cy', '90');
    const ticks = Array.from(chart.querySelectorAll('g text')).map((t) => t.textContent);
    expect(ticks).toEqual(['0', '25', '50', '75', '100']);
    expect(chart).toHaveTextContent(/déc/);
  });
});
