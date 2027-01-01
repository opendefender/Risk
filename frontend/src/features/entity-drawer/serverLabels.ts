// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// The record panel's words, in the reader's language (#965, #1989).
//
// GET /entities/:type/:id sends its labels, statuses, groups and actions in
// English (internal/application/entity). English readers see them as they are;
// this table gives the French. A text missing here is shown as the server sent
// it, never blank. serverLabels.test.ts reads the Go sources and fails when a
// label is added there without its French.

import type { LocaleCode } from '../../i18n/locales';
import type { EntityType } from './types';

export const FRENCH: Record<string, string> = {
  // Types and relation groups
  Asset: 'Actif',
  Assets: 'Actifs',
  Risk: 'Risque',
  Risks: 'Risques',
  Vulnerability: 'Vulnérabilité',
  Vulnerabilities: 'Vulnérabilités',
  Finding: 'Constat',
  Findings: 'Constats',
  Control: 'Contrôle',
  Controls: 'Contrôles',
  'Controls answered': 'Contrôles couverts',
  Incident: 'Incident',
  Incidents: 'Incidents',
  Vendor: 'Fournisseur',
  Evidence: 'Preuve',
  Dependencies: 'Dépendances',
  Mitigations: 'Mitigations',
  // Levels
  Critical: 'Critique',
  High: 'Élevé',
  Medium: 'Moyen',
  Low: 'Faible',
  Info: 'Info',
  // Statuses
  Draft: 'Brouillon',
  Open: 'Ouvert',
  'In progress': 'En cours',
  Mitigated: 'Atténué',
  Accepted: 'Accepté',
  Closed: 'Fermé',
  Implemented: 'Implémenté',
  'Not implemented': 'Non implémenté',
  'Not applicable': 'Non applicable',
  Triaged: 'Trié',
  'In remediation': 'En correction',
  Remediated: 'Corrigé',
  'Risk accepted': 'Risque accepté',
  'False positive': 'Faux positif',
  Investigating: 'En investigation',
  Resolved: 'Résolu',
  Valid: 'Valide',
  'Expiring soon': 'Expire bientôt',
  Expired: 'Expiré',
  Rejected: 'Rejeté',
  Pending: 'En attente',
  'Pending review': 'En attente de revue',
  Done: 'Terminé',
  'In review': 'En revue',
  Planned: 'Planifié',
  Identified: 'Identifié',
  Assessed: 'Évalué',
  'Treatment planned': 'Traitement planifié',
  'In treatment': 'En traitement',
  'Residual accepted': 'Résiduel accepté',
  Reopened: 'Rouvert',
  Yes: 'Oui',
  No: 'Non',
  // Scores
  Score: 'Score',
  'Risk score': 'Score de risque',
  'Smart score': 'SmartScore',
  Priority: 'Priorité',
  'Business criticality': 'Criticité métier',
  'Asset criticality factor (Score Engine)': "Facteur de criticité de l'actif (Score Engine)",
  'Score Engine: probability × impact × asset criticality':
    "Score Engine : probabilité × impact × criticité de l'actif",
  'no criticality set on this asset': "aucune criticité n'est définie sur cet actif",
  'a control has an implementation status, not a score':
    "un contrôle a un statut d'implémentation, pas de score",
  'evidence carries a review verdict and a freshness state, not a score':
    'une preuve a un avis de revue et une date de validité, pas de score',
  'an incident carries a severity band, not a score': 'un incident a une sévérité, pas de score',
  'this risk has not been scored yet': "ce risque n'a pas encore de score",
  'this finding has not been prioritised yet': "ce constat n'a pas encore de priorité",
  // Fields
  Type: 'Type',
  Category: 'Catégorie',
  Owner: 'Responsable',
  Source: 'Source',
  'External ID': 'Identifiant externe',
  'Cloud resource': 'Ressource cloud',
  Hostnames: "Noms d'hôte",
  'IP addresses': 'Adresses IP',
  'Software (CPE)': 'Logiciels (CPE)',
  Framework: 'Référentiel',
  Reference: 'Référence',
  'Source citation': 'Texte source',
  Description: 'Description',
  'Covering evidence': 'Preuves associées',
  'Artifact type': 'Type de preuve',
  Review: 'Revue',
  'Review note': 'Note de revue',
  Provenance: 'Provenance',
  'Provenance detail': 'Détail de la provenance',
  File: 'Fichier',
  'System of record': "Système d'origine",
  Collected: 'Collecte',
  'Valid until': "Valide jusqu'au",
  'Days until expiry': "Jours avant l'expiration",
  'Reported by': 'Signalé par',
  'External reference': 'Référence externe',
  Origin: 'Origine',
  'Opened by rule': 'Ouvert par la règle',
  'Origin detail': "Détail de l'origine",
  Resolution: 'Résolution',
  Lifecycle: 'Cycle de vie',
  Probability: 'Probabilité',
  Impact: 'Impact',
  Tags: 'Étiquettes',
  Assignee: 'Assigné à',
  Reviewer: 'Relecteur',
  'Annualised loss expectancy': 'Perte annuelle attendue (ALE)',
  'Single loss expectancy': 'Perte par événement (SLE)',
  CVSS: 'CVSS',
  'CVSS vector': 'Vecteur CVSS',
  'Priority tier': 'Niveau de priorité',
  EPSS: 'EPSS',
  'CISA known-exploited': 'Exploitée, selon la CISA',
  'Exploit maturity': "Maturité de l'exploit",
  'Affected asset': 'Actif concerné',
  'Affected assets': 'Actifs concernés',
  'Source reference': 'Référence de la source',
  Remediation: 'Correction',
  Ticket: 'Ticket',
  // Actions
  Edit: 'Modifier',
  Update: 'Mettre à jour',
  Delete: 'Supprimer',
  Download: 'Télécharger',
  'Add dependency': 'Ajouter une dépendance',
  'Create risk': 'Créer un risque',
  'Update status': 'Changer le statut',
  'Change status': 'Changer le statut',
  'Attach evidence': 'Joindre une preuve',
  'Link a control': 'Lier un contrôle',
  'Record review': 'Enregistrer la revue',
  'Add action': 'Ajouter une action',
  'Post-mortem': 'Post-mortem',
  'Change lifecycle state': "Changer l'étape",
  'Mark reviewed': 'Marquer comme revu',
  'Create mitigation': 'Créer une mitigation',
  'Open ticket': 'Ouvrir un ticket',
  // Values of the badge fields
  Manual: 'Manuel',
  'Cti auto': 'Veille des menaces',
  'Scan auto': 'Scan',
  Import: 'Import',
  Ai: 'IA',
  Starter: 'Modèle de départ',
  Scanner: 'Scanner',
  Agent: 'Agent',
  Automation: 'Automatisation',
  Integration: 'Intégration',
  Cti: 'Veille des menaces',
  Document: 'Document',
  Capture: "Capture d'écran",
  Configuration: 'Configuration',
  Attestation: 'Attestation',
  Log: 'Journal',
  Breach: 'Violation de données',
  Attack: 'Attaque',
  'Data loss': 'Perte de données',
  Phishing: 'Hameçonnage',
  Malware: 'Logiciel malveillant',
  Unspecified: 'Autre',
  'Unauthorized access': 'Accès non autorisé',
  'System failure': 'Panne système',
  'Security breach': 'Violation de sécurité',
  Internal: 'Interne',
  External: 'Externe',
  'Third party': 'Tiers',
  Server: 'Serveur',
  Workstation: 'Poste de travail',
  Laptop: 'Ordinateur portable',
  Application: 'Application',
  Database: 'Base de données',
  Network: 'Réseau',
  VM: 'VM',
  SaaS: 'SaaS',
  Container: 'Conteneur',
  Storage: 'Stockage',
  Function: 'Fonction',
  Identity: 'Identité',
  Repository: 'Dépôt de code',
  Unknown: 'Inconnu',
  Other: 'Autre',
  // Exploit maturity
  None: 'Aucune',
  'Proof of concept': 'Preuve de concept',
  Functional: 'Exploit fonctionnel',
};

