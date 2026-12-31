// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// How an entry of the audit trail reads (#1989). The trail stores an action
// code, a record type and a sentence written by the server in English, or, when
// nobody wrote one, "create organization_member 6f1c…". Stored rows never
// change, so the words are chosen here, when the row is shown.

import type { LocaleCode } from '../../i18n/locales';

type Pair = [string, string];

const ACTION_LABEL: Record<string, Pair> = {
  create: ['Création', 'Created'],
  update: ['Modification', 'Updated'],
  delete: ['Suppression', 'Deleted'],
  submit: ['Soumission', 'Submitted'],
  approve: ['Approbation', 'Approved'],
  reject: ['Refus', 'Rejected'],
  defer: ['Report', 'Deferred'],
  delegate: ['Délégation', 'Delegated'],
  revoke: ['Révocation', 'Revoked'],
  login: ['Connexion', 'Signed in'],
  export: ['Export', 'Exported'],
  transfer: ['Transfert', 'Transferred'],
  evidence_custody: ['Suivi de preuve', 'Evidence custody'],
  integrity_alert: ["Alerte d'intégrité", 'Integrity alert'],
};

const ENTITY_LABEL: Record<string, Pair> = {
  access_request: ["Demande d'accès", 'Access request'],
  approval_request: ['Demande d’approbation', 'Approval request'],
  approval_workflow: ["Circuit d'approbation", 'Approval workflow'],
  asset: ['Actif', 'Asset'],
  audit_events: ['Piste d’audit', 'Audit trail'],
  audit_retention_policy: ["Conservation de l'audit", 'Audit retention'],
  automation_channel_config: ['Canal de notification', 'Notification channel'],
  automation_rule: ["Règle d'automatisation", 'Automation rule'],
  board: ['Rapport du conseil', 'Board report'],
  celebrated: ['Étape de démarrage', 'Getting started step'],
  compliance_control: ['Contrôle', 'Control'],
  compliance_framework: ['Référentiel', 'Framework'],
  control: ['Contrôle', 'Control'],
  delegation: ['Délégation', 'Delegation'],
  evidence: ['Preuve', 'Evidence'],
  incident: ['Incident', 'Incident'],
  incident_post_mortem: ['Post-mortem', 'Post-mortem'],
  invitation: ['Invitation', 'Invitation'],
  mfa_policy: ['Règle de double authentification', 'Two-factor policy'],
  mitigation: ['Mitigation', 'Mitigation'],
  notice_email_policy: ["E-mails d'information", 'Notice emails'],
  organization_member: ['Membre', 'Member'],
  password_reset_token: ['Réinitialisation du mot de passe', 'Password reset'],
  pat: ['Jeton API', 'API token'],
  policy: ['Politique', 'Policy'],
  preview: ['Aperçu', 'Preview'],
  report: ['Rapport', 'Report'],
  report_job: ['Rapport', 'Report'],
  risk: ['Risque', 'Risk'],
  risk_acceptance: ['Acceptation de risque', 'Risk acceptance'],
  role: ['Rôle', 'Role'],
  scanner_config: ['Configuration de scan', 'Scan configuration'],
  security_exception: ['Exception de sécurité', 'Security exception'],
  setup: ['Installation', 'Setup'],
  subscription: ['Abonnement', 'Subscription'],
  user: ['Utilisateur', 'User'],
  vendor: ['Fournisseur', 'Vendor'],
  vulnerability: ['Vulnérabilité', 'Vulnerability'],
};

const pick = (pair: Pair | undefined, locale: LocaleCode): string | undefined =>
  pair && (locale === 'fr' ? pair[0] : pair[1]);

/** A code with no label is at least spaced out. */
export const auditEntityLabel = (code: string, locale: LocaleCode): string =>
  pick(ENTITY_LABEL[code], locale) ?? code.replace(/_/g, ' ');

export const auditActionLabel = (code: string, locale: LocaleCode): string =>
  pick(ACTION_LABEL[code], locale) ?? code.replace(/_/g, ' ');

const LIFECYCLE: Record<string, string> = {
  draft: 'brouillon',
  identified: 'identifié',
  assessed: 'évalué',
  treatment_planned: 'traitement planifié',
  in_treatment: 'en traitement',
  residual_accepted: 'résiduel accepté',
  mitigated: 'atténué',
  closed: 'fermé',
  reopened: 'rouvert',
};
const state = (raw: string) => LIFECYCLE[raw] ?? raw.replace(/_/g, ' ');
const LEVEL: Record<string, string> = {
  critical: 'critique',
  high: 'élevée',
  medium: 'moyenne',
  low: 'faible',
};
const STATUS: Record<string, string> = {
  pending: 'en attente',
  approved: 'approuvée',
  rejected: 'refusée',
  cancelled: 'annulée',
  expired: 'expirée',
};

