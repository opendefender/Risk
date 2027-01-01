// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).
//
// ADR 0019 — the board report shows the exposure frozen at generation, in the
// organisation's currency, or says it is not quantified. It never shows the
// FCFA total of an older report.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

vi.mock('../../../services/boardService', () => ({
  boardService: { list: vi.fn(), get: vi.fn() },
}));

import { boardService } from '../../../services/boardService';
import { useUIStore } from '../../../store/uiStore';
import { BoardReportPage } from '../BoardReportPage';
import type { BoardReport, Exposure } from '../../../types/board';

const svc = vi.mocked(boardService);
const norm = (s: string | null) => (s ?? '').replace(/[\u00a0\u202f]/g, ' ');

const exposure = (over: Partial<Exposure>): Exposure => ({
  quantified_risks: 3,
  total_risks: 12,
  amount: 15245,
  amount_xaf: 10_000_000,
  currency: 'EUR',
  fx_rate_xaf: 655.957,
  fx_as_of: '2026-01-01T00:00:00Z',
  fx_source: 'static-reference',
  formula_version: 'crq-2.0.0',
  computed_at: '2026-12-31T00:00:00Z',
  ...over,
});

async function show(snapshot: Exposure | null) {
  const report = {
    id: 'br-1',
    title: 'Rapport du conseil',
    period_label: 'décembre 2026',
    locale: 'fr',
    status: 'draft',
    risks_critical: 0,
    risks_high: 0,
    risks_medium: 0,
    risks_low: 0,
    risks_total: 12,
    financial_exposure_fcfa: 103_500_000,
    exposure_snapshot: snapshot,
    overall_compliance_percent: 40,
    frameworks_snapshot: [],
    executive_summary: '',
    risk_commentary: '',
    compliance_commentary: '',
    financial_commentary: '',
    recommendations: [],
    generated_by_model: 'template',
    approved_by: null,
    approved_by_name: '',
    approved_at: null,
  } as unknown as BoardReport;
  svc.list.mockResolvedValue([report]);
  svc.get.mockResolvedValue(report);
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <BoardReportPage />
    </QueryClientProvider>,
  );
  await screen.findByText('Exposition annuelle estimée');
  return norm(document.body.textContent);
}

beforeEach(() => useUIStore.setState({ lang: 'fr' }));

describe('board report exposure', () => {
  it('in EUR: the amount, how many risks it adds up, and the rate', async () => {
    const body = await show(exposure({}));
    expect(body).toContain('15 245 €');
    expect(body).toContain('3 risques sur 12 chiffrés');
    expect(body).toMatch(/1 EUR = 655,957 FCFA au .*source : table de référence intégrée/);
    expect(body).not.toContain('103 500 000');
    expect(screen.getByRole('button', { name: /approuver/i })).toBeEnabled();
  });

  it('prints the rate in full, as used', async () => {
    const body = await show(exposure({ currency: 'NGN', fx_rate_xaf: 0.442526 }));
    expect(body).toContain('1 NGN = 0,442526 FCFA');
  });

  it('in FCFA: the amount without a rate', async () => {
    const body = await show(exposure({ currency: 'XAF', amount: 10_000_000, fx_rate_xaf: 1 }));
    expect(body).toContain('10 000 000 FCFA');
    expect(screen.queryByTestId('board-exposure-detail')).not.toBeInTheDocument();
  });

  it('nothing entered: not quantified, and how many risks are left', async () => {
    const body = await show(exposure({ quantified_risks: 0, amount: null, amount_xaf: null }));
    expect(body).toContain('Non quantifiée');
    expect(body).toContain('12 risques à chiffrer');
    expect(body).not.toMatch(/\d ?(FCFA|€)/);
  });

  it('a report from the old method shows no amount and says why', async () => {
    const body = await show(null);
    expect(body).toContain('Non quantifiée');
    expect(body).toContain('Montant retiré (ancienne méthode)');
    expect(body).not.toContain('103 500 000');
    expect(screen.getByRole('button', { name: /approuver/i })).toBeDisabled();
    expect(body).toContain('il ne peut plus être approuvé');
  });

  it('names a rate the administrator set', async () => {
    const body = await show(exposure({ currency: 'USD', fx_source: 'operator-configured' }));
    expect(body).toContain("taux fixé par l'administrateur");
  });
});
