// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// How an entry of the audit trail reads (#1989). The trail stores an action
// code, a record type and a sentence written by the server in English, or, when
// nobody wrote one, "create organization_member 6f1c…". Stored rows never
// change, so the words are chosen here, when the row is shown.

import type { LocaleCode } from '../../i18n/locales';
import { serverLabel } from '../entity-drawer/serverLabels';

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

/** What a route did when the recorded action is only "create" or "update". */
const ROUTE_VERB: Record<string, Pair> = {
  analyze: ['Analyse', 'Analysed'],
  apply: ['Application', 'Applied'],
  archive: ['Archivage', 'Archived'],
  cancel: ['Annulation', 'Cancelled'],
  complete: ['Clôture', 'Completed'],
  decide: ['Décision', 'Decided'],
  enable: ['Activation', 'Enabled'],
  ignore: ["Mise à l'écart", 'Ignored'],
  import: ['Import', 'Imported'],
  'import-catalog': ['Import du catalogue', 'Catalogue imported'],
  pull: ['Récupération', 'Pulled'],
  'registration-token': ["Jeton d'enregistrement émis", 'Registration token issued'],
  replay: ['Relance', 'Replayed'],
  resend: ['Renvoi', 'Resent'],
  restore: ['Restauration', 'Restored'],
  revert: ['Retour en arrière', 'Reverted'],
  review: ['Revue', 'Reviewed'],
  role: ['Changement de rôle', 'Role changed'],
  run: ['Exécution', 'Run'],
  scan: ['Scan', 'Scan started'],
  simulate: ['Simulation', 'Simulated'],
  status: ['Changement de statut', 'Status changed'],
  suspend: ['Suspension', 'Suspended'],
  test: ['Test', 'Tested'],
  'transfer-owner': ['Changement de responsable', 'Owner changed'],
  transition: ["Changement d'étape", 'Stage changed'],
  validate: ['Validation', 'Validated'],
  actions: ["Ajout d'une action", 'Action added'],
  adopt: ['Adoption', 'Adopted'],
  assessments: ["Envoi d'une évaluation", 'Assessment sent'],
  asset: ["Changement d'actif", 'Asset changed'],
  assets: ["Ajout d'un actif", 'Asset added'],
  closure: ['Clôture demandée', 'Closure requested'],
  comments: ["Ajout d'un commentaire", 'Comment added'],
  'control-mappings': ["Ajout d'un contrôle", 'Control added'],
  controls: ["Ajout d'un contrôle", 'Control added'],
  decision: ['Décision', 'Decided'],
  defer: ['Report', 'Deferred'],
  dismissal: ["Mise à l'écart", 'Dismissed'],
  'dry-run': ['Essai à blanc', 'Dry run'],
  evidence: ["Ajout d'une preuve", 'Evidence added'],
  evidences: ["Ajout d'une preuve", 'Evidence added'],
  exceptions: ["Ajout d'une exception", 'Exception added'],
  'generate-remediations': ['Création des remédiations', 'Remediations created'],
  implementations: ["Ajout d'une mise en œuvre", 'Implementation added'],
  links: ['Changement des liens', 'Links changed'],
  mitigations: ["Ajout d'un plan de traitement", 'Mitigation added'],
  permissions: ['Changement des droits', 'Permissions changed'],
  'post-mortem': ['Post-mortem', 'Post-mortem'],
  publish: ['Publication', 'Published'],
  read: ['Lecture', 'Read'],
  renew: ['Renouvellement', 'Renewed'],
  'reorder-subactions': ["Changement d'ordre", 'Reordered'],
  report: ['Rapport', 'Report'],
  reset: ['Réinitialisation', 'Reset'],
  results: ["Ajout d'un résultat", 'Result added'],
  'severity-downgrade': ['Baisse de sévérité demandée', 'Severity downgrade requested'],
  'sub-actions': ["Ajout d'une sous-action", 'Sub-action added'],
  tests: ["Ajout d'un test", 'Test added'],
  ticket: ['Ticket créé', 'Ticket created'],
  'treatment-plan': ['Plan de traitement proposé', 'Treatment plan suggested'],
  versions: ["Ajout d'une version", 'Version added'],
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
  control_exception: ['Exception à un contrôle', 'Control exception'],
  control_implementation: ["Mise en œuvre d'un contrôle", 'Control implementation'],
  control_test: ['Test de contrôle', 'Control test'],
  control_test_result: ['Résultat de test', 'Control test result'],
  delegation: ['Délégation', 'Delegation'],
  evidence: ['Preuve', 'Evidence'],
  incident: ['Incident', 'Incident'],
  incident_post_mortem: ['Post-mortem', 'Post-mortem'],
  invitation: ['Invitation', 'Invitation'],
  mfa_policy: ['Règle de double authentification', 'Two-factor policy'],
  mitigation: ['Plan de traitement', 'Mitigation'],
  notice_email_policy: ["E-mails d'information", 'Notice emails'],
  organization: ['Organisation', 'Organisation'],
  org_deletion_request: ["Suppression de l'organisation", 'Organisation deletion'],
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
  setup: ['Configuration', 'Setup'],
  subscription: ['Abonnement', 'Subscription'],
  user: ['Utilisateur', 'User'],
  vendor: ['Fournisseur', 'Vendor'],
  vendor_assessment: ['Évaluation de fournisseur', 'Vendor assessment'],
  vendor_questionnaire_template: ['Modèle de questionnaire', 'Questionnaire template'],
  vulnerability: ['Vulnérabilité', 'Vulnerability'],
  // Names the trail takes from the address of the request.
  agent: ['Agent de scan', 'Scan agent'],
  appetite: ['Appétence au risque', 'Risk appetite'],
  approval: ["Demande d'approbation", 'Approval request'],
  asset_dependency: ['Lien entre actifs', 'Asset dependency'],
  audit: ['Audit', 'Audit'],
  audit_retention: ["Conservation de l'audit", 'Audit retention'],
  automation_channel: ['Canal de notification', 'Notification channel'],
  automation_execution: ["Exécution d'une règle", 'Rule run'],
  automation_template: ["Modèle d'automatisation", 'Automation template'],
  avatar: ['Photo de profil', 'Profile picture'],
  control_mapping: ['Lien avec un contrôle', 'Control mapping'],
  currency: ['Devise', 'Currency'],
  custom_field: ['Champ personnalisé', 'Custom field'],
  custom_field_template: ['Modèle de champs', 'Custom field template'],
  dry_run: ['Essai à blanc', 'Dry run'],
  email_policy: ["E-mails d'information", 'Notice emails'],
  framework: ['Référentiel', 'Framework'],
  governance_workflow: ["Circuit d'approbation", 'Approval workflow'],
  implementation: ["Mise en œuvre d'un contrôle", 'Control implementation'],
  incident_action: ["Action sur l'incident", 'Incident action'],
  integration: ['Intégration', 'Integration'],
  internal_control: ['Contrôle interne', 'Internal control'],
  job: ['Tâche', 'Job'],
  link: ['Lien', 'Link'],
  logo: ['Logo', 'Logo'],
  me: ['Profil', 'Profile'],
  notification: ['Notification', 'Notification'],
  preference: ['Préférences de notification', 'Notification preferences'],
  remediation: ['Remédiation', 'Remediation'],
  requirement: ['Exigence', 'Requirement'],
  result: ['Résultat de test', 'Test result'],
  risk_category: ['Catégorie de risque', 'Risk category'],
  risk_rule: ['Règle vulnérabilité → risque', 'Vulnerability to risk rule'],
  saved_view: ['Vue enregistrée', 'Saved view'],
  schema: ["Attributs d'un type d'actif", 'Asset type attributes'],
  score_engine_config: ['Configuration du score', 'Score configuration'],
  session: ['Session', 'Session'],
  step: ['Étape de démarrage', 'Getting started step'],
  sub_action: ['Sous-action', 'Sub-action'],
  team: ['Équipe', 'Team'],
  team_member: ["Membre de l'équipe", 'Team member'],
  telemetry: ["Statistiques d'usage", 'Usage statistics'],
  tenant: ['Organisation', 'Organisation'],
  test: ['Test', 'Test'],
  threat: ['Menace', 'Threat'],
  ticketing: ['Outil de tickets', 'Ticketing tool'],
  weight: ['Pondération du score', 'Score weights'],
};

