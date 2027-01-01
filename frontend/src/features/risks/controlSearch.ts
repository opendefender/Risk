// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// Finding the control a risk should be linked to (#1976): search by code or
// name, and the controls whose words are close to the risk's own.

import type { FrameworkControl, ImportedFramework } from '../../services/taxonomyService';

export interface ControlOption {
  framework: ImportedFramework;
  control: FrameworkControl;
}

export interface MappingDraft {
  framework_id: string;
  control_id?: string | null;
  /** Display only: what the chip shows before the server echoes it back. */
  label: string;
}

export const mappingKey = (m: { framework_id: string; control_id?: string | null }) =>
  `${m.framework_id}:${m.control_id ?? ''}`;

/** Lower case, without accents: "regl" finds "Règlement". */
export function fold(text: string): string {
  return text
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase();
}

/** Every word of the query has to be in the code, the name or the framework. */
export function searchControls(options: ControlOption[], query: string): ControlOption[] {
  const words = fold(query).split(/\s+/).filter(Boolean);
  if (words.length === 0) return options;
  const codeStarts = (o: ControlOption) =>
    fold(o.control.reference_code).startsWith(words[0]) ? 0 : 1;
  return options
    .filter((o) => {
      const text = fold(`${o.control.reference_code} ${o.control.name} ${o.framework.name}`);
      return words.every((w) => text.includes(w));
    })
    .sort((a, b) => codeStarts(a) - codeStarts(b));
}

// Words that say nothing about the subject, in both languages. The register's
// own vocabulary is here too: "risque" is in every risk.
const STOP = new Set(
  (
    'dans pour avec sans sous entre vers leur leurs cette sont etre plus tout tous toute toutes ' +
    'risque risques organisation mise oeuvre gestion donne donnee donnees information ' +
    'informations securite systeme systemes employe employes utilisation controle controles ' +
    'with from that this their have been into through risk risks organization management data ' +
    'security system systems control controls'
  ).split(' '),
);

/**
 * Subjects that go by several words. A phishing risk and « Information security
 * awareness » share no word, all the more so when the risk is in French and the
 * framework in English. Patterns run on folded text.
 */
const SUBJECTS: [string, RegExp][] = [
  ['phishing', /hameconn|phishing|ingenierie sociale|social engineering|sensibilis|awareness/],
  ['access', /\bacces\b|\baccess\b|authenti|mots? de passe|password|privileg|identit|habilit/],
  ['leak', /\bfuites?\b|leak|exfiltr|divulgation|disclosure|confidential/],
  ['backup', /sauvegard|backup|restaur|\brestor/],
  ['malware', /rancon|ransom|malveill|malware|malicious|\bvirus/],
  ['supplier', /fournisseur|supplier|prestatair|sous-trait|externalis|outsourc|vendor/],
  ['network', /reseau|network|pare-feu|firewall/],
  ['patching', /vulnerabilit|correctif|\bpatch|mises? a jour/],
  ['continuity', /continuit|\bpannes?\b|interruption|disruption|reprise d.activite|redundan/],
  ['theft', /\bvols?\b|\btheft|\bstolen|appareils? mobile|terminaux|endpoint/],
  ['logging', /journalis|\blogging|\blogs?\b|surveillance|monitoring|detection/],
  ['crypto', /chiffre|encrypt|cryptogra/],
  ['fraud', /fraude?|blanchiment|laundering/],
  ['staff', /\bdeparts?\b|termination|\bhomme cle|competence/],
  ['configuration', /configuration|parametrage/],
];

/** What a text is about: its words cut to a stem, plus the subjects it names. */
function topics(text: string): Set<string> {
  const folded = fold(text);
  const words = folded
    .split(/[^a-z0-9]+/)
    .filter((w) => w.length >= 4 && !STOP.has(w))
    .map((w) => w.slice(0, 6));
  const subjects = SUBJECTS.filter(([, re]) => re.test(folded)).map(([name]) => `#${name}`);
  return new Set([...words, ...subjects]);
}

/**
 * The controls closest to a risk's text, best first. A word or subject shared
 * with few controls counts more than one found everywhere. Nothing shared, no
 * suggestion.
 */
export function suggestControls(options: ControlOption[], text: string, max = 5): ControlOption[] {
  const wanted = topics(text);
  if (wanted.size === 0) return [];
  const indexed = options.map((o) => ({ o, words: topics(o.control.name) }));
  const seenIn = new Map<string, number>();
  for (const { words } of indexed)
    for (const w of words) if (wanted.has(w)) seenIn.set(w, (seenIn.get(w) ?? 0) + 1);
  return indexed
    .map(({ o, words }) => {
      let score = 0;
      for (const w of words) {
        const n = seenIn.get(w);
        if (n) score += Math.log(1 + options.length / n);
      }
      return { o, score };
    })
    .filter((s) => s.score > 0)
    .sort((a, b) => b.score - a.score)
    .slice(0, max)
    .map((s) => s.o);
}
