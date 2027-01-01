// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { ruleReasonText } from '../ruleReasons';

describe('ruleReasonText', () => {
  it('translates every reason the server can write', () => {
    const go = readFileSync(
      join(process.cwd(), '../backend/internal/domain/vuln_risk_rule.go'),
      'utf8',
    );
    const reasons = [
      ...go.matchAll(/Reason:\s*(?:fmt\.Sprintf\()?"([^"]+)"/g),
      ...go.matchAll(/append\(matched, (?:fmt\.Sprintf\()?"([^"]+)"/g),
    ].map((m) => m[1].replace(/%\.1f/g, '7.5').replace(/%s/g, 'HIGH'));
    expect(reasons.length).toBeGreaterThanOrEqual(11);
    // "CVSS 7.5 ≥ 7.5" reads the same in both languages.
    const words = reasons.filter((r) => !/^CVSS [\d.]+ ≥ [\d.]+$/.test(r));
    expect(words.filter((r) => ruleReasonText(r, 'en') === r)).toEqual([]);
  });

  it('translates the conditions listed in a match', () => {
    expect(
      ruleReasonText(
        "toutes les conditions de la règle sont remplies : rattachée à un actif, CVSS 9.8 ≥ 7.0, criticité de l'actif HIGH ≥ MEDIUM",
        'en',
      ),
    ).toBe(
      'every condition of the rule is met: attached to an asset, CVSS 9.8 ≥ 7.0, asset criticality high, threshold medium',
    );
  });

  it('keeps the French sentence and names the level in French', () => {
    expect(ruleReasonText("criticité de l'actif LOW, inférieure au seuil HIGH", 'fr')).toBe(
      "criticité de l'actif faible, inférieure au seuil élevée",
    );
  });
});
