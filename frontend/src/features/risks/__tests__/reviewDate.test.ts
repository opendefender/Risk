// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest';
import { firstReviewDay, fromDay, toDay } from '../reviewDate';

describe('the review day', () => {
  it('is the same day once stored and read back', () => {
    expect(toDay(fromDay('2027-03-01'))).toBe('2027-03-01');
  });
  it('refuses what is not a day', () => {
    expect(fromDay('')).toBeNull();
    expect(fromDay('2027-02-31')).toBeNull();
    expect(toDay('nope')).toBe('');
    expect(toDay(null)).toBe('');
  });
  it('starts tomorrow, across a year end', () => {
    expect(firstReviewDay(new Date(2026, 11, 31, 23, 30))).toBe('2027-01-01');
  });
});
