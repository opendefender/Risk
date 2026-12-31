// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Other words people type for a page (⌘K). Keyed by the nav item, in both
// languages whatever the interface language: a team mixes them. The page's own
// name is not repeated here, and accents do not matter (foldText).

const NAV_SYNONYMS: Readonly<Record<string, readonly string[]>> = {
  dashboard: ['accueil', 'home', 'dashboard', 'tableau de bord', 'synthèse', 'overview'],
  'action-center': ['tâches', 'à faire', 'todo', 'tasks', 'actions'],
  analytics: ['direction', 'exécutif', 'executive', 'comex', 'board', 'indicateurs', 'kpi'],
  financial: ['argent', 'coût', 'euros', 'money', 'cost', 'ale', 'crq', 'quantification', 'perte'],
  activity: ['historique', 'journal', 'history', 'log', 'audit trail'],
  assets: ['actifs', 'inventaire', 'inventory', 'équipements', 'serveurs', 'servers', 'assets'],
  universe: ['topologie', 'topology', 'carte', 'map', 'dépendances', 'dependencies'],
  vendors: ['fournisseurs', 'prestataires', 'tiers', 'vendors', 'suppliers', 'third party', 'tprm'],
  vulnerabilities: ['failles', 'cve', 'vulnérabilités', 'vulnerabilities', 'patch', 'kev'],
  cti: ['menaces', 'threats', 'veille', 'cti', 'renseignement', 'intelligence'],
  infrastructure: ['scanner', 'scan', 'agents', 'réseau', 'network'],
  risks: ['registre', 'register', 'risques', 'risks', 'matrice', 'matrix', 'menace'],
  mitigations: ['traitement', 'plan', 'remédiation', 'treatment', 'mesures', 'mitigations'],
  incidents: ['alertes', 'crise', 'crisis', 'breach', 'violation', 'post-mortem'],
  automation: ['règles', 'rules', 'workflow', 'automatisation', 'automation'],
  compliance: [
    'référentiels',
    'frameworks',
    'normes',
    'standards',
    'contrôles',
    'controls',
    'iso',
    'audit',
    'conformité',
    'compliance',
  ],
  evidence: ['preuves', 'justificatifs', 'documents', 'evidence', 'proof'],
  reports: ['rapports', 'reports', 'pdf', 'export', 'conseil', 'board'],
  ai: ['ia', 'ai', 'assistant', 'recommandations', 'recommendations'],
  emerging: ['émergents', 'emerging', 'tendances', 'trends'],
  governance: ['approbations', 'approvals', 'politiques', 'policies', 'validation'],
  roles: [
    'utilisateurs',
    'users',
    'équipe',
    'team',
    'membres',
    'members',
    'rôles',
    'droits',
    'permissions',
    'inviter',
    'invite',
  ],
  settings: [
    'paramètres',
    'settings',
    'réglages',
    'configuration',
    'préférences',
    'preferences',
    'compte',
    'account',
    'options',
  ],
};

export function navSynonyms(key: string): readonly string[] {
  return NAV_SYNONYMS[key] ?? [];
}
