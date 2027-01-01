// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Text as people type it: no case, no accents. "parametres" finds "Paramètres".

export function foldText(s: string): string {
  return s
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase();
}

/** True when every word typed is found in one of the texts, in any order. */
export function matchesText(query: string, texts: readonly string[]): boolean {
  const words = foldText(query).split(/\s+/).filter(Boolean);
  const folded = texts.map(foldText);
  return words.every((word) => folded.some((text) => text.includes(word)));
}
