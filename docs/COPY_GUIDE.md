# Copy guide

How OpenRisk writes the text the web application shows, in French and in English.
The voice rules live in `.claude/agents/marketing/copywriter.md`; this page adds
the em dash rule and the banned words.

## The em dash

This is **not a blanket ban on the em dash**. It is a habit to break: sentences
stitched together with a long dash read as machine-written.

**The default is to rewrite.** A dash that joins parts of a sentence becomes a
full stop, a colon, a comma, parentheses or different wording. Choose per
sentence: replacing every dash with a colon only creates another tic.

The dash is **kept** in three cases:

| | Case | Examples |
|---|---|---|
| A | Placeholder for an empty value | `—`, `— (progress unavailable)` |
| B | Wrapper around a list option | `— Select —`, `— Choisir —` |
| C | Separator in a title, label or definition | `Audit report — AI`, `Low — sandbox, no real data`, a glossary term and its definition |

**Exception.** Anywhere else, a dash may stay only with a written reason why it
reads better than a full stop, a colon, a comma or different wording. A rewrite
never drops a fact or a warning, and never claims more than the product does.

### Before and after, English

| Before | After |
|---|---|
| This link is no longer valid — it may have expired or already been used. | This link is no longer valid. It may have expired or already been used. |
| A rule chains actions — open a risk, alert, start an SLA — the moment an event happens. | A rule chains actions (open a risk, alert, start an SLA) the moment an event happens. |
| What an auditor asks about — not the file format. | What an auditor asks about, not the file format. |
| A delegation temporarily hands your rights to a colleague — during leave, for instance. | A delegation temporarily hands your rights to a colleague, during leave, for instance. |

### Before and after, French

French is written as French: a space goes before `:` `;` `?` `!` and `%`, and
inside « ». It is not the
English sentence with the same mark in the same place. When one language changes,
review the other in the same pull request.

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
test files excepted, and every value of `en.json` and `fr.json`. A bare `—` that
stands for a missing value and a `— option —` wrapper pass on their own; a bare
`—` that joins two pieces of text does not. Everything else needs an entry in
`emDashAllowlist.ts`:

```ts
// A title, label or definition (category C).
...labels('features/x/Panel.tsx', 'Audit report — AI'),
// Anything else, with the reason.
{ where: 'locales/en.json#some.key', text: 'the whole string', reason: 'why' },
```

`where` is the file under `src/`, or the catalogue file and key. `text` is the
whole string, and a template literal is written as in the source, with its
`${…}`. Occurrences are counted: add `times: 2` when a file holds the same string
twice. An entry that matches nothing fails, so delete it with its string. The
guard does not scan for banned words, nor for an en dash (`–`) used the same way:
that is a review step.
