// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, it, expect } from 'vitest';

import { frameworkShortNames } from '../frameworkShortNames';

describe('frameworkShortNames', () => {
  it('shortens names that stay distinct', () => {
    expect(
      frameworkShortNames([
        'ISO/IEC 27001:2022',
        'NIST CSF 2.0',
        'COBAC (CEMAC) — Contrôle interne',
      ]),
    ).toEqual(['ISO 27001', 'NIST CSF', 'COBAC (CEMAC)']);
  });

  it('tells the two COBAC regulations apart (#1892)', () => {
    expect(
      frameworkShortNames([
        'COBAC (CEMAC) — Contrôle interne',
        'ISO/IEC 27001:2022',
        'COBAC (CEMAC) — Risque informatique',
      ]),
    ).toEqual(['COBAC — Contrôle interne', 'ISO 27001', 'COBAC — Risque informatique']);
  });
});