/** What a DELETE removes when it is not the record itself. */
const REMOVED: Record<string, Pair> = {
  permissions: ['Retrait de droits', 'Permission removed'],
  dismissal: ["Mise à l'écart annulée", 'Dismissal lifted'],
};

/**
 * Routes that name an operation where a record type is expected ("create
 * switch_org"). Their label says it all, so the action is left out.
 */
const OPERATION: Record<string, Pair> = {
  add_tag: ["Ajout groupé d'étiquettes", 'Tags added in bulk'],
  // Says nothing of a purge: with no entry old enough, none happens.
  apply: ["Durée de conservation de l'audit appliquée", 'Audit retention applied'],
  auto_complete: [
    'Clôture automatique des plans de traitement',
    'Mitigations completed automatically',
  ],
  bulk: ['Modification groupée', 'Bulk change'],
  bulk_operation: ['Modification groupée', 'Bulk change'],
  cancel: ['Annulation', 'Cancelled'],
  change: ['Changement des identifiants du compte', 'Account credentials changed'],
  change_plan: ["Changement d'offre", 'Plan changed'],
  change_statu: ['Changement groupé de statut', 'Status changed in bulk'],
  checkout: ['Paiement lancé', 'Checkout started'],
  classify: ['Classement du score', 'Score classified'],
  complete: ['Démarrage terminé', 'Getting started completed'],
  compute: ['Calcul du score', 'Score computed'],
  delete: ['Suppression groupée', 'Bulk deletion'],
  deletion: ["Suppression de l'organisation demandée", 'Organisation deletion requested'],
  disable: ['Double authentification désactivée', 'Two-factor authentication turned off'],
  emerging_risk: ['Recherche de risques émergents', 'Emerging risks searched'],
  ingest: ['Import de vulnérabilités', 'Vulnerabilities imported'],
  match: ['Rapprochement des menaces', 'Threats matched'],
  other: ['Autres sessions fermées', 'Other sessions signed out'],
  query: ["Question à l'assistant", 'Assistant asked'],
  read_all: ['Notifications marquées comme lues', 'Notifications marked as read'],
  regenerate: ['Nouveaux codes de secours', 'Backup codes regenerated'],
  remove_tag: ["Retrait groupé d'étiquettes", 'Tags removed in bulk'],
  resend: ['Lien de confirmation renvoyé', 'Confirmation link sent again'],
  review: ['Revue des risques proposés', 'Draft risks reviewed'],
  scan: ['Scan lancé', 'Scan started'],
  set_owner: ['Changement groupé de responsable', 'Owner changed in bulk'],
  starter_risk: ['Risques de départ ajoutés', 'Starter risks added'],
  switch_org: ["Changement d'organisation", 'Organisation switched'],
  sync: ['Synchronisation des menaces', 'Threats synchronised'],
  trial: ["Début de l'essai", 'Trial started'],
  verify: ['Double authentification activée', 'Two-factor authentication turned on'],
};

