// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1949: who a plan shows, when its record only half names them.

import { describe, expect, it } from 'vitest';

import { mapMitigation } from '../useMitigations';

type Plan = Parameters<typeof mapMitigation>[0];
const people = (extra: object) =>
  mapMitigation({ id: 'm1', title: 'Restaurer', status: 'PLANNED', ...extra } as Plan, 'fr').people;

describe('the people of a mitigation plan', () => {
  it('uses the old text when nobody is linked, even without the key', () => {
    expect(people({ assignee: 'Awa Diop' })).toEqual([{ name: 'Awa Diop' }]);
  });

  it('names a gone account from the old text', () => {
    expect(people({ assignee_id: 'u1', assignee: 'Awa Diop' })).toMatchObject([
      { id: 'u1', name: 'Awa Diop' },
    ]);
  });

  it('never puts the old text over an account that still has an email', () => {
    const [p] = people({ assignee_id: 'u1', assignee_email: 'ben@x.io', assignee: 'Awa Diop' });
    expect(p).toMatchObject({ id: 'u1', email: 'ben@x.io' });
    expect(p.name).toBeUndefined();
  });
});
