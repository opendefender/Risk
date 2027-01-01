// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { auditEntityLabel, auditSentence } from '../auditLabels';

const ID = '6f1c2b9a-1c1d-4e5f-8a9b-0c1d2e3f4a5b';

describe('auditSentence', () => {
  it('writes a raw row in words and drops the identifier', () => {
    const row = {
      summary: `create organization_member ${ID}`,
      action: 'create',
      entityType: 'organization_member',
    };
    expect(auditSentence(row, 'fr')).toBe('Création · Membre');
    expect(auditSentence(row, 'en')).toBe('Created · Member');
  });

  it('keeps the name of the record and the number of rows', () => {
    const row = { summary: 'update risk Phishing (3 records affected)', action: 'update' };
    expect(auditSentence(row, 'fr')).toBe('Modification · Risque : Phishing (3 éléments)');
    expect(auditSentence(row, 'en')).toBe('Updated · Risk: Phishing (3 records)');
  });

  it('translates the sentences the server writes', () => {
    const row = {
      summary: 'risk lifecycle moved from assessed to in_treatment: Panne du SI',
      action: 'update',
      entityType: 'risk',
    };
    expect(auditSentence(row, 'fr')).toBe('Étape du risque : évalué → en traitement (Panne du SI)');
    expect(auditSentence(row, 'en')).toBe(row.summary);
    expect(
      auditSentence({ summary: 'submitted risk for approval: Bail', action: 'submit' }, 'fr'),
    ).toBe('Soumis pour approbation (Risque) : Bail');
  });

  it('writes the deletions the system schedules and withdraws, without their codes', () => {
    const row = (what: string) => ({
      summary: `organization deletion ${what}`,
      action: 'update',
      entityType: 'org_deletion_request',
    });
    const scheduled = row(
      'scheduled by the system: sign-up address never confirmed, account unused',
    );
    expect(auditSentence(scheduled, 'fr')).toMatch(/planifiée par le système : adresse jamais/);
    for (const cause of ['account_active', 'email_confirmed', 'sweep_disabled']) {
      const withdrawn = row(`withdrawn by the system: ${cause}`);
      expect(auditSentence(withdrawn, 'fr')).toMatch(/annulée par le système : /);
      expect(auditSentence(withdrawn, 'en')).not.toContain(cause);
    }
    expect(auditEntityLabel('org_deletion_request', 'fr')).toBe("Suppression de l'organisation");
  });

  it('leaves a sentence it does not know as written', () => {
    const row = { summary: 'Plan validé par le comité', action: 'update', entityType: 'risk' };
    expect(auditSentence(row, 'fr')).toBe('Plan validé par le comité');
  });

  it('says what happened when the row has no sentence', () => {
    expect(auditSentence({ summary: '', action: 'delete', entityType: 'asset' }, 'fr')).toBe(
      'Suppression · Actif',
    );
  });

  it('keeps the event when the first word is not the action', () => {
    const risk = (summary: string) => ({ summary, action: 'update', entityType: 'risk' });
    expect(auditSentence(risk('residual risk accepted: DB'), 'fr')).toBe(
      'Risque résiduel accepté : DB',
    );
    expect(auditSentence(risk('residual risk accepted: DB'), 'en')).toBe(
      'residual risk accepted: DB',
    );
    expect(auditSentence(risk('residual risk acceptance renewed: DB'), 'fr')).toBe(
      'Acceptation du risque résiduel renouvelée : DB',
    );
    expect(
      auditSentence(risk('residual risk acceptance expired: risk re-opened (x)'), 'fr'),
    ).toMatch(/^Acceptation du risque résiduel expirée/);
    expect(
      auditSentence(
        {
          summary: `registration-token scanner_config ${ID}`,
          action: 'create',
          entityType: 'scanner_config',
        },
        'en',
      ),
    ).toBe('Registration token issued · Scan configuration');
    const verb = (summary: string) =>
      auditSentence({ summary, action: 'update', entityType: 'risk' }, 'fr');
    expect(verb(`restore risk ${ID}`)).toBe('Restauration · Risque');
    expect(verb(`frobnicate risk ${ID}`)).toBe('Modification · Risque');
    expect(auditEntityLabel('frobnicator', 'fr')).toBe('Élément');
    expect(auditEntityLabel('frobnicator', 'en')).toBe('frobnicator');
    expect(auditSentence({ summary: 'create switch_org', action: 'create' }, 'fr')).toBe(
      "Changement d'organisation",
    );
    expect(auditSentence({ summary: 'reset schema database', action: 'create' }, 'fr')).toBe(
      "Réinitialisation · Attributs d'un type d'actif : database",
    );
    // A DELETE that removes a right or a dismissal, not the record.
    const removal = (summary: string, locale: 'fr' | 'en') =>
      auditSentence({ summary, action: 'delete' }, locale);
    expect(removal('dismissal threat CVE-2026-1', 'en')).toMatch(/^Dismissal lifted · Threat/);
    expect(removal(`permissions role ${ID}`, 'en')).toBe('Permission removed · Role');
    expect(removal(`permissions role ${ID}`, 'fr')).toBe('Retrait de droits · Rôle');
    expect(removal('delete other', 'en')).toBe('Other sessions signed out');
  });

  it('translates the membership and bulk sentences', () => {
    const fr = (summary: string) => auditSentence({ summary, action: 'update' }, 'fr');
    expect(fr("Changed Jane's role from user to admin")).toBe(
      'Rôle de Jane : membre → administrateur',
    );
    expect(fr('Membership of Jane moved from active to deactivated')).toBe(
      'Accès de Jane : actif → désactivé',
    );
    expect(fr('bulk status change to "in_progress" on risk — revue annuelle')).toBe(
      'Modification groupée : statut « en cours » (Risque) (revue annuelle)',
    );
    // #1980 writes a middle dot; stored rows keep their dash.
    expect(fr('bulk delete on risk · doublons')).toBe('Suppression groupée (Risque) (doublons)');
  });
});

