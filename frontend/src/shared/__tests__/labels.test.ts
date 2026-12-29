// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1868 — raw keys ("low", "HIGH", "Server") reached French screens.

import { describe, expect, it } from 'vitest';

import { formatFixed } from '../../i18n/format';
import { assetCriticalityLabel, assetTypeLabel, riskLevelLabel, severityLabel } from '../labels';
import fr from '../../locales/fr.json';

// A plain lookup in the French catalogue, with the caller's fallback.
const t = (key: string, fallback?: string): string => {
  let node: unknown = fr;
  for (const part of key.split('.')) {
    node = node && typeof node === 'object' ? (node as Record<string, unknown>)[part] : undefined;
  }
  return typeof node === 'string' ? node : (fallback ?? key);
};

describe('labels', () => {
  it('translates a risk band whatever its case', () => {
    expect(riskLevelLabel(t, 'low')).toBe('Faible');
    expect(riskLevelLabel(t, 'HIGH')).toBe('Élevé');
  });

  it('translates an asset criticality in the feminine', () => {
    expect(assetCriticalityLabel(t, 'MEDIUM')).toBe('Moyenne');
  });

  it('translates a severity, info included', () => {
    expect(severityLabel(t, 'critical')).toBe('Critique');
    expect(severityLabel(t, 'info')).toBe('Info');
  });

  it('translates an inventory type and passes an unknown one through', () => {
    expect(assetTypeLabel(t, 'Server')).toBe('Serveur');
    expect(assetTypeLabel(t, 'Network')).toBe('Réseau');
    expect(assetTypeLabel(t, 'k8s-node')).toBe('k8s-node');
    expect(riskLevelLabel(t, 'unknown-band')).toBe('unknown-band');
  });
});

describe('formatFixed', () => {
  it('uses the reader decimal separator with fixed places', () => {
    expect(formatFixed('fr', 9.5, 1)).toBe('9,5');
    expect(formatFixed('fr', 0.7, 3)).toBe('0,700');
    expect(formatFixed('en', 0.7, 3)).toBe('0.700');
    expect(formatFixed('fr', Number.NaN, 1)).toBe('—');
  });
});
