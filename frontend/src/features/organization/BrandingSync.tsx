// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Applies the organization's accent to every member's interface (#718).
//
// Applied when the SERVER value changes — at sign-in, and right after an
// administrator changes it — not on every refetch, so a member who picks a
// different accent on their own device keeps it until the organization's
// choice changes again. An unset accent leaves the device's choice alone.
//
// Renders nothing; mounted once inside the authenticated layout.

import { useEffect } from 'react';

import { useUIStore } from '../../store/uiStore';
import { isAccentPreset } from '../../shared/accentPresets';
import { useOrganizationBranding } from './useOrganization';

export function BrandingSync() {
  const { data } = useOrganizationBranding();
  const setVariant = useUIStore((s) => s.setVariant);
  const setOrgAccent = useUIStore((s) => s.setOrgAccent);

  useEffect(() => {
    if (!data) return;
    const accent = data.accent || undefined;
    // Read from the store, not a ref: the ref started empty on every load, so
    // the organization's colour came back over the member's own choice (#1333).
    if (accent === useUIStore.getState().orgAccent) return;
    if (isAccentPreset(accent)) setVariant(accent);
    setOrgAccent(accent);
  }, [data, setVariant, setOrgAccent]);

  return null;
}
