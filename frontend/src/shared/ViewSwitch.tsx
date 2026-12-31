// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The switch between the views of one page (#1333): the dashboard and its
// executive view, the inventory and its topology, the assistant and emerging
// risks. Links, not buttons, so each view keeps its address, opens in a new tab
// and works with Back.

import { Link } from 'react-router';

export interface ViewSwitchItem {
  to: string;
  label: string;
  active: boolean;
  testId?: string;
}

export function ViewSwitch({ label, views }: { label: string; views: ViewSwitchItem[] }) {
  if (views.length < 2) return null;
  return (
    <nav aria-label={label} className="inline-flex gap-0.5 p-0.5 rounded-lg bg-surface-3">
      {views.map((v) => (
        <Link
          key={v.to}
          to={v.to}
          aria-current={v.active ? 'page' : undefined}
          data-testid={v.testId}
          className={`h-8 px-3 rounded-md text-[13px] inline-flex items-center whitespace-nowrap transition-colors ${
            v.active
              ? 'bg-surface-2 text-ink font-medium shadow-sm'
              : 'text-ink-soft hover:text-ink'
          }`}
        >
          {v.label}
        </Link>
      ))}
    </nav>
  );
}
