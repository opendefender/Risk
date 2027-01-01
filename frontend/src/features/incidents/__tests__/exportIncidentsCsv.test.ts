// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The incident export goes through the shared CSV exporter, formula guard
// included (#2023).

import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { api } from '../../../lib/api';
import { exportIncidentsCsv, type Incident } from '../incidentService';

vi.mock('../../../lib/api', () => ({ api: { get: vi.fn() } }));

const HEADER =
  'id,title,type,severity,status,source,reported_by,reported_by_name,assigned_to,resolution,created_at,resolved_at';

const incident = (over: Partial<Incident>): Incident => ({
  id: 7,
  tenant_id: 't1',
  title: 'Phishing',
  description: '',
  incident_type: 'phishing',
  severity: 'high',
  status: 'open',
  source: 'manual',
  reported_by: 'u1',
  origin: 'manual',
  created_at: '2027-01-01T08:00:00Z',
  updated_at: '2027-01-01T08:00:00Z',
  ...over,
});

let blob: Blob | undefined;

beforeEach(() => {
  blob = undefined;
  vi.stubGlobal(
    'URL',
    Object.assign(URL, {
      createObjectURL: vi.fn((b: Blob) => {
        blob = b;
        return 'blob:test';
      }),
      revokeObjectURL: vi.fn(),
    }),
  );
  vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => undefined);
});

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

/** jsdom has no Blob.text(). FileReader decodes UTF-8 and drops the BOM. */
function readBlob(b: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result));
    reader.onerror = () => reject(reader.error);
    reader.readAsText(b);
  });
}

async function exported(incidents: Incident[] | null): Promise<{ count: number; text: string }> {
  vi.mocked(api.get).mockResolvedValue({ data: { incidents, total: 0, limit: 1000, offset: 0 } });
  const count = await exportIncidentsCsv({ status: 'open' });
  return { count, text: await readBlob(blob!) };
}

describe('exportIncidentsCsv', () => {
  it('neutralises an incident title that starts with =', async () => {
    const { text } = await exported([incident({ title: '=1+1' })]);
    expect(text.split('\n')[1]).toMatch(/^7,'=1\+1,phishing,/);
  });

  it('neutralises a formula after a semicolon in the resolution', async () => {
    const { text } = await exported([incident({ resolution: 'x;=1+1;y' })]);
    expect(text).toContain('"x;\'=1+1;y"');
  });

  it('keeps its columns, its filter and its row count', async () => {
    const { count, text } = await exported([incident({}), incident({ id: 8 })]);
    expect(count).toBe(2);
    expect(text.split('\n')).toEqual([
      HEADER,
      '7,Phishing,phishing,high,open,manual,u1,,,,2027-01-01T08:00:00Z,',
      '8,Phishing,phishing,high,open,manual,u1,,,,2027-01-01T08:00:00Z,',
    ]);
    expect(api.get).toHaveBeenCalledWith('/incidents', {
      params: { status: 'open', limit: 1000 },
    });
  });

  it('writes the header alone when there is no incident', async () => {
    const { count, text } = await exported(null);
    expect(count).toBe(0);
    expect(text.trim()).toBe(HEADER);
  });
});
