// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
// This program is free software: you can redistribute it and/or modify it under
// the terms of the GNU Affero General Public License v3.0 (see LICENSE).
//
// Probability and impact as the frozen Score Engine reads them: P in 0.0-1.0,
// I in 0.0-10.0 (see CLAUDE.md). The create and the edit modals share this
// component so that a risk is entered and edited on the very same scales.
// Nothing here is the score: it stays P x I x AssetCriticality, server-side.

import type { InputHTMLAttributes, ReactNode } from 'react';
import { useI18n } from '../../hooks/useI18n';

interface ScoreRangeFieldsProps {
  /** Prefix of the input ids ("edit-risk" gives "edit-risk-impact"). */
  idPrefix: string;
  probability: number | undefined;
  impact: number | undefined;
  /** Spread of react-hook-form's register('probability', { valueAsNumber: true }). */
  probabilityProps: InputHTMLAttributes<HTMLInputElement>;
  /** Spread of react-hook-form's register('impact', { valueAsNumber: true }). */
  impactProps: InputHTMLAttributes<HTMLInputElement>;
  probabilityLabel: string;
  impactLabel: string;
  probabilityError?: string;
  impactError?: string;
  /** Contextual help, right of the label. */
  probabilityHelp?: ReactNode;
  impactHelp?: ReactNode;
  disabled?: boolean;
}

const LABEL = 'text-xs font-medium text-fg-secondary uppercase tracking-wider';

export function ScoreRangeFields({
  idPrefix,
  probability,
  impact,
  probabilityProps,
  impactProps,
  probabilityLabel,
  impactLabel,
  probabilityError,
  impactError,
  probabilityHelp,
  impactHelp,
  disabled = false,
}: ScoreRangeFieldsProps) {
  // The reader's decimal separator: "0,50", not "0.50", on a French form (#1868).
  const { fmt } = useI18n();
  const impactText = fmt.fixed(impact ?? 0, 1);
  const probabilityText = fmt.fixed(probability ?? 0, 2);
  return (
    <div className="grid grid-cols-2 gap-4 pt-2">
      <div className="space-y-1.5">
        <div className="flex items-center gap-1.5">
          <label htmlFor={`${idPrefix}-impact`} className={LABEL}>
            {impactLabel} (0 – 10)
          </label>
          {impactHelp}
        </div>
        {/* The visible value sits in a separate row below, which is read as
            loose text rather than as the slider's value. */}
        <input
          id={`${idPrefix}-impact`}
          type="range"
          min={0}
          max={10}
          step={0.5}
          disabled={disabled}
          aria-valuetext={impactText}
          {...impactProps}
          className="w-full"
        />
        <div className="flex items-center justify-between text-xs text-fg-secondary">
          <span>0</span>
          <span className="font-semibold text-fg-primary">{impactText}</span>
          <span>10</span>
        </div>
        {impactError && <p className="text-xs text-danger-text mt-1">{impactError}</p>}
      </div>

      <div className="space-y-1.5">
        <div className="flex items-center gap-1.5">
          <label htmlFor={`${idPrefix}-probability`} className={LABEL}>
            {probabilityLabel} (0 – 1)
          </label>
          {probabilityHelp}
        </div>
        <input
          id={`${idPrefix}-probability`}
          type="range"
          min={0}
          max={1}
          step={0.05}
          disabled={disabled}
          aria-valuetext={probabilityText}
          {...probabilityProps}
          className="w-full"
        />
        <div className="flex items-center justify-between text-xs text-fg-secondary">
          <span>0</span>
          <span className="font-semibold text-fg-primary">{probabilityText}</span>
          <span>1</span>
        </div>
        {probabilityError && <p className="text-xs text-danger-text mt-1">{probabilityError}</p>}
      </div>
    </div>
  );
}
