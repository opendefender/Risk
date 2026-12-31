// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// `/risks?focus=<id>&tab=<name>` named the tabs of the older drawers. Five tabs
// hold all of that content now, so each old name lands on the tab that holds it,
// with the section to bring into view (#913, #1967).

import { describe, expect, it } from 'vitest';
import { DRAWER_TABS, resolveDrawerTarget } from '../riskDrawerTarget';

describe('resolveDrawerTarget', () => {
  it('has five tabs, in reading order', () => {
    expect([...DRAWER_TABS]).toEqual(['overview', 'treatment', 'score', 'context', 'history']);
  });

  it.each([
    ['overview', 'overview', undefined],
    ['details', 'overview', undefined],
    ['treatment', 'treatment', undefined],
    ['lifecycle', 'treatment', 'lifecycle'],
    ['miti', 'treatment', 'miti'],
    ['mitigations', 'treatment', 'miti'],
    ['ai', 'treatment', 'ai'],
    ['score', 'score', 'score'],
    ['smart', 'score', 'smart'],
    ['financial', 'score', 'financial'],
    ['context', 'context', undefined],
    ['ownership', 'context', 'ownership'],
    ['cti', 'context', 'cti'],
    ['history', 'history', undefined],
    ['timeline', 'history', undefined],
    ['CTI', 'context', 'cti'],
    [' Timeline ', 'history', undefined],
    ['whatever', 'overview', undefined],
    [null, 'overview', undefined],
    [undefined, 'overview', undefined],
  ])('sends %s to %s / %s', (name, tab, section) => {
    expect(resolveDrawerTarget(name)).toEqual(section ? { tab, section } : { tab });
  });
});
