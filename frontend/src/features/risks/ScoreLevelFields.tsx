// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Probability and impact as the same five levels everywhere a risk is entered:
// creation, edition, onboarding. The panel uses the same picker (#1966).
//
// Picking a level writes the middle of its range (riskLevels.ts). A value that
// nobody touches is not rewritten: 0.62 stays 0.62, shown as level 4.
// Nothing here is the score: it stays P x I x AssetCriticality, server-side.

import type { ReactNode } from 'react';
import { useI18n } from '../../hooks/useI18n';
import { LevelPicker } from './LevelPicker';
import { formatImpact, formatProbability } from './riskFormat';
import {
  LEVELS,
  impactForLevel,
  impactLevel,
  probabilityForLevel,
  probabilityLevel,
} from './riskLevels';

interface ScoreLevelFieldsProps {
  /** Prefix of the test ids ("create-risk" gives "create-risk-impact-3"). */
  idPrefix: string;
  probability: number;
  impact: number;
  onProbability: (value: number) => void;
  onImpact: (value: number) => void;
  /** Contextual help, right of the label. */
  probabilityHelp?: ReactNode;
  impactHelp?: ReactNode;
  disabled?: boolean;
  className?: string;
}

export function ScoreLevelFields({
  idPrefix,
  probability,
  impact,
  onProbability,
  onImpact,
  probabilityHelp,
  impactHelp,
  disabled = false,
  className = 'grid grid-cols-1 gap-3 sm:grid-cols-2',
}: ScoreLevelFieldsProps) {
  const { t, locale } = useI18n();
  return (
    <div className={className}>
      <LevelPicker
        label={t('risks.probability')}
        level={probabilityLevel(probability)}
        levelNames={LEVELS.map((k) => t(`risks.level.probability.${k}`))}
        exact={formatProbability(locale, probability)}
        onPick={(k) => onProbability(probabilityForLevel(k))}
        help={probabilityHelp}
        disabled={disabled}
        testId={`${idPrefix}-probability`}
      />
      <LevelPicker
        label={t('risks.impact')}
        level={impactLevel(impact)}
        levelNames={LEVELS.map((k) => t(`risks.level.impact.${k}`))}
        exact={formatImpact(locale, impact)}
        onPick={(k) => onImpact(impactForLevel(k))}
        help={impactHelp}
        disabled={disabled}
        testId={`${idPrefix}-impact`}
      />
    </div>
  );
}