/** Every sentence the server can put in the trail, read from its sources. */
function serverSentences(): string[] {
  const root = join(process.cwd(), '../backend/internal');
  const files: string[] = [];
  const walk = (dir: string) => {
    for (const name of readdirSync(dir)) {
      const path = join(dir, name);
      if (statSync(path).isDirectory()) walk(path);
      // integration_handler.go records in the administrators' own journal.
      else if (/(?<!_test)\.go$/.test(name) && name !== 'integration_handler.go') files.push(path);
    }
  };
  for (const dir of ['application', 'domain', 'handler', 'infrastructure']) walk(join(root, dir));

  const text = '(?:fmt\\.Sprintf\\()?"((?:[^"\\\\\\n]|\\\\.)+)"(?!\\s*\\+)';
  const inTrail = [
    // Summary: "…", summary = "…" and the closures of the lifecycle changes
    new RegExp(`\\b[sS]ummary(?::| :?=)\\s+${text}`, 'g'),
    // record(ctx, …, domain.AuditActionX, "entity", id, "…")
    new RegExp(`\\brecord\\([^\\n]*,\\s*${text}`, 'g'),
    // auditEvent(c, domain.AuditActionX, "…")
    new RegExp(`(?:auditEvent(?:Of)?|closureEvent|settleOpen)\\([^"\\n]*,\\s*${text}`, 'g'),
    // a lifecycle change words its sentence in a function
    /return (?:fmt\.Sprintf\()?"((?:untreated |residual )?risk [^"]*(?:closed|accepted|moved|renewed)[^"]*)"/g,
    // the bulk engine names its changes with a "bulk …" sentence
    /"(bulk (?:status|assignment|add|remove|delete|owner)(?:[^"\\\n]|\\.)*)"/g,
    /"(organization\.[a-z_]+|user\.[a-z_]+)"/g,
  ];
  const found = new Set<string>();
  for (const file of files) {
    const source = readFileSync(file, 'utf8');
    if (!/domain\.Audit|\bAuditEvent\b|package (?:profile|membership)/.test(source)) continue;
    for (const pattern of inTrail) {
      for (const m of source.matchAll(pattern)) found.add(m[1]);
    }
  }
  return [...found];
}