/** "criticité", "vulnérabilité", "preuve", "mitigation" are feminine. */
const FRENCH_FEMININE: Record<string, string> = {
  High: 'Élevée',
  Medium: 'Moyenne',
  Open: 'Ouverte',
  Mitigated: 'Atténuée',
  Accepted: 'Acceptée',
  Closed: 'Fermée',
  Triaged: 'Triée',
  Remediated: 'Corrigée',
  Expired: 'Expirée',
  Rejected: 'Rejetée',
  Done: 'Terminée',
  Planned: 'Planifiée',
};

const PRIORITISED = /^Risk-based prioritisation \((.*)\)$/;

export function serverLabel(text: string, locale: LocaleCode, feminine = false): string {
  if (locale !== 'fr' || !text) return text;
  const tier = PRIORITISED.exec(text);
  if (tier) return `Priorité selon le risque (${tier[1]})`;
  return (feminine && FRENCH_FEMININE[text]) || FRENCH[text] || text;
}

/** Whether the status of this kind of record agrees in the feminine. */
export function statusIsFeminine(type: EntityType): boolean {
  return type === 'vulnerability' || type === 'evidence';
}

/** Whether its level does: a risk is "élevé"; a severity, a criticality "élevée". */
export function levelIsFeminine(type: EntityType): boolean {
  return type !== 'risk';
}