const pick = (pair: Pair | undefined, locale: LocaleCode): string | undefined =>
  pair && (locale === 'fr' ? pair[0] : pair[1]);

/** A code with no label: a neutral word in French, the code itself in English.
 *  The detail view shows the entry as it was recorded. */
const unknown = (code: string, french: string, locale: LocaleCode): string =>
  locale === 'fr' ? french : code.replace(/_/g, ' ');

export const auditEntityLabel = (code: string, locale: LocaleCode): string =>
  pick(ENTITY_LABEL[code] ?? OPERATION[code], locale) ?? unknown(code, 'Élément', locale);

export const auditActionLabel = (code: string, locale: LocaleCode): string =>
  pick(ACTION_LABEL[code], locale) ?? unknown(code, 'Action', locale);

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

const ROLE: Record<string, string> = {
  root: 'propriétaire',
  admin: 'administrateur',
  user: 'membre',
};
const role = (raw: string) => ROLE[raw] ?? raw;
const MEMBERSHIP: Record<string, string> = {
  invited: 'invité',
  active: 'actif',
  deactivated: 'désactivé',
  revoked: 'révoqué',
};
const membership = (raw: string) => MEMBERSHIP[raw] ?? raw;
const DELIVERY: Record<string, string> = {
  sent: 'envoyée',
  mail_failed: "échec de l'envoi",
  mail_unavailable: 'e-mail non configuré',
  skipped_no_entitlement: "non envoyée, l'offre ne le permet pas",
  raced: 'déjà envoyée',
  error: 'erreur',
};

