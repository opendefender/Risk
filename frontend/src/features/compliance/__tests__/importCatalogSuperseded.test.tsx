// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Importing a catalogue whose numbering was corrected (#1893). The server
// refuses the framework holding the old rows; the import goes to a second one.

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

describe('useImportCatalogAsFramework — corrected numbering', () => {
  beforeEach(() => vi.resetAllMocks());

  it('creates a second framework and leaves the old one alone', async () => {
    service.listFrameworks.mockResolvedValue([framework('old', CATALOG.name)]);
    service.importCatalog
      .mockRejectedValueOnce(refusal('catalog_superseded'))
      .mockResolvedValue(RESULT);
    service.createFramework.mockResolvedValue(framework('new', 'ISO/IEC 27005 (2)'));

    const hook = runImport();
    await waitFor(() => expect(hook.current.isSuccess).toBe(true));

    expect(service.createFramework).toHaveBeenCalledWith(
      expect.objectContaining({ name: 'ISO/IEC 27005 (2)', version: '2022' }),
    );
    expect(service.importCatalog.mock.calls.map(([id]) => id)).toEqual(['old', 'new']);
    expect(hook.current.data).toMatchObject({ framework: { id: 'new' }, separate: true });
  });

  it('reuses the second framework on the next import', async () => {
    service.listFrameworks.mockResolvedValue([
      framework('old', CATALOG.name),
      framework('new', 'ISO/IEC 27005 (2)'),
    ]);
    service.importCatalog
      .mockRejectedValueOnce(refusal('catalog_superseded'))
      .mockResolvedValue(RESULT);

    const hook = runImport();
    await waitFor(() => expect(hook.current.isSuccess).toBe(true));

    expect(service.createFramework).not.toHaveBeenCalled();
    expect(hook.current.data).toMatchObject({ framework: { id: 'new' }, separate: true });
  });

  it('reuses the empty framework left by an import that failed', async () => {
    service.listFrameworks.mockResolvedValue([
      framework('old', CATALOG.name),
      { ...framework('empty', 'ISO/IEC 27005 (2)'), catalog_key: '' },
    ]);
    service.importCatalog
      .mockRejectedValueOnce(refusal('catalog_superseded'))
      .mockResolvedValue(RESULT);

    const hook = runImport();
    await waitFor(() => expect(hook.current.isSuccess).toBe(true));

    expect(service.createFramework).not.toHaveBeenCalled();
    expect(hook.current.data).toMatchObject({ framework: { id: 'empty' } });
  });

  it('is never replayed, even when the app retries mutations', async () => {
    service.listFrameworks.mockResolvedValue([]);
    service.createFramework.mockResolvedValue(framework('new', CATALOG.name));
    service.importCatalog.mockRejectedValue(new Error('network'));

    const hook = runImport(3);
    await waitFor(() => expect(hook.current.isError).toBe(true));

    expect(service.createFramework).toHaveBeenCalledTimes(1);
  });

  it('does not work around any other refusal', async () => {
    service.listFrameworks.mockResolvedValue([framework('old', CATALOG.name)]);
    service.importCatalog.mockRejectedValue(refusal('catalog_mismatch'));

    const hook = runImport();
    await waitFor(() => expect(hook.current.isError).toBe(true));

    expect(service.createFramework).not.toHaveBeenCalled();
    expect(service.importCatalog).toHaveBeenCalledTimes(1);
  });
});
