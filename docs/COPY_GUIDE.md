# Copy guide

How OpenRisk writes the text the web application shows, in French and in English.
The voice rules live in `.claude/agents/marketing/copywriter.md`. This page adds
plain wording, error messages, dashes and the banned words.

## Plain wording

- Write for someone who is good at their job and has never opened OpenRisk.
- One idea per sentence, in the words people use. Name the thing and the action.
- Explain an acronym the first time a screen shows it, or use the full words.
- Cut slogans, abstractions and sentences that comment on the product.
- State the fact and stop. No aphorism ("A review with no corrective action is a
  story, not a review"), no "X, not Y" for effect, no "successfully", no greeting
  from the assistant, no "ready-made" or "at the heart of".
- Regulatory wording, frozen formulas and the glossary terms keep their wording.
- Never drop a fact, a warning or a limit, and never promise more than the code does.

## Error messages

Say, in this order and only when the code knows it:

1. what did not work, in the user's terms;
2. what happened to their data ("Nothing was saved.", "Your text is still here.");
3. what to do next.

No function name, no HTTP term, no blame, no bare "Failed". Do not invent a cause:
when it is unknown, say what did not work and what to try.

| Before | After |
|---|---|
| Update failed | The control could not be updated. Try again. |
| Erreur réseau | Le serveur ne répond pas. Vérifiez votre connexion, puis réessayez. |
| exportRisks failed | The risks could not be exported. Try again. |

## Dashes and hyphens

**Remove a dash that is not necessary.** A dash that joins parts of a sentence, a
title and its detail, or a term and its definition becomes a full stop, a colon, a
comma, parentheses, a `·` or different wording. Choose per string: replacing every
dash with a colon only creates another tic. An en dash (`–`) stays in a number
range (`0–10`) and nowhere else.

This is not a blanket ban on the em dash. It stays where it is necessary: a bare
`—` for a missing value, the dash before a quotation's author, and a string the
code parses. Anything else needs a written reason in the allowlist.

Hyphens follow the dictionary. French ones are spelling (`peut-être`,
`connectez-vous`) and stay. In English, write the closed form when it exists
(`resend`, `reanalyse`) and drop the hyphen when the phrase is as clear without it:
`exposed to the internet` for `internet-exposed`, `automatic mitigations` for
`auto-mitigations`. The same goes for French prefixes: `prérempli`, `réanalyser`,
`créé automatiquement` for `auto-créé`.

### Before and after, English

| Before | After |
|---|---|
| This link is no longer valid — it may have expired or already been used. | This link is no longer valid. It may have expired or already been used. |
| A rule chains actions — open a risk, alert, start an SLA — the moment an event happens. | A rule chains actions (open a risk, alert, start an SLA) the moment an event happens. |
| What an auditor asks about — not the file format. | What an auditor asks about, not the file format. |
| A delegation temporarily hands your rights to a colleague — during leave, for instance. | A delegation temporarily hands your rights to a colleague, during leave, for instance. |

### Before and after, French

French is written as French: a space goes before `:` `;` `?` `!` and `%`, and
inside « ». It is not the English sentence with the same mark in the same place.
When one language changes, review the other in the same pull request.

| Before | After |
|---|---|
| Vos réponses sont conservées — réessayez, rien n’est perdu. | Vos réponses sont conservées. Vous pouvez réessayer. |
| Chaîne rompue — le journal a été altéré | Chaîne rompue : le journal a été altéré |
| Aucun contrôle rattaché — le résiduel égale l'inhérent. | Aucun contrôle rattaché : le score résiduel est égal au score inhérent. |
| Risques, actifs, vulnérabilités, contrôles, CVE — une seule recherche. | Une seule recherche pour les risques, actifs, vulnérabilités, contrôles et CVE. |

## Banned words

Reword them in visible text. A word used literally (a step that really unlocks,
a field named `solution` in a sample payload) may stay; say so in the pull
request.

- **English** (the `copywriter.md` list): revolutionary, seamless, leverage,
  cutting-edge, game-changer, next-generation, empower, unlock, robust,
  world-class, and "solution" as a noun for the product.
- **French**: révolutionnaire, fluide, sans couture, tirer parti (and « levier »
  as a verb or slogan), de pointe, qui change la donne, nouvelle génération,
  autonomiser, débloquer, robuste, de classe mondiale, and « solution » as a
  noun for the product.

## The guard

`frontend/src/__tests__/emDash.test.ts` runs with `npx vitest run`. It reads the
syntax tree, so comments are never scanned. It checks every string literal,
template literal and JSX text in the `.ts` and `.tsx` files under `frontend/src`,
test files excepted, and every value of `en.json` and `fr.json`. A bare `—` passes,
unless it sits between other JSX children, is added with `+` or is an item of a
joined array. Other ways of gluing text with a bare dash are left to review.
Everything else needs an entry in `emDashAllowlist.ts`:

```ts
{ where: 'locales/en.json#some.key', text: 'the whole string', reason: 'why' },
```

`where` is the file under `src/`, or the catalogue file and key. `text` is the
whole string, and a template literal is written as in the source, with its
`${…}`. Occurrences are counted: add `times: 2` when a file holds the same string
twice. An entry that matches nothing fails, so delete it with its string. Banned
words, en dashes and hyphens are left to review.