/** "in_progress" as the panel writes it, inside a sentence. */
function word(raw: string): string {
  const spaced = raw.toLowerCase().replace(/_/g, ' ');
  const label = spaced.charAt(0).toUpperCase() + spaced.slice(1);
  return serverLabel(label, 'fr').toLowerCase();
}
const about = (event: string, name?: string) => (name ? `${event} : ${name}` : event);
const on = (type?: string) => (type ? ` (${auditEntityLabel(type, 'fr')})` : '');

/** Codes the server records in place of a sentence. */
const CODE: Record<string, Pair> = {
  'organization.updated': ['Organisation : informations modifiées', 'Organisation details updated'],
  'organization.logo_uploaded': ['Organisation : logo ajouté', 'Organisation logo added'],
  'organization.logo_replaced': ['Organisation : logo remplacé', 'Organisation logo replaced'],
  'organization.logo_removed': ['Organisation : logo retiré', 'Organisation logo removed'],
  'organization deletion scheduled by the system: sign-up address never confirmed, account unused':
    [
      "Suppression de l'organisation planifiée par le système : adresse jamais confirmée, compte inutilisé",
      'Organisation deletion scheduled by the system: address never confirmed, account unused',
    ],
  'organization deletion withdrawn by the system: account_active': [
    "Suppression de l'organisation annulée par le système : compte de nouveau actif",
    'Organisation deletion withdrawn by the system: account active again',
  ],
  'organization deletion withdrawn by the system: email_confirmed': [
    "Suppression de l'organisation annulée par le système : adresse confirmée",
    'Organisation deletion withdrawn by the system: address confirmed',
  ],
  'organization deletion withdrawn by the system: sweep_disabled': [
    "Suppression de l'organisation annulée par le système : nettoyage des comptes désactivé",
    'Organisation deletion withdrawn by the system: account clean-up turned off',
  ],
  'user.profile_updated': ['Profil modifié', 'Profile updated'],
  'user.avatar_updated': ['Photo de profil modifiée', 'Profile picture updated'],
  'user.avatar_removed': ['Photo de profil retirée', 'Profile picture removed'],
  'evidence.custody: ingested': ['Preuve : fichier reçu', 'Evidence file received'],
  'evidence.custody: re_collected': ['Preuve : nouvelle collecte', 'Evidence collected again'],
  'evidence.custody: transferred': ['Preuve : fichier transféré', 'Evidence file transferred'],
  'evidence.custody: accessed': ['Preuve : fichier consulté', 'Evidence file accessed'],
  'evidence.custody: integrity_alert': ["Preuve : alerte d'intégrité", 'Evidence integrity alert'],
  'control created': ['Contrôle créé', 'Control created'],
  'control updated': ['Contrôle modifié', 'Control updated'],
  'control deleted': ['Contrôle supprimé', 'Control deleted'],
  'control linked to a requirement': [
    'Contrôle rattaché à une exigence',
    'Control linked to a requirement',
  ],
  'control unlinked from a requirement': [
    "Contrôle détaché d'une exigence",
    'Control unlinked from a requirement',
  ],
  'control implementation created': [
    "Mise en œuvre d'un contrôle créée",
    'Control implementation created',
  ],
  'control implementation updated': [
    "Mise en œuvre d'un contrôle modifiée",
    'Control implementation updated',
  ],
  'control implementation deleted': [
    "Mise en œuvre d'un contrôle supprimée",
    'Control implementation deleted',
  ],
  'control test created': ['Test de contrôle créé', 'Control test created'],
  'control test updated': ['Test de contrôle modifié', 'Control test updated'],
  'control test deleted': ['Test de contrôle supprimé', 'Control test deleted'],
  'control test deleted with its implementation': [
    'Test de contrôle supprimé avec la mise en œuvre',
    'Control test deleted with its implementation',
  ],
  'control test result recorded': [
    'Résultat de test de contrôle enregistré',
    'Control test result recorded',
  ],
  'evidence attached to a control test result': [
    'Preuve jointe à un résultat de test',
    'Evidence attached to a control test result',
  ],
  'control exception created': ['Exception à un contrôle créée', 'Control exception created'],
  'control exception revoked': ['Exception à un contrôle révoquée', 'Control exception revoked'],
  'Revoked the questionnaire link': [
    'Lien du questionnaire révoqué',
    'Revoked the questionnaire link',
  ],
  'The vendor contact submitted the questionnaire': [
    'Questionnaire envoyé par le contact du fournisseur',
    'The vendor contact submitted the questionnaire',
  ],
};

