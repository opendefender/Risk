// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Which statements of a risk model can still be ticked (#1781).

import type { StarterRiskOffer } from '../../services/activationService';

export function openStarterKeys(offer: StarterRiskOffer | undefined): string[] {
  return (offer?.risks ?? []).filter((r) => !r.already_added).map((r) => r.key);
}
