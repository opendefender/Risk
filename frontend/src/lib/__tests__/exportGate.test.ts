// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { afterEach, describe, expect, it, vi } from 'vitest';

import { mayExport, setExportGate } from '../exportGate';

afterEach(() => setExportGate(null));

describe('mayExport (#1869)', () => {
  it('allows when nothing is wired or the address is confirmed', () => {
    expect(mayExport()).toBe(true);
    const explain = vi.fn();
    setExportGate({ blocked: () => false, explain });
    expect(mayExport()).toBe(true);
    expect(explain).not.toHaveBeenCalled();
  });

  it('refuses and says why while the address waits for its confirmation', () => {
    const explain = vi.fn();
    setExportGate({ blocked: () => true, explain });
    expect(mayExport()).toBe(false);
    expect(explain).toHaveBeenCalledTimes(1);
  });
});

/**
 * Every file built in the browser from the organisation's rows asks first. A new
 * one that forgets to is caught here.
 */
describe('browser-side exports', () => {
  const sources = import.meta.glob<string>('../../{features,shared}/**/*.{ts,tsx}', {
    query: '?raw',
    import: 'default',
    eager: true,
  });
  it('all go through mayExport', () => {
    const exporters = Object.entries(sources).filter(
      ([path, code]) =>
        !path.includes('__tests__') &&
        /(?<!function )\b(exportRisksCsv|exportIncidentsCsv|exportRowsToCsv|exportRisks|downloadSvg|downloadPng)\(/.test(
          code,
        ),
    );
    expect(exporters.length).toBeGreaterThanOrEqual(5);
    for (const [path, code] of exporters) expect(code, path).toContain('mayExport()');
  });
});