/** Sentences the server writes, with their French. */
const FRENCH: [RegExp, (...groups: string[]) => string][] = [
  [
    /^submitted (\w+) for approval: (.*)$/,
    (type, name) => `Soumis pour approbation (${auditEntityLabel(type, 'fr')}) : ${name}`,
  ],
  [/^delegated rights to (.*)$/, (who) => `Droits délégués à ${who}`],
  [/^revoked delegation to (.*)$/, (who) => `Délégation révoquée pour ${who}`],
  [
    /^(\w+) step "(.*)" of "(.*)" → (\w+)$/,
    (verb, step, name, status) =>
      `${auditActionLabel(verb, 'fr')}, étape « ${step} » de « ${name} » → ${STATUS[status] ?? status}`,
  ],
  [
    /^approval request "(.*)" expired without a decision$/,
    (name) => `Demande d'approbation « ${name} » expirée sans décision`,
  ],
  [/^defer "(.*)" to the next committee$/, (name) => `« ${name} » reporté au prochain comité`],
  [
    /^exported the audit trail \((\d+) entries.*\)$/,
    (n) => `Piste d'audit exportée (${n} entrées)`,
  ],
  [/^audit retention set to (.*)$/, (v) => `Durée de conservation de l'audit : ${v}`],
  [
    /^residual risk acceptance renewed: (.*)$/,
    (name) => `Acceptation du risque résiduel renouvelée : ${name}`,
  ],
  [/^residual risk accepted: (.*)$/, (name) => `Risque résiduel accepté : ${name}`],
  [
    /^residual risk acceptance expired: .*$/,
    () => 'Acceptation du risque résiduel expirée : le risque est rouvert pour évaluation',
  ],
  [
    /^risk lifecycle moved from (\w+) to (\w+): (.*)$/,
    (from, to, name) => `Étape du risque : ${state(from)} → ${state(to)} (${name})`,
  ],
  [
    /^score recomputed by the Score Engine: (.*)$/,
    (why) => `Score recalculé par le Score Engine : ${why}`,
  ],
  [
    /^State recorded: (.*) \(criticality (.*)\)$/,
    (name, level) => `État enregistré : ${name} (criticité ${LEVEL[level.toLowerCase()] ?? level})`,
  ],
  [
    /^transferred ownership of (\w+) "(.*)" from (.*) to (.*)$/,
    (type, name, from, to) =>
      `Changement de responsable (${auditEntityLabel(type, 'fr')} « ${name} ») : ${from} → ${to}`,
  ],
  [
    /^renumbered (\d+) controls of framework "(.*)"$/,
    (n, name) => `${n} contrôles renumérotés dans le référentiel « ${name} »`,
  ],
  [
    /^evidence\.integrity_alert: stored file does not match its content hash$/,
    () => "Alerte d'intégrité : le fichier stocké ne correspond plus à son empreinte",
  ],
  [
    /^evidence\.integrity_alert: stored file is missing from storage$/,
    () => "Alerte d'intégrité : le fichier stocké est introuvable",
  ],
  [
    /^evidence\.integrity_alert: stored file can no longer be read$/,
    () => "Alerte d'intégrité : le fichier stocké ne peut plus être lu",
  ],
];

const AFFECTED = /\s*\((\d+) records? affected\)\s*$/;
const RAW = /^([a-z][a-z_-]*) ([a-z][a-z_]*)(?: (.*))?$/i;
const IDENTIFIER = /^(\d+|[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12})$/i;

export interface AuditSentenceInput {
  summary?: string | null;
  action: string;
  /** The record type, when the row carries it. */
  entityType?: string;
}

/** The sentence of an audit row, in the reader's language. */
export function auditSentence(row: AuditSentenceInput, locale: LocaleCode): string {
  const summary = (row.summary ?? '').trim();
  const affected = AFFECTED.exec(summary);
  const text = affected ? summary.slice(0, affected.index) : summary;
  const suffix = affected ? ` (${affected[1]} ${locale === 'fr' ? 'éléments' : 'records'})` : '';

  // "create organization_member 6f1c…": two codes and maybe a name.
  const raw = RAW.exec(text);
  const type = raw && (raw[2] === row.entityType || raw[2] in ENTITY_LABEL) ? raw[2] : null;
  if (!text || (raw && type && (raw[1].toLowerCase() === row.action || row.entityType === type))) {
    const name = raw?.[3]?.trim();
    const entity = type ?? row.entityType;
    return (
      [auditActionLabel(row.action, locale), entity && auditEntityLabel(entity, locale)]
        .filter(Boolean)
        .join(' · ') +
      (name && !IDENTIFIER.test(name)
        ? ` : ${name}`.replace(' :', locale === 'fr' ? ' :' : ':')
        : '') +
      suffix
    );
  }
  if (locale === 'fr') {
    for (const [pattern, write] of FRENCH) {
      const m = pattern.exec(text);
      if (m) return write(...m.slice(1)) + suffix;
    }
  }
  return text + suffix;
}
