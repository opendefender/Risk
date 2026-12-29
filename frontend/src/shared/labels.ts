// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Words for the raw keys the API sends (#1868). A French screen printed "low",
// "HIGH" or "Server" wherever a component rendered the stored value directly;
// these helpers are the one place that turns such a key into the reader's word,
// and fall back to the key itself (never to an empty string) for a value the
// catalogue does not know, such as a scanner's free-text asset type.

type Translate = (key: string, defaultValue?: string) => string;

const LEVELS = ['critical', 'high', 'medium', 'low'] as const;

function knownLevel(level: string | null | undefined): string | null {
  const k = (level ?? '').trim().toLowerCase();
  return (LEVELS as readonly string[]).includes(k) ? k : null;
}

/** A risk band: "critical" / "HIGH" → "Critique" / "Élevé". */
export function riskLevelLabel(t: Translate, level: string | null | undefined): string {
  const k = knownLevel(level);
  return k ? t(`risks.band.${k}`, level ?? '') : (level ?? '');
}

/** An asset's business criticality: "HIGH" → "Élevée" (feminine, la criticité). */
export function assetCriticalityLabel(t: Translate, level: string | null | undefined): string {
  const k = knownLevel(level);
  return k ? t(`inventory.crit.${k}`, level ?? '') : (level ?? '');
}

/** A finding's severity: "high" → "Élevée". */
export function severityLabel(t: Translate, severity: string | null | undefined): string {
  const k = (severity ?? '').trim().toLowerCase();
  return k === 'info' || knownLevel(k) ? t(`vulns.sev.${k}`, severity ?? '') : (severity ?? '');
}

/** An inventory type: "Server" → "Serveur". Unknown scanner types pass through. */
export function assetTypeLabel(t: Translate, type: string | null | undefined): string {
  if (!type) return '';
  return t(`assets.typeLabel.${type}`, type);
}