/** Sentences the server writes, with their French. */
const FRENCH: [RegExp, (...groups: string[]) => string][] = [
  [
    /^(.+) "(.*)", risk "(.*)"$/,
    (verb, control, title) =>
      `Contrôle « ${control} » ${verb === 'unlink control' ? 'détaché du' : 'rattaché au'} risque « ${title} »`,
  ],
  [
    /^Changed (.*)'s role from (\w+) to (\w+)$/,
    (who, from, to) => `Rôle de ${who} : ${role(from)} → ${role(to)}`,
  ],
  [
    /^Membership of (.*) moved from (\w+) to (\w+)$/,
    (who, from, to) => `Accès de ${who} : ${membership(from)} → ${membership(to)}`,
  ],
  [/^Invited (\S+) as (\w+)$/, (who, as) => `Invitation envoyée à ${who} (${role(as)})`],
  [
    /^Re-sent the invitation to (\S+) \(send (\d+)\)$/,
    (who, n) => `Invitation renvoyée à ${who} (envoi n° ${n})`,
  ],
  [/^Revoked the invitation to (\S+)$/, (who) => `Invitation de ${who} révoquée`],
  [
    /^(\S+) accepted the invitation and joined as (\w+)$/,
    (who, as) => `${who} a accepté l'invitation (${role(as)})`,
  ],
  [
    /^(\S+) accepted the invitation with (\S+) and joined as (\w+)$/,
    (who, provider, as) => `${who} a accepté l'invitation avec ${provider} (${role(as)})`,
  ],
  [
    /^(\S+) rejoined via invitation \(was (\w+)\)$/,
    (who, was) =>
      `${who} est de retour après une invitation (accès précédent : ${membership(was)})`,
  ],
  [
    /^(\S+) joined as (\w+) at first sign-in with (\S+) \(allowed domain\)$/,
    (who, as, provider) =>
      `${who} a rejoint l'organisation (${role(as)}) à la première connexion avec ${provider}, domaine autorisé`,
  ],
  [
    /^bulk status change to "([^"]*)"(?: on (\w+))?$/,
    (status, type) => `Modification groupée : statut « ${word(status)} »${on(type)}`,
  ],
  [
    /^bulk add tags \[(.*)\](?: on (\w+))?$/,
    (tags, type) => `Modification groupée : étiquettes ajoutées, ${tags}${on(type)}`,
  ],
  [
    /^bulk remove tags \[(.*)\](?: on (\w+))?$/,
    (tags, type) => `Modification groupée : étiquettes retirées, ${tags}${on(type)}`,
  ],
  [
    /^bulk (?:assignment|owner change) to (\S+)(?: on (\w+))?$/,
    (who, type) => `Modification groupée : responsable ${who}${on(type)}`,
  ],
  [/^bulk set_owner on (\w+)$/, (type) => `Modification groupée : responsable retiré${on(type)}`],
  [/^bulk delete(?: on (\w+))?$/, (type) => `Suppression groupée${on(type)}`],
  [/^bulk \w+(?: on (\w+))?$/, (type) => `Modification groupée${on(type)}`],
  [
    /^plan changed by the operator: (.*) -> (.*)$/,
    (from, to) => `Offre changée par l'exploitant : ${from} → ${to}`,
  ],
  [
    /^Created questionnaire "(.*)" \((\d+) questions\)$/,
    (name, n) => `Questionnaire « ${name} » créé (${n} ${n === '1' ? 'question' : 'questions'})`,
  ],
  [
    /^Updated questionnaire "(.*)" to version (\d+)$/,
    (name, n) => `Questionnaire « ${name} » modifié, version ${n}`,
  ],
  [/^Archived questionnaire "(.*)"$/, (name) => `Questionnaire « ${name} » archivé`],
  [
    /^Sent questionnaire "(.*)" to (.*) \((\S+)\)$/,
    (name, vendor, who) => `Questionnaire « ${name} » envoyé à ${vendor} (${who})`,
  ],
  [
    /^Resent the questionnaire link to (\S+); the previous link no longer works$/,
    (who) => `Lien du questionnaire renvoyé à ${who} ; le lien précédent ne fonctionne plus`,
  ],
  [
    /^Reminder J-(-?\d+) for the questionnaire sent to (\S+): (\w+)$/,
    (days, who, status) =>
      `Relance J-${days} pour le questionnaire envoyé à ${who} : ${DELIVERY[status] ?? status}`,
  ],
  [
    /^The vendor contact saved (\d+) answer\(s\)$/,
    (n) =>
      `${n} ${n === '1' ? 'réponse enregistrée' : 'réponses enregistrées'} par le contact du fournisseur`,
  ],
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
  [
    /^audit retention set to (.*)$/,
    (v) =>
      `Durée de conservation de l'audit : ${v === 'keep forever' ? 'sans limite' : v.replace(/ days$/, ' jours')}`,
  ],
  [
    /^residual risk acceptance renewed: (.*)$/,
    (name) => `Acceptation du risque résiduel renouvelée : ${name}`,
  ],
  [/^risk closure requested(?:: (.*))?$/, (name) => about('Clôture du risque demandée', name)],
  [/^risk closure rejected(?:: (.*))?$/, (name) => about('Clôture du risque refusée', name)],
  [
    /^risk closure request withdrawn(?:: (.*))?$/,
    (name) => about('Demande de clôture du risque retirée', name),
  ],
  [
    /^untreated risk closed from (\w+) by two people(?:: (.*))?$/,
    (from, name) => about(`Risque non traité clos par deux personnes, étape ${state(from)}`, name),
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

  const code = CODE[text];
  if (code) return pick(code, locale) + suffix;

  const raw = RAW.exec(text);
  const known = raw && (raw[2] in ENTITY_LABEL || raw[2] in OPERATION);
  const type = raw && (known || raw[2] === row.entityType) ? raw[2] : null;
  const name = raw?.[3]?.trim();
  const colon = locale === 'fr' ? ' :' : ':';
  const named = (label: string) =>
    (name && !IDENTIFIER.test(name) ? `${label}${colon} ${name}` : label) + suffix;

  // "create organization_member 6f1c…": the action, the record type, maybe a name.
  if (!text || (raw && type && raw[1].toLowerCase() === row.action)) {
    const entity = type ?? row.entityType;
    if (entity && entity in OPERATION) return named(auditEntityLabel(entity, locale));
    return named(
      [auditActionLabel(row.action, locale), entity && auditEntityLabel(entity, locale)]
        .filter(Boolean)
        .join(' · '),
    );
  }
  // "registration-token scanner_config 6f1c…": the route says more than the
  // action, which is only "create" here, so its word comes first.
  const verb = raw && pick(ROUTE_VERB[raw[1]], locale);
  if (raw && type && !/\s/.test(name ?? '') && (verb || type === row.entityType)) {
    const entity = auditEntityLabel(type, locale);
    const action = auditActionLabel(row.action, locale);
    const removed = row.action === 'delete' ? pick(REMOVED[raw[1]], locale) : undefined;
    if (removed) return named(`${removed} · ${entity}`);
    // A removal stays a removal, whatever the route is called.
    if (verb && row.action !== 'delete') return named(`${verb} · ${entity}`);
    const detail = verb?.toLowerCase() ?? (locale === 'en' ? raw[1].replace(/[-_]/g, ' ') : '');
    return named(`${action} · ${entity}${detail && ` (${detail})`}`);
  }
  if (locale === 'fr') {
    // A bulk change may carry the reason the person typed after the dash.
    const reason = /^(bulk .*?) [—·] ([\s\S]*)$/.exec(text);
    if (reason) {
      return `${auditSentence({ ...row, summary: reason[1] }, locale)} (${reason[2]})${suffix}`;
    }
    for (const [pattern, write] of FRENCH) {
      const m = pattern.exec(text);
      if (m) return write(...m.slice(1)) + suffix;
    }
  }
  return (
    text
      .replace(/^Reminder J-(\d+) for/, 'Reminder ($1 days left) for')
      .replace('answer(s)', 'answers') + suffix
  );
}