describe('sentences written by the server', () => {
  const sentences = serverSentences()
    // A layout made only of other parts ("%s: %s") has no words of its own.
    .filter((s) => /[a-z]{3}/.test(s.replace(/%./g, '')))
    // An entity type, passed before the sentence.
    .filter((s) => /[ .]/.test(s))
    .map((s) =>
      s
        .replace(/%q/g, '"Bail"')
        .replace(/%v/g, '[a b]')
        .replace(/%d/g, '3')
        .replace(/%s/g, 'admin')
        .replace(/\\"/g, '"'),
    );

  it('finds them', () => {
    expect(sentences.length).toBeGreaterThan(40);
    expect(sentences).toEqual(
      expect.arrayContaining([
        'control created',
        'Invited admin as admin',
        'user.avatar_updated',
        'risk closure requested',
      ]),
    );
  });

  it('tells a linked control from an unlinked one', () => {
    const say = (verb: string) =>
      auditSentence(
        { summary: `${verb} "ISO 27001 · A.5.1", risk "Fuite"`, action: 'update' },
        'fr',
      );
    expect(say('link control')).toBe('Contrôle « ISO 27001 · A.5.1 » rattaché au risque « Fuite »');
    expect(say('unlink control')).toBe(
      'Contrôle « ISO 27001 · A.5.1 » détaché du risque « Fuite »',
    );
  });

  it('has a French text for each of them', () => {
    const asWritten = (summary: string) =>
      auditSentence({ summary, action: 'none' }, 'fr') === summary;
    // Risk changes are stored with the risk's name after a colon.
    const missing = sentences.filter((s) => asWritten(s) && asWritten(`${s}: Bail`));
    expect(missing).toEqual([]);
  });
});

/**
 * What the trail calls the record and the operation of every write route, by
 * the rules of resourceFromRoute (internal/middleware/audit_mutations.go).
 */
function routeNames(): { types: Set<string>; verbs: Set<string>; removals: Set<string> } {
  const source = readFileSync(join(process.cwd(), '../backend/cmd/server/main.go'), 'utf8');
  const prefixes = new Map([['protected', '']]);
  for (const m of source.matchAll(/(\w+)\s*:?=\s*protected\.Group\("([^"]*)"/g)) {
    prefixes.set(m[1], m[2]);
  }
  // The two routes outside the group that carry the audit middleware.
  const routes = [
    ['Post', '/auth/mfa/setup'],
    ['Post', '/auth/mfa/verify'],
  ];
  for (const m of source.matchAll(/\b(\w+)\.(Post|Put|Patch|Delete)\(\s*"([^"]*)"/g)) {
    const prefix = prefixes.get(m[1]);
    if (prefix !== undefined) routes.push([m[2], prefix + m[3]]);
  }

  const singular = (segment: string) => {
    const s = segment.replace(/-/g, '_');
    if (/.ies$/.test(s)) return s.replace(/ies$/, 'y');
    if (s.endsWith('sses')) return s.slice(0, -2);
    return /[^s]s$/.test(s) ? s.slice(0, -1) : s;
  };
  const shared = /^(rule|workflow|channel|execution|template|config|action|event|member)$/;
  const types = new Set<string>();
  const verbs = new Set<string>();
  const removals = new Set<string>();
  for (const [method, path] of routes) {
    const names: string[] = [];
    let record = '';
    let verb = '';
    let hasId = false;
    for (const segment of path.split('/').filter(Boolean)) {
      if (segment.startsWith(':')) {
        hasId = true;
        record = names.at(-1) ?? '';
        verb = '';
      } else {
        names.push(segment);
        if (hasId) verb = segment;
      }
    }
    record ||= names.at(-1) ?? '';
    if (!hasId && names.length > 1 && names.at(-1) === 'import') record = names.at(-2) ?? '';
    let type = singular(record);
    if (shared.test(type)) {
      const owner = names.slice(0, -1).map(singular).reverse();
      const parent = owner.find((name) => name !== type);
      if (parent) type = `${parent}_${type}`;
    }
    types.add(type);
    if (verb) verbs.add(verb);
    if (verb && method === 'Delete') removals.add(verb);
  }
  return { types, verbs, removals };
}

describe('names the trail takes from the routes', () => {
  const { types, verbs, removals } = routeNames();

  it('finds them', () => {
    expect(types.size).toBeGreaterThan(70);
    expect([...types]).toEqual(
      expect.arrayContaining(['saved_view', 'automation_rule', 'change_statu', 'team_member']),
    );
    expect([...verbs]).toEqual(expect.arrayContaining(['decision', 'publish', 'transition']));
  });

  it('has a label for each record type', () => {
    expect([...types].filter((type) => auditEntityLabel(type, 'fr') === 'Élément')).toEqual([]);
  });

  it('has a label for each operation', () => {
    // These become the action itself (actionFor), which has its own label.
    const actions = ['approve', 'reject', 'revoke', 'delegate', 'submit', 'export'];
    const unnamed = [...verbs].filter(
      (verb) =>
        !actions.includes(verb) &&
        auditSentence(
          { summary: `${verb} risk ${ID}`, action: 'none', entityType: 'risk' },
          'fr',
        ) === 'Action · Risque',
    );
    expect(unnamed).toEqual([]);
  });

  it('says what a DELETE under a record removes', () => {
    expect([...removals].sort()).toEqual(expect.arrayContaining(['dismissal', 'permissions']));
    const asDeletion = [...removals].filter((verb) =>
      auditSentence({ summary: `${verb} risk ${ID}`, action: 'delete' }, 'fr').startsWith(
        'Suppression',
      ),
    );
    expect(asDeletion).toEqual([]);
  });
});
