# 0019 — A financial amount is shown only when it was entered

Status: **accepted**
Rule set by the owner on 2026-12-29. Mechanism decided under D-089, recorded as D-178 (#1880)
Related: #756, #1849, #1863, #1867 (earlier partial fixes)

## Context

An organisation in EUR that had entered no amount read "Aucun risque quantifié" on the
dashboard, "0,2 M EUR d'exposition annualisée" in the register and "103 500 000 FCFA" in its
board report. Three causes: a fixed loss per criticality stood in for missing amounts, each
screen decided for itself when to hide it, and the board report had its own model in FCFA.

The owner decided that no exposure is shown without an entered amount.

## Decision

1. **One definition.** `domain.Risk.IsQuantified`: a loss amount and an annual frequency, both
   above zero. An amount without a frequency gives no annual loss, and assuming one would
   be another invented figure.
2. **One calculation.** `pkg/crq` computes; the financial summary use case adds up. The
   dashboards, the reports and the board report read that summary. The register computes
   its own sum from a lighter read, with the same function per risk. A test compares the
   five screens for an organisation in EUR and one in XAF.
3. **The reference values are deleted**, not hidden: from the engine, the register, the
   financial tab, the SmartScore and the board report.
4. **Every total says what it adds up** ("3 risques sur 12 chiffrés"), and the rate, its
   date and its source are given in the financial tab of a risk, the methodology panel, and
   the board and executive reports. A rate set by the operator is cited as such.
5. **The board report freezes its exposure** (`board_reports.exposure_snapshot`). Earlier
   reports have none: they show no total, with the mention "Montant retiré (ancienne
   méthode)". An approved narrative is left as it was signed, with any amount it quotes. A
   draft of the former method can no longer be approved.
6. **A generated board narrative may not carry another amount.** If the text written by the
   language model contains a sum that is not the report's exposure, it is dropped for the
   deterministic text. The check knows the usual ways of writing a sum, not all of them: the
   reviewer still reads the draft before approving it.

### SmartScore

The financial factor used the reference values too. With nothing entered it is now "not
measured": weight 0, the other weights brought back to 100 %. Scores therefore move with no
change in the risk itself: a critical risk around 75 goes to about 72, a low one from 24 to
about 27, and some cross a band.

| Option | Why not |
|---|---|
| Keep a neutral 50 % for the factor | Still a figure nobody entered |
| Let stored scores refresh when a risk is next edited | Two methods side by side, with no way to tell |
| **Version the model, recompute once, keep the previous score** | Chosen |

- `smart_formula_version` says which model gave a stored score (`smart-2.0.0`).
- At boot, one pass recomputes the scores of an older version.
- The score replaced is kept and shown beside the new one: "Avant le changement de méthode
  de calcul, le score était de 75".
- The factor is listed as "Non mesuré", with the weights really applied.

The main score (probability × impact × asset criticality) does not change.

## Consequences

- Totals fall, often to nothing, for organisations that had entered no amount. The release
  notes say so in English and French.
- Daily exposure snapshots taken before this change are not compared with new ones: the
  quarterly change is blank until a comparable snapshot exists.
- Migration 0099 only adds columns.
- A score is stored only when every signal could be read; otherwise the next boot retries.
- Amounts stay stored in XAF, and the rate in force when an amount was typed is not kept.
  If the built-in table changes, the amount shown in another currency moves with it.
- The scale of the financial factor (full weight at 50 M XAF of annual loss) is unchanged.
  It grades an entered amount and is never shown as one.
