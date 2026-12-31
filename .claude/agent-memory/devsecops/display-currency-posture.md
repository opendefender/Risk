---
name: display-currency-posture
description: Tenant display currency (crq.SupportedCurrencies) and the AI board amount guard - #1821 review 2026-12-31, PASS, LOW guard gaps
metadata:
  type: project
---

#1821 (c322e78d, 2026-12-31) PASS: TND/DZD/CAD added to the closed set. The code is allowlisted on write, on read and in the presenter; the tenant comes from the session.

LOW, fixed in the same PR: `pkg/ai/amount_guard.go` knew ISO codes but missed "5 000 DA", "41 327 DT", "2 MDT" and English "5,000 Canadian/Tunisian dollars/dinars" (adjective between number and name).

**Why:** the guard has its own currency list, separate from `crq.SupportedCurrencies`, and no test compares them.
**How to apply:** when a currency is added, check the guard for local abbreviations and adjective forms, not only the ISO code. Verify the gap still exists before citing it.
