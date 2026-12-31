// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// One section of a risk drawer tab (#1967). A tab holds up to five of them, each
// with its own request, so each keeps its own loading, error and empty states,
// and one that cannot render says so without taking the others down.

import type { ReactNode } from 'react';
import { useI18n } from '../../hooks/useI18n';
import { QuietBoundary } from '../../shared/system/QuietBoundary';
import { drawerSectionId, type DrawerSection } from './riskDrawerTarget';

export function DrawerSectionBlock({
  riskId,
  section,
  label,
  ownHeading = false,
  children,
}: {
  riskId: string;
  section: DrawerSection;
  label: string;
  /** The content prints its own heading: the label only names the region. */
  ownHeading?: boolean;
  children: ReactNode;
}) {
  const { t } = useI18n();
  return (
    <section
      id={drawerSectionId(riskId, section)}
      data-testid={`risk-section-${section}`}
      aria-label={label}
      // Focusable by script only: "Open the mitigation plan" moves here.
      tabIndex={-1}
      className="px-5 py-[18px] outline-none focus-visible:outline-solid focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-accent border-t border-border-subtle first:border-t-0"
    >
      {!ownHeading && <h3 className="m-0 mb-2.5 text-[14px] font-medium text-ink">{label}</h3>}
      <QuietBoundary
        fallback={
          <p role="alert" className="m-0 text-[12.5px] text-ink-muted">
            {t('riskRegister.drawer.sectionFailed', { section: label })}
          </p>
        }
      >
        {children}
      </QuietBoundary>
    </section>
  );
}
