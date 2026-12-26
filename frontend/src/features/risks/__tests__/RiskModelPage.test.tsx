// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1781 — the risk model on its own screen, in the tunnel, and as a CSV template.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

const get = vi.fn();
const post = vi.fn();
const put = vi.fn();
vi.mock('../../../lib/api', () => ({
  api: {
    get: (...a: unknown[]) => get(...a),
    post: (...a: unknown[]) => post(...a),
    put: (...a: unknown[]) => put(...a),
    defaults: { baseURL: '' },
  },
}));

import { RiskModelPage } from '../RiskModelPage';
import { buildImportTemplate } from '../importRisksSchema';
import { ImportRisksPage } from '../../../pages/ImportRisks';
import { GoalStep } from '../../onboarding/wizard/steps';
import { useAuthStore } from '../../../hooks/useAuthStore';
import { useUIStore } from '../../../store/uiStore';

const risk = (key: string, scope: string, already_added = false) => ({
  key,
  scope,
  already_added,
  title_i18n: { fr: `Titre ${key}`, en: `Title ${key}` },
  description_i18n: { fr: 'Corps', en: 'Body' },
  probability: 0.35,
  impact: 8.5,
  category: 'x',
  tags: ['a', 'b'],
});

let answers: Record<string, Record<string, unknown>> = {};
let risks = [risk('a', 'sector'), risk('b', 'region'), risk('c', 'generic')];

beforeEach(() => {
  vi.clearAllMocks();
  answers = {};
  risks = [risk('a', 'sector'), risk('b', 'region'), risk('c', 'generic')];
  useUIStore.setState({ lang: 'fr' });
  useAuthStore.setState({ hasPermission: () => true });
  const state = () => ({
    current_step: 'goal',
    steps: ['organization', 'goal', 'framework'],
    skipped_steps: [],
    step_index: 1,
    completed: false,
    percent: 20,
    answers,
    landing: '/',
  });
  get.mockImplementation((url: string) => {
    if (url === '/onboarding/starter-risks')
      return Promise.resolve({ data: { risks, industry: 'banking', country: 'CM' } });
    if (url === '/onboarding/suggestions')
      return Promise.resolve({
        data: {
          sectors: [{ key: 'banking', label_i18n: { fr: 'Banque', en: 'Banking' } }],
          goals: [{ key: 'iso', label_i18n: { fr: 'ISO', en: 'ISO' }, landing: '/' }],
          risks: [],
          frameworks: [],
        },
      });
    return Promise.resolve({ data: state() });
  });
  put.mockImplementation(() => Promise.resolve({ data: state() }));
  post.mockImplementation((_url: string, body: { keys: string[] }) =>
    Promise.resolve({ data: { created: body.keys, keys: body.keys, skipped: [] } }),
  );
});

function show(element: React.ReactElement) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={['/x']}>
        <Routes>
          <Route path="/x" element={element} />
          <Route path="*" element={<p>elsewhere</p>} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  );
  return userEvent.setup();
}

const box = (key: string) => screen.findByTestId<HTMLInputElement>(`starter-${key}`);
const postedKeys = () => (post.mock.calls[0]?.[1] as { keys: string[] }).keys;

describe('RiskModelPage', () => {
  it('ticks everything, then adds only what is kept', async () => {
    const user = show(<RiskModelPage />);
    for (const k of ['a', 'b', 'c']) expect(await box(k)).toBeChecked();
    expect(screen.getByText(/propositions à adapter.*valeurs de départ/)).toBeInTheDocument();

    await user.click(await box('b'));
    await user.click(screen.getByTestId('risk-model-add'));

    expect(await screen.findByText('elsewhere')).toBeInTheDocument();
    expect(postedKeys()).toEqual(['a', 'c']);
  });

  it('locks what the register already has and does not send it', async () => {
    risks = [risk('a', 'sector', true), risk('c', 'generic')];
    const user = show(<RiskModelPage />);
    expect(await box('a')).toBeDisabled();
    await user.click(screen.getByTestId('risk-model-add'));
    expect(postedKeys()).toEqual(['c']);
  });

  it('offers nothing to add when the whole model is in the register', async () => {
    risks = [risk('a', 'sector', true)];
    show(<RiskModelPage />);
    expect(await screen.findByText(/déjà dans votre registre\.$/)).toBeInTheDocument();
    expect(screen.queryByTestId('risk-model-add')).toBeNull();
  });

  it('keeps the selection and says nothing was saved when the server fails', async () => {
    post.mockRejectedValue(new Error('down'));
    const user = show(<RiskModelPage />);
    await user.click(await box('b'));
    await user.click(screen.getByTestId('risk-model-add'));
    expect(await screen.findByRole('alert')).toHaveTextContent('Aucun n’a été enregistré');
    expect(await box('b')).not.toBeChecked();
    expect(await box('a')).toBeChecked();
  });

  it('offers a retry when the model cannot be loaded', async () => {
    get.mockRejectedValue(new Error('down'));
    show(<RiskModelPage />);
    expect(await screen.findByRole('button', { name: 'Réessayer' })).toBeInTheDocument();
  });

  it('shows no model to a role that cannot create risks', () => {
    useAuthStore.setState({ hasPermission: () => false });
    show(<RiskModelPage />);
    expect(screen.getByText('Votre rôle ne permet pas de créer des risques.')).toBeInTheDocument();
    expect(get).not.toHaveBeenCalledWith('/onboarding/starter-risks', expect.anything());
  });
});

