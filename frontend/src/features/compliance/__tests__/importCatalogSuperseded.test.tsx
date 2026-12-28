// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// One framework per catalogue (#1893): an import never creates a second one, even
// when the first was renamed or its numbering was corrected.

import { describe, it, expect, vi, beforeEach } from 'vitest';
import type { ReactNode } from 'react';
import { renderHook, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { AxiosError, type AxiosResponse } from 'axios';

vi.mock('../../../services/complianceService', () => ({
  complianceService: { listFrameworks: vi.fn(), createFramework: vi.fn(), importCatalog: vi.fn() },
}));

import { complianceService } from '../../../services/complianceService';
import type { ComplianceCatalogSummary, ComplianceFramework } from '../../../types/compliance';
import { useImportCatalogAsFramework } from '../useCompliance';

const service = vi.mocked(complianceService);

const CATALOG: ComplianceCatalogSummary = {
  key: 'iso27005-2022',
  name: 'ISO/IEC 27005',
  version: '2022',
  available: true,
  control_count: 28,
  review: { status: 'unreviewed', date: '', reviewer: '', sources: [], gaps: [] },
};
const RESULT = { imported: 28, skipped: 0, total: 28, skipped_codes: [] };

function framework(id: string, name: string): ComplianceFramework {
  return {
    id,
    name,
    tenant_id: 't',
    version: '2022',
    catalog_key: CATALOG.key,
    catalog_version: '2022',
    catalog_revision: '',
    created_at: '',
    updated_at: '',
  };
}

function refusal(code: string): AxiosError {
  return new AxiosError('conflict', '409', undefined, undefined, {
    status: 409,
    data: { error: 'refused', code },
  } as AxiosResponse);
}

function runImport(retry: number | false = false) {
  const client = new QueryClient({ defaultOptions: { mutations: { retry, retryDelay: 0 } } });
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
  const { result } = renderHook(() => useImportCatalogAsFramework(), { wrapper });
  result.current.mutate(CATALOG);
  return result;
}

describe('useImportCatalogAsFramework — no duplicate framework', () => {
  beforeEach(() => vi.resetAllMocks());

  it('updates the framework that holds the catalogue, even renamed', async () => {
    service.listFrameworks.mockResolvedValue([
      { ...framework('empty', CATALOG.name), catalog_key: '' },
      framework('held', 'Notre gestion des risques'),
    ]);
    service.importCatalog.mockResolvedValue(RESULT);

    const hook = runImport();
    await waitFor(() => expect(hook.current.isSuccess).toBe(true));

    expect(service.createFramework).not.toHaveBeenCalled();
    expect(service.importCatalog.mock.calls.map(([id]) => id)).toEqual(['held']);
  });

  it('reuses the empty framework left by an import that failed', async () => {
    service.listFrameworks.mockResolvedValue([
      { ...framework('empty', CATALOG.name), catalog_key: '' },
    ]);
    service.importCatalog.mockResolvedValue(RESULT);

    const hook = runImport();
    await waitFor(() => expect(hook.current.isSuccess).toBe(true));

    expect(service.createFramework).not.toHaveBeenCalled();
    expect(hook.current.data).toMatchObject({ framework: { id: 'empty' } });
  });

  it('creates one framework on a first import and is never replayed', async () => {
    service.listFrameworks.mockResolvedValue([]);
    service.createFramework.mockResolvedValue(framework('new', CATALOG.name));
    service.importCatalog.mockRejectedValue(new Error('network'));

    const hook = runImport(3);
    await waitFor(() => expect(hook.current.isError).toBe(true));

    expect(service.createFramework).toHaveBeenCalledTimes(1);
  });

  it('never works around a refusal', async () => {
    service.listFrameworks.mockResolvedValue([framework('old', CATALOG.name)]);
    service.importCatalog.mockRejectedValue(refusal('catalog_renumbering_blocked'));

    const hook = runImport();
    await waitFor(() => expect(hook.current.isError).toBe(true));

    expect(service.createFramework).not.toHaveBeenCalled();
    expect(service.importCatalog).toHaveBeenCalledTimes(1);
  });
});
