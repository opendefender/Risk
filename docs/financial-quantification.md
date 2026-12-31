# Financial quantification

How the product turns what you enter into an annual loss. The same calculation feeds the
risk register, the financial tab of a risk, the quantification page, the dashboards, the
exports and the board report. Decisions: [ADR 0019](adr/0019-entered-amounts-only.md).

## When a risk has an amount

A risk is **quantified** when both of these are entered:

- a **loss amount**: the loss per occurrence (SLE), or at least one of its parts (fines,
  data loss, other direct cost, or downtime hours with an hourly cost);
- an **annual frequency** (ARO) above zero.

Without both, the risk reads "Non quantifié" and enters no total. No value is assumed from
its criticality. A field left at zero counts as not entered.

When some risks are quantified and others are not, the total adds the quantified ones and
says how many: "3 risques sur 12 chiffrés". It is partial, since the others are left out.
Closed risks are never counted.

The plan cost adds every treatment cost entered, including on risks not quantified yet. The
ROSI only counts the quantified ones, so it cannot be recomputed from that total.

## Calculation

| Figure | Formula |
|---|---|
| Loss per occurrence (SLE) | the value entered, else downtime hours × hourly cost + fines + data loss + other direct cost |
| Annual loss (ALE) | SLE × ARO |
| Residual ALE | ALE × (1 − expected effectiveness of the treatment) |
| ROSI | (ALE − residual ALE − treatment cost) / treatment cost |

The P10, P50, P90 and P95 figures and the loss curve come from a Monte Carlo run over the
quantified risks (10,000 draws, fixed seed, PERT distribution around the SLE). Risks are
drawn independently of each other: no correlation is modelled.

## Currency

Amounts are typed and shown in the organisation's currency and stored in XAF. The rate, its
date and its source are in the financial tab of a risk, in the methodology panel of the
quantification page, and in the board and executive reports. Today the source is a table
built into the product; an operator can override its USD rate with `XAF_USD_RATE`, which is
then cited as the administrator's, dated from the start of the server. It is not a live feed.

The rate is applied when an amount is read. If the table changes, an amount typed in euros
is shown at the new rate. A board report keeps the amount and the rate of the day it was
generated.

## Board report

The report states the exposure, how many risks it adds up, the method, the assumptions and
the rate. With no quantified risk it reads "Non quantifiée" with the number of risks left
to quantify. A report generated before this rule shows no total, because it came from a
fixed value per criticality. Its text is not changed, so an amount quoted there remains, and
such a draft can no longer be approved.

The annual loss is an estimated average: a given year can cost less, or much more. It is not
an accounting figure.
