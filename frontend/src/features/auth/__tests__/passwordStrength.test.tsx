// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// #1868: no "Très faible" before a real score has been computed.

import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';

vi.mock('../authService', () => ({
  // Never answers: the verdict stays pending.
  checkPassword: () => new Promise<never>(() => {}),
  reasonText: () => '',
}));

import { PasswordStrength } from '../PasswordStrength';
import { authCopy } from '../authStrings';

describe('PasswordStrength', () => {
  it('does not claim "very weak" while the score is still pending', () => {
    render(<PasswordStrength password="a" />);
    const copy = authCopy('fr');
    expect(screen.queryByText(new RegExp(copy.strength0, 'i'))).not.toBeInTheDocument();
    expect(screen.getByText(copy.strengthChecking)).toBeInTheDocument();
  });
});
