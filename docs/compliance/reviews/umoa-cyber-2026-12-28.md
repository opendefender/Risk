# UMOA cybersecurity catalogue (`umoa-cyber-2026`): source record for content 1.0.0

- **Issue:** #1891
- **Status:** written and checked against the official text by agents. This record is not a
  professional sign-off: no qualified UMOA compliance reviewer has signed it, and
  `Catalog.Review` stays `unreviewed` (D-120). A qualified reviewer can sign from this
  record (#1469).
- **Date:** 2026-12-28
- **Content version:** 1.0.0
- **Catalogue:** `backend/pkg/compliance/catalog_umoa_cyber_2026.go`, 107 controls

## Source

Circulaire n°011-2026/CB/CS relative au dispositif de cybersécurité des établissements
agréés et des compagnies financières dans l'UMOA. Issued by the UMOA Banking Commission,
adopted in Abidjan on 1 December 2026, 50 articles and one annex, 30 pages.

- URL: https://www.cb-umoa.org/sites/default/files/2026-12/CIRCULAIRE%20N%C2%B0%20011-2026-CB-CS%20RELATIVE%20AU%20DISPOSITIF%20DE%20CYBERSECURITE%20DES%20ETABLISSEMENTS%20AGREES%20ET%20DES%20COMPAGNIES%20FINANCIERES%20DANS%20LUMOA.pdf
- Downloaded on 2026-12-28, 1,934,039 bytes, SHA-256
  `f06f34822d14fc92460460b5de7f8b4fa2af6fb4e7000ca98d97182712ec00b9`.
- The PDF is a scan with no text layer. All 30 pages were rendered as images and read.

## Coverage

Articles 4 to 46 and article 49 each have at least one control. The number in a code is the
article. The letter is ours: `SourceReference` gives the exact paragraph and points.

| Article | Why it has no control |
|---|---|
| 1 | Purpose. Stricter national rules prevail; stated by the text, nothing to assess. |
| 2 | Definitions. Used inside the controls (major incident, EBIS, PCAC, licensed institution). |
| 3 | Proportionality. Applies to every control, so it is in the catalogue description. |
| 47 | An option ("peut participer"), not a duty. |
| 48 | The eighteen-month period. Carried by UMOA-CYB-49A. |
| 50 | Entry into force. Carried by UMOA-CYB-49A and the catalogue description. |

Parts of covered articles left out on purpose:

- Art. 10 point 14 and art. 11 point 4 are residual clauses ("toute activité nécessaire").
- Art. 24 par. 3 lets the institution assess more often; it adds no duty.
- Art. 46 last paragraph binds the BCEAO national office, not the institution.
- The annex lists example risks. Art. 41 refers to it as a presentation, not a requirement.

## Independent check

The `compliance-officer` agent, which did not write the controls, compared all 107 with the page
images on 2026-12-28. First pass: 95 matched, 11 had drifted wording and 1 was mis-cited; none
was invented and every deadline was right. Corrected before release: 09A, 10C, 10D, 18A, 24A,
27A, 29A, 31B, 34D, 37A, 37D, 38B, with additions to 05B, 10A, 20A, 34A and 42A.

Second pass, same day, on the corrected text: 107 out of 107 match. The same agent proposed
most of the replacement wording, so this pass checks it against the source but is not a fresh
pair of eyes.

## Readings to confirm by the qualified reviewer

1. Art. 4 par. 2 opens the exemption to "un établissement agréé autre qu'un EBIS ou une
   holding bancaire". A financial company is not an "établissement agréé" (art. 2, points 11
   and 26), so UMOA-CYB-04B says the exemption is not open to it.
2. Art. 46 par. 5 requires the Commission's templates for "la notification et les rapports".
   The 36-hour declaration is not named, so UMOA-CYB-46B does not mention a template.
3. Art. 49: UMOA-CYB-49A gives the period (six months from 1 January 2027), not a computed
   calendar date, because the text does not say how the period is counted.
4. Art. 35 par. 3: the operational security centre binds regional EBIS only.
5. Art. 34 par. 2 lets certificates replace only the audit rights of the institution or
   financial company. UMOA-CYB-34D therefore says the Commission's own rights are not
   covered; the text does not state this expressly.

## Gaps

1. No qualified UMOA compliance professional has signed.
2. The templates the Banking Commission is to communicate (art. 46 and 49) were not available.
3. No mapping to other frameworks, `bceao` included. BCEAO-SP-3 and BCEAO-SURV-2 set other
   incident deadlines under other texts; both sets apply and neither replaces the other here.
4. The circular on risk management that art. 22 and 38 refer to was not read.
5. The catalogue is French only.
