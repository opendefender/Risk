// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: LicenseRef-OpenRisk-Commercial
// This file is part of the OpenRisk Enterprise Edition and is NOT covered by the
// AGPL; it is licensed under the OpenRisk Commercial License (see LICENSE.commercial).
//
// #1876 — approving a board report is asked, never done on one click, and the
// approved report names its approver.

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import axe from 'axe-core';

vi.mock('../../../services/boardService', () => ({
  boardService: {
    list: vi.fn(),
    get: vi.fn(),
    generate: vi.fn(),
    update: vi.fn(),
    approve: vi.fn(),
    remove: vi.fn(),
    downloadPDF: vi.fn(),
  },
}));

import { boardService } from '../../../services/boardService';
import { BoardReportPage } from '../BoardReportPage';
import type { BoardReport } from '../../../types/board';

const svc = vi.mocked(boardService);

function report(overrides: Partial<BoardReport> = {}): BoardReport {
  return {
    id: 'br-1',
    tenant_id: 't-1',
    title: 'Rapport du conseil — décembre 2026',
    organization_name: 'Microfinance du Littoral',
    period_label: 'décembre 2026',
    locale: 'fr',
    status: 'draft',
    risks_critical: 1,
    risks_high: 2,
    risks_medium: 1,
    risks_low: 1,
    risks_total: 5,
    financial_exposure_fcfa: 0,
    exposure_snapshot: {
      quantified_risks: 0,
      total_risks: 3,
      amount: null,
      amount_xaf: null,
      currency: 'XAF',
      fx_rate_xaf: 1,
      fx_as_of: '2026-08-01T00:00:00Z',
      fx_source: 'static-reference',
      formula_version: 'crq-2.0.0',
      computed_at: '2026-12-28T09:30:00Z',
    },
    overall_compliance_percent: 40,
    frameworks_snapshot: [],
    executive_summary: 'Synthèse.',
    risk_commentary: 'Risques.',
    compliance_commentary: 'Conformité.',
    financial_commentary: 'Finances.',
    recommendations: ['Traiter le risque critique.'],
    generated_by_model: 'template',
    created_by: 'u-1',
    approved_by: null,
    approved_by_name: '',
    approved_at: null,
    created_at: '2026-12-28T09:30:00Z',
    updated_at: '2026-12-28T09:30:00Z',
    ...overrides,
  };
}

const approved = report({
  status: 'approved',
  approved_by: 'u-2',
  approved_by_name: 'Awa Ndiaye',
  approved_at: '2026-12-28T15:04:00Z',
});

function renderPage() {
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  return render(
    <QueryClientProvider client={qc}>
      <BoardReportPage />
    </QueryClientProvider>,
  );
}

async function openReport() {
  const utils = renderPage();
  await screen.findByText('Synthèse.');
  return utils;
}

describe('BoardReportPage — approval (#1876)', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    svc.list.mockResolvedValue([report()]);
    svc.get.mockResolvedValue(report());
    svc.approve.mockResolvedValue(approved);
  });

  it('asks before approving, naming the period and that the report freezes', async () => {
    await openReport();

    fireEvent.click(screen.getByRole('button', { name: /^Approuver$/ }));

    const dialog = await screen.findByRole('alertdialog');
    expect(within(dialog).getByText('Approuver ce rapport ?')).toBeTruthy();
    expect(within(dialog).getByText('Période : décembre 2026')).toBeTruthy();
    expect(within(dialog).getByText(/ne pourra plus être modifié/)).toBeTruthy();
    expect(svc.approve).not.toHaveBeenCalled();
  });

  it('Cancel leaves the report a draft', async () => {
    await openReport();
    fireEvent.click(screen.getByRole('button', { name: /^Approuver$/ }));
    const dialog = await screen.findByRole('alertdialog');

    fireEvent.click(within(dialog).getByRole('button', { name: 'Annuler' }));

    await waitFor(() => expect(screen.queryByRole('alertdialog')).toBeNull());
    expect(svc.approve).not.toHaveBeenCalled();
    // Still editable: the narrative is a text field and Approve is still offered.
    expect(screen.getByDisplayValue('Synthèse.')).toBeTruthy();
    expect(screen.getByRole('button', { name: /^Approuver$/ })).toBeTruthy();
  });

  it('confirming approves once and shows who approved and when', async () => {
    await openReport();
    fireEvent.click(screen.getByRole('button', { name: /^Approuver$/ }));
    const dialog = await screen.findByRole('alertdialog');

    fireEvent.click(within(dialog).getByRole('button', { name: 'Approuver le rapport' }));

    await waitFor(() => expect(svc.approve).toHaveBeenCalledTimes(1));
    expect(svc.approve).toHaveBeenCalledWith('br-1');
    expect(await screen.findByText(/Approuvé par Awa Ndiaye le 28 déc\.? 2026\./)).toBeTruthy();
    expect(screen.getByText(/ne peut plus être modifié/)).toBeTruthy();
    await waitFor(() => expect(screen.queryByRole('alertdialog')).toBeNull());
    expect(screen.queryByRole('button', { name: /^Approuver$/ })).toBeNull();
  });

  it('a failed approval says so and leaves the draft', async () => {
    svc.approve.mockRejectedValue(new Error('boom'));
    await openReport();
    fireEvent.click(screen.getByRole('button', { name: /^Approuver$/ }));
    const dialog = await screen.findByRole('alertdialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Approuver le rapport' }));

    expect(await screen.findByRole('alert')).toBeTruthy();
    expect(screen.getByText(/Le rapport est toujours un brouillon/)).toBeTruthy();
    expect(screen.getByDisplayValue('Synthèse.')).toBeTruthy();
  });

  it('an approved report without a frozen name still shows the date', async () => {
    const legacy = report({ ...approved, approved_by_name: '' });
    svc.list.mockResolvedValue([legacy]);
    svc.get.mockResolvedValue(legacy);
    renderPage();
    expect(await screen.findByText(/Approuvé le 28 déc\.? 2026\./)).toBeTruthy();
  });

  it('the confirmation dialog has no serious or critical axe violation', async () => {
    await openReport();
    fireEvent.click(screen.getByRole('button', { name: /^Approuver$/ }));
    await screen.findByRole('alertdialog');

    const results = await axe.run(document.body, {
      rules: { 'color-contrast': { enabled: false }, region: { enabled: false } },
    });
    const serious = results.violations.filter(
      (v) => v.impact === 'serious' || v.impact === 'critical',
    );
    expect(serious.map((v) => `${v.id}: ${v.help}`)).toEqual([]);
  });
});
