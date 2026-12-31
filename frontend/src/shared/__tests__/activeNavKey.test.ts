// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Which sidebar item a location lights up.

import { describe, expect, it } from 'vitest';
import { ALL_NAV_ITEMS, activeNavKey, navGroupFor, navItemFor } from '../navModel';

const key = (path: string, search = '') => activeNavKey(ALL_NAV_ITEMS, path, search);

describe('activeNavKey', () => {
  it('takes the longest matching path', () => {
    expect(key('/assets/topology')).toBe(key('/assets/topology/x'));
    expect(key('/compliance/evidence')).toBe('evidence');
    expect(key('/compliance/gaps')).toBe('compliance');
  });

  // #1333: one entry lights for a page and all its views; the breadcrumb still
  // names the view.
  it('keeps the page entry lit on its other views', () => {
    expect(key('/', '?view=executive')).toBe('dashboard');
    expect(key('/assets/topology')).toBe('assets');
    expect(navItemFor('/', 'executive')).not.toBe(navItemFor('/', null));
  });

  // #911: the CVE feed moved under Threat Intel and keeps it lit.
  it('lights Threat Intel on its page and on the CVE feed', () => {
    expect(key('/threat-intel')).toBe('cti');
    expect(key('/threat-map')).toBe('cti');
  });

  // #913: the register's ?view=matrix is a display mode, not another item.
  it('keeps the register lit in matrix mode, and the breadcrumb on its group', () => {
    expect(key('/risks', '?view=matrix')).toBe(key('/risks', ''));
    expect(key('/risks', '?view=matrix')).toBe('risks');
    expect(navItemFor('/risks', 'matrix')).toBe(navItemFor('/risks', null));
    expect(navGroupFor('/risks', 'matrix')).toBe(navGroupFor('/risks', null));
    expect(navGroupFor('/risks', 'matrix')).toBeDefined();
  });
});
