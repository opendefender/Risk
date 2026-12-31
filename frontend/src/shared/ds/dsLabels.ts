// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: Apache-2.0

/**
 * The words the design system says on its own: retry, close, required…
 *
 * Same arrangement as listboxLabels.ts: this directory is Apache-2.0 and may
 * not import the AGPL i18n hook, so the app provides the strings once, in the
 * user's language, at its root (shared/ListboxI18n.tsx). A prop passed by a
 * screen still wins. Outside the provider the English defaults apply.
 */

import { createContext, useContext } from 'react';

export interface DsLabels {
  retry: string;
  close: string;
  loading: string;
  /** Read out after the label of a required field. */
  required: string;
  technicalDetail: string;
  learnMore: string;
  /** Column heading of a radar chart's text table. */
  axis: string;
  noAccess: string;
  /** Followed by what was being opened. */
  noAccessTo: string;
  noPermission: string;
  /** Followed by the name of the permission. */
  askAdmin: string;
  commandPlaceholder: string;
  commandEmpty: string;
}

export const DEFAULT_DS_LABELS: DsLabels = {
  retry: 'Retry',
  close: 'Close',
  loading: 'Loading…',
  required: '(required)',
  technicalDetail: 'Technical detail',
  learnMore: 'Learn more',
  axis: 'Axis',
  noAccess: 'You do not have access',
  noAccessTo: 'You do not have access to',
  noPermission: 'Your role does not include this permission.',
  askAdmin: 'Ask an administrator for',
  commandPlaceholder: 'Type a command or search…',
  commandEmpty: 'No results',
};

export const DsLabelsContext = createContext<DsLabels>(DEFAULT_DS_LABELS);

export const useDsLabels = (): DsLabels => useContext(DsLabelsContext);