describe('GoalStep', () => {
  const next = () => screen.findByRole('button', { name: /Continuer/ });

  it('adds the whole model by default', async () => {
    const user = show(<GoalStep />);
    await box('a');
    await user.click(await screen.findByTestId('goal-iso'));
    await user.click(await next());
    await waitFor(() => expect(post).toHaveBeenCalled());
    expect(postedKeys()).toEqual(['a', 'b', 'c']);
  });

  it('needs one risk, and accepts exactly one', async () => {
    const user = show(<GoalStep />);
    await box('a');
    await user.click(await screen.findByTestId('goal-iso'));
    await user.click(screen.getByRole('button', { name: 'Tout décocher' }));
    expect(await next()).toBeDisabled();
    await user.click(await box('b'));
    await user.click(await next());
    await waitFor(() => expect(post).toHaveBeenCalled());
    expect(postedKeys()).toEqual(['b']);
  });

  it('remembers what was unticked', async () => {
    answers = { goal: { goal: 'iso', starter_excluded: ['b'] } };
    show(<GoalStep />);
    await waitFor(async () => expect(await box('b')).not.toBeChecked());
    expect(await box('a')).toBeChecked();
  });

  it('does not ask a returning user who already added a risk for another one', async () => {
    answers = { goal: { goal: 'iso', starter_excluded: ['c'] } };
    risks = [risk('a', 'sector', true), risk('c', 'generic')];
    const user = show(<GoalStep />);
    await box('a');
    await waitFor(async () => expect(await next()).toBeEnabled());
    await user.click(await next());
    await waitFor(() => expect(put).toHaveBeenCalled());
    expect(post).not.toHaveBeenCalled();
  });

  it.each([
    [403, {}],
    [402, { code: 'limit_reached', limit_key: 'risks', limit: 30, used: 30 }],
  ])('a %i lets the user through the tunnel in one click', async (status, data) => {
    answers = { goal: { goal: 'iso' } };
    post.mockRejectedValue({ isAxiosError: true, response: { status, data } });
    const user = show(<GoalStep />);
    await box('a');
    await waitFor(async () => expect(await next()).toBeEnabled());
    await user.click(await next());
    await waitFor(() => expect(put).toHaveBeenCalled());
  });

  it('says how many risks still fit when the plan has some room', async () => {
    answers = { goal: { goal: 'iso' } };
    post.mockRejectedValue({
      response: {
        status: 402,
        data: { code: 'limit_reached', limit_key: 'risks', limit: 30, used: 28 },
      },
    });
    const user = show(<GoalStep />);
    await box('a');
    await waitFor(async () => expect(await next()).toBeEnabled());
    await user.click(await next());
    expect(await screen.findByRole('alert')).toHaveTextContent('Il reste de la place pour 2');
    expect(put).not.toHaveBeenCalled();
  });
});

describe('buildImportTemplate', () => {
  it('writes French for a French spreadsheet', () => {
    const lines = buildImportTemplate([risk('a', 'sector') as never], 'fr').split('\n');
    expect(lines[0]).toBe('\uFEFFtitle;description;probability;impact;tags;frameworks;assets');
    expect(lines[1]).toBe('"Titre a";"Corps";0,35;8,5;"a|b";;');
  });

  it('writes English with commas, and examples when there is no model', () => {
    expect(buildImportTemplate([risk('a', 'sector') as never], 'en')).toContain(
      '"Title a","Body",0.35,8.5,"a|b",,',
    );
    expect(buildImportTemplate(undefined, 'fr').split('\n')).toHaveLength(4);
    // Everything is already in the register: the header, and no near-duplicate.
    expect(buildImportTemplate([], 'fr').split('\n')).toHaveLength(1);
  });
});

/** jsdom's Blob has no text(). */
function readBlob(blob: Blob): Promise<string> {
  return new Promise((resolve) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result));
    reader.readAsText(blob);
  });
}

describe('the import page', () => {
  it('hands out the model as its template, without what is already there', async () => {
    risks = [risk('a', 'sector', true), risk('c', 'generic')];
    let blob = new Blob();
    vi.spyOn(URL, 'createObjectURL').mockImplementation((b) => {
      blob = b as Blob;
      return 'blob:x';
    });
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {});
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});

    const user = show(<ImportRisksPage />);
    await waitFor(async () => {
      await user.click(screen.getByRole('button', { name: 'Télécharger le modèle' }));
      expect(await readBlob(blob)).toContain('Titre c');
    });
    expect(await readBlob(blob)).not.toContain('Titre a');
  });
});
