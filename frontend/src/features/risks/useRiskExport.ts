// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The one way to export risks as CSV: the register's "Export view" and the
// reports page's card both land here, so the two files cannot differ (#2017).

import { useCallback, useEffect, useRef, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { useI18n } from '../../hooks/useI18n';
import { mayExport } from '../../lib/exportGate';
import { exportRisksCsv, type RiskCsvContext } from './riskExport';
import { mapRisk, type UiRisk } from './riskMap';
import { riskRegisterService } from './riskRegisterService';
import { loadRegisterMoney, type RegisterMoney } from './useRiskRegisterData';

/** `cancelled`: the page was left, an export was already running, or exports wait
 *  for a confirmed address (#1869; the gate has told the reader). */
export type ExportOutcome = 'done' | 'empty' | 'failed' | 'cancelled';

export function useRiskExport() {
  const { t, locale } = useI18n();
  const qc = useQueryClient();
  const [exporting, setExporting] = useState(false);
  // Leaving the page abandons an export in flight: its requests are cancelled,
  // and a cancellation is not an error to report.
  const inFlight = useRef<AbortController | null>(null);
  useEffect(() => () => inFlight.current?.abort(), []);

  const exportRows = useCallback(
    (rows: readonly UiRisk[], filename: string, money: RegisterMoney): ExportOutcome => {
      if (!mayExport()) return 'cancelled';
      if (rows.length === 0) {
        toast.info(t('riskRegister.export.empty'));
        return 'empty';
      }
      const ctx: RiskCsvContext = { locale, money, label: (key, p) => t(key, p) };
      const n = exportRisksCsv(rows, ctx, filename);
      toast.success(t('riskRegister.export.done', { count: n }));
      return 'done';
    },
    [locale, t],
  );

  /**
   * Writes EVERY risk matching `params`, not a page: the list API is read 100
   * rows at a time until its total. The caller says a failure, in its own place.
   */
  const exportAll = useCallback(
    async (params: Record<string, string | number>, filename: string): Promise<ExportOutcome> => {
      if (inFlight.current || !mayExport()) return 'cancelled';
      const controller = new AbortController();
      inFlight.current = controller;
      setExporting(true);
      try {
        const [all, money] = await Promise.all([
          riskRegisterService.listAll(params, undefined, controller.signal),
          loadRegisterMoney(qc),
        ]);
        if (controller.signal.aborted) return 'cancelled';
        return exportRows(
          all.map((r) => mapRisk(r, locale)),
          filename,
          money,
        );
      } catch {
        if (controller.signal.aborted) return 'cancelled';
        // One read failed: stop the other, or a retry would run beside it.
        controller.abort();
        setExporting(false);
        return 'failed';
      } finally {
        inFlight.current = null;
        if (!controller.signal.aborted) setExporting(false);
      }
    },
    [exportRows, locale, qc],
  );

  return { exporting, exportAll, exportRows };
}
