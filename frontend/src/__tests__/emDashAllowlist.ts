// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The em dashes that stay. One entry per exact string: `where` is the file under
// `src/` (or `locales/xx.json#key`), `text` is the whole string. Category C is a
// separator in a title, label or definition; anything else needs a `reason`.
// A template literal is written as in the source, `${...}` included.
// Occurrences are counted: `times` is for a string its file holds more than once.
// An entry that matches nothing fails the guard, so remove it with its string.
// See docs/COPY_GUIDE.md.

import type { AllowEntry } from './emDashScanner';

/** Category C entries for one file. */
function labels(where: string, ...texts: string[]): AllowEntry[] {
  return texts.map((text) => ({ where, text, category: 'C' }));
}

export const ALLOWLIST: readonly AllowEntry[] = [
  ...labels(
    'components/layout/AppHeader.tsx',
    '${localeDefinition(next).nativeName} — ${localeDefinition(lang).nativeName}',
  ),
  ...labels(
    'features/action-center/ActionItemRow.tsx',
    '${cta} — ${item.title}',
    "${t('actionCenter.done')} — ${item.title}",
  ),
  ...labels('features/ai/AiAuditReportButton.tsx', 'Rapport d’audit — IA', 'Audit report — AI'),
  ...labels('features/attackSurface/RiskRulePage.tsx', '${s.cve_id} — '),
  ...labels(
    'features/attackSurface/TopologyView.tsx',
    "${t('topology.title')} — ${st.nodes.length}",
  ),
  ...labels(
    'features/automation/DryRunPanel.tsx',
    ' — ',
    'Données réelles — ',
    'Real data — ',
    '⚠ Données simulées — ',
    '⚠ Simulated data — ',
    ' — ${report.failed_action}',
  ),
  ...labels('features/compliance/ControlMappingsSection.tsx', ' — '),
  ...labels(
    'features/compliance/GapAnalysisPage.tsx',
    '${remediate.reference_code} — ${remediate.name}',
  ),
  ...labels('features/dashboard/console/IncidentBanner.tsx', ' — '),
  ...labels(
    'features/dashboard/console/ScoreCard.tsx',
    "${label} — ${t('dashboard.score.notMeasured')}",
  ),
  ...labels('features/entity-drawer/sections/ExposureSection.tsx', '${next.cve_id} — '),
  ...labels('features/governance/AuditIntegrityPanel.tsx', ' — '),
  ...labels(
    'features/governance/GovernancePage.tsx',
    ' — “${d.comment}”',
    'Séquentiel — une étape après l’autre',
    'Sequential — one step after another',
    'Parallèle — toutes les étapes en même temps',
    'Parallel — every step at once',
  ),
  ...labels('features/incidents/PostMortemPanel.tsx', ' — INC-'),
  ...labels(
    'features/onboarding/useActivation.ts',
    "${lang === 'fr' ? 'Étape terminée' : 'Step complete'} — ${i18n(step.label_i18n, lang)}",
  ),
  ...labels('features/risks/ComplianceMappingField.tsx', ' — '),
  ...labels('features/risks/CreateRiskModal.tsx', '— '),
  ...labels('features/risks/LevelPicker.tsx', '${label} ${k} — ${name}'),
  ...labels('features/risks/LifecycleStepper.tsx', ' — '),
  ...labels(
    'features/risks/RiskDrawerSections.tsx',
    'Quantification financière (FAIR/CRQ) — ALE = SLE × ARO ; ROSI = (ALE − ALE résiduel − remédiation) / remédiation.',
    'Financial quantification (FAIR/CRQ) — ALE = SLE × ARO; ROSI = (ALE − residual ALE − remediation) / remediation.',
    'ARO — Fréquence / an',
    'ARO — Frequency / yr',
  ),
  { where: 'features/risks/RiskMatrixPanel.tsx', text: ' — ', times: 2, category: 'C' },
  ...labels('features/vulnerabilities/UnassignedVulnerabilitiesPage.tsx', '${vuln.cve_id} — '),
  ...labels(
    'shared/FieldHelp.tsx',
    'Très improbable — jamais vu dans le secteur',
    'Very unlikely — never seen in the sector',
    'Improbable — arrivé ailleurs, jamais chez vous',
    'Unlikely — happened elsewhere, never here',
    'Possible — une fois tous les deux ou trois ans',
    'Possible — once every two or three years',
    'Probable — au moins une fois par an',
    'Likely — at least once a year',
    'Quasi certain — plusieurs fois par an',
    'Almost certain — several times a year',
    'Négligeable — géré dans la journée, sans coût notable',
    'Negligible — handled same day, no notable cost',
    'Mineur — gêne interne, quelques heures perdues',
    'Minor — internal disruption, a few hours lost',
    'Modéré — clients affectés, coût mesurable',
    'Moderate — customers affected, measurable cost',
    'Majeur — service interrompu, régulateur à informer',
    'Major — service down, regulator to notify',
    'Critique — survie de l’activité, sanction lourde',
    'Critical — business survival, heavy sanction',
    'Faible — bac à sable, aucune donnée réelle',
    'Low — sandbox, no real data',
    'Moyenne — outil interne, contournable',
    'Medium — internal tool, workaround exists',
    'Élevée — utilisé quotidiennement par une équipe',
    'High — used daily by a team',
    'Très élevée — expose des données clients',
    'Very high — exposes customer data',
    'Critique — l’activité s’arrête sans lui',
    'Critical — the business stops without it',
    ' — ',
  ),
  { where: 'shared/OfflineBanner.tsx', text: ' — ', times: 2, category: 'C' },
  ...labels(
    'shared/datatable/ColumnsMenu.tsx',
    '${isHidden ? labels.show : labels.hide} — ${name}',
    '${labels.up} — ${name}',
    '${labels.down} — ${name}',
  ),
  ...labels('shared/ds/RiskMatrix.tsx', '${item.label} — ${labels.band(item.band)}'),
  ...labels('shared/ds/charts/PieChart.tsx', ' — '),
  ...labels(
    'shared/glossary.ts',
    "Common Vulnerabilities and Exposures — l'identifiant public unique d'une faille de sécurité connue (ex. CVE-2021-44228).",
    'Common Vulnerabilities and Exposures — the public unique ID of a known security flaw (e.g. CVE-2021-44228).',
    'Common Vulnerability Scoring System — la note de gravité d’une faille, de 0 (faible) à 10 (critique).',
    'Common Vulnerability Scoring System — a flaw’s severity score, from 0 (low) to 10 (critical).',
    'Known Exploited Vulnerabilities (CISA) — faille dont on sait qu’elle est activement exploitée par des attaquants : à corriger en priorité.',
    'CISA Known Exploited Vulnerabilities — a flaw known to be actively exploited by attackers: patch it first.',
    'Exploit Prediction Scoring System — la probabilité qu’une faille soit exploitée dans les 30 prochains jours.',
    'Exploit Prediction Scoring System — the probability a flaw will be exploited within the next 30 days.',
    'Annualized Loss Expectancy — la perte financière moyenne attendue sur un an pour un risque.',
    'Annualized Loss Expectancy — the average financial loss expected over a year for a risk.',
    'Mean Time To Resolve — le délai moyen pour résoudre un incident.',
    'Mean Time To Resolve — the average time it takes to resolve an incident.',
    'Key Risk Indicator — un indicateur clé qui suit l’évolution du risque.',
    'Key Risk Indicator — a headline metric that tracks how risk is trending.',
  ),
  {
    where: 'shared/uiStrings.ts',
    text: 'Simulations — Risk Digital Twin',
    times: 2,
    category: 'C',
  },
  {
    where: 'locales/en.json#compliance.progressState.unavailableShort',
    text: '— (progress unavailable)',
    reason: 'Category A: the empty-value placeholder, followed by what it stands for.',
  },
  {
    where: 'locales/fr.json#compliance.progressState.unavailableShort',
    text: '— (progression indisponible)',
    reason: 'Category A: the empty-value placeholder, followed by what it stands for.',
  },
  {
    where: 'features/auth/AuthLayout.tsx',
    text: '— ',
    reason: 'The typographic attribution dash in front of the author of a quotation.',
  },
  {
    where: 'features/onboarding/wizard/orgName.ts',
    text: ' — espace',
    reason: 'Not copy: a parser for organisation names created before the suffix was dropped.',
  },
  {
    where: 'features/onboarding/wizard/orgName.ts',
    text: ' — workspace',
    reason: 'Not copy: a parser for organisation names created before the suffix was dropped.',
  },
];
