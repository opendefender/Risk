# 0020 — The exposure score credits finished mitigations only

Status: **accepted**
Decided under D-089 on 2027-01-01, recorded as D-187 (#2037, #1680)
Related: ADR 0016 (critical incident floor), D-184 (#2001, validation by a second person)

## Context

`risks.mitigation_effectiveness` is the share of the loss a plan is expected to remove. The
financial model reads it that way: target residual ALE, set against the cost of the plan.
The exposure score read the same field as a reduction already in place. An organisation with
no mitigation was told that applied mitigations removed 19.9 points, and finishing a
mitigation changed nothing, because the plans were only read for a risk with no declared
figure, and never for the organisation.

## Options

- (a) Progress of the plans alone. Ignores what the analyst declared, and a plan at 50 %
  lowers the score although a half-deployed measure may protect nothing.
- (b) A second stored field, "achieved effectiveness". One more number to keep by hand, and
  the same mistake is possible again.
- (c) Expected effectiveness × progress. Uses both facts, but still credits unfinished work.
- (d) Expected effectiveness × share of finished plans.

## Decision

Option (d), one rule for a risk and for the organisation (`scoring.CreditFor`):

```
expected = declared effectiveness, or 0.90 when the risk has plans and none is declared
achieved = expected × finished plans ÷ plans (cancelled plans left out)
```

1. **Only the achieved share lowers the score.** The expected one is returned beside it
   (`mitigation.planned_*`) and shown under its own name. It includes
   risks that declare a reduction with no plan; they are counted and the screen says so.
2. **Finished** is the rule the risk closure uses: every step done or, without steps, status
   `DONE`. It is read from the steps, not from the stored progress.
3. **The organisation** takes the mean over its whole register, as before.
4. **Unreadable plans** give no credit and no count. Unknown is not "no plan".
5. The critical incident floor bounds the expected score too.
6. `FormulaVersion` 2.3 → 2.4. Stored snapshots are not recomputed.
7. The financial model does not change.

## Consequences

- Organisations that declared an effectiveness without finishing the plans see their score
  rise when this ships. The history shows a step, explained by the version of each point.
- All the plans of a risk weigh the same. Cost and expected reduction per plan are #929.
- 0.90 is an assumption, kept from formula 2.3. The screen says when it is used.
- A plan that is 90 % done gives nothing until it is finished; the count of finished plans
  says where things stand.
- The counts are returned to every member, with or without `mitigations:read`: they explain a
  score the member already sees, and carry no title, person or cost.
- Cancelling the unfinished plans of a risk raises its share of finished ones. Cancelling takes
  a reason (#1965) and is in the audit trail.
- When #2001 is merged, "finished" must also mean validated by somebody else, in
  `CountPlansByRisk`. Until then the score follows the rule of `develop`.
