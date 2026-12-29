# All catalogues: check against the official texts (#1893)

- **Reviewer:** an agent. **This is not a sign-off.** `Catalog.Review` stays `unreviewed` for
  all 17 catalogues until a qualified person signs (D-120, #1469).
- **Date:** 2026-12-28, completed on 2026-12-29 with the official files the owner downloaded
- **Scope:** the 17 catalogues importable on 2026-12-28, 918 controls before this change, 928 after.
  `umoa-cyber-2026` (107 controls, #1891) came later and has its own record, `umoa-cyber-2026-12-28.md`.
- **For the human reviewer:** [a-relire-2026-12-28.md](a-relire-2026-12-28.md) (in French).

## Result

No framework is invented, and no cited article or clause number was found to be invented, apart from the four SOX IT
citations (#1188). Three
kinds of real errors were found and corrected: wrong numbering (ISO 27005), citations with no
source or an incomplete one (SOX, COBAC), and text that did not say what the article says
(ANTIC, COBAC, GDPR, SOX). The French text of DORA and NIS2 was the one first published, without
the corrections the Official Journal made since.

"Wording" below says whether each description was compared with the text of what it cites.

| Catalogue | Content checked → now | Controls | Codes and titles | Wording | Corrected |
|---|---|---|---|---|---|
| `nist-800-53-r5` | 1.0.0 → 1.0.1 | 287 | generated from NIST; the 287 are exactly the moderate baseline of SP 800-53B | generated; identical to the PDF, parameters aside | AU-2, AU-12 (raw link markup) |
| `nist-csf-2.0` | 1.0.0 | 22 | 22/22 match | compared, 22/22 | none |
| `hipaa-security` | 1.0.0 | 22 | 22/22 match | compared, 22/22 | none |
| `nis2-2022-2555` | 1.0.0 → 1.0.1 | 77 | generated from the OJ | generated, verbatim | Art.23(4)(e) (corrigendum), RE2690-13.3 (page footer) |
| `dora-2022-2554` | 1.0.0 → 1.0.1 | 105 | generated from the OJ | generated, verbatim | Art.25(1), 26(1), 26(2), 26(3), 26(4), 26(6), 26(7), 26(8), 27(1), 27(3), 30(3), 45 (corrigenda) |
| `gdpr-2016-679` | 1.0.0 → 1.0.1 | 22 | 22/22 match | compared (EN, then FR), 5 drifts | Art.9, 17, 20, 22, 33 |
| `sox-2002` | 1.0.0 → 1.1.0 | 10 → 11 | 6/6 sections match; 4 ITGC had no source | compared | added SOX-301; changed SOX-404, 802, 806, 906, ITGC-AC, CM, OP, PD |
| `antic-cm` | 1.0.0 → 1.0.1 | 25 | 25/25 articles exist | compared with the signed text, 18 drifts | AUDIT-2, RES-1 to RES-3, SI-1 to SI-6, CONT-1, ACC-1 to ACC-4, VP-2, CERT-1, SIG-1 |
| `cobac` | 1.0.0 → 1.0.1 | 45 | 45/45 articles exist | compared, **secondary source**, 10 drifts | GOV-1, GOV-2, AUDIT-1, PERM-1, AI-1, GR-1, EXT-1, SI-1, LIM-1, REP-3 |
| `bceao` | 2.0.0 | 56 | see [bceao-2026-12-25.md](bceao-2026-12-25.md) | compared on 2026-12-25, not repeated | none |
| `iso27001-2022` | 1.0.1 | 93 | 93/93 match | **not checked** (no licensed copy) | none |
| `iso22301-2019` | 1.0.0 → 1.0.1 | 32 | 32/32 numbers match | **not checked** | title of 8.4.2 |
| `iso27005-2022` | 1.0.0 → 2.0.0 | 19 → 28 | 5 rows under a wrong number; 9 clauses missing (6.3, 6.5, 8.4, 8.6.2, 10.2, 10.4, 10.6 to 10.8) | **not checked** | added 6.4, 6.5, 8.6.1, 8.6.2, 8.6.3, 10.4 to 10.8; changed 5, 6.3, 8.3, 8.4, 8.5, 10.2; retired 8.6 |
| `iso31000-2018` | 1.0.0 | 22 | 14/14 clause numbers match; the 8 principle names were not in the preview | **not checked** | none |
| `soc2-tsc` | 1.0.1 | 51 | 51/51 codes exist; titles are ours | **not checked** | none |
| `pci-dss-4.0` | 1.0.1 → 1.0.2 | 12 | 11/12 titles match | compared with v4.0.1, requirement level only | title of requirement 4 |
| `cis-v8` | 1.0.0 | 18 | 18/18 match | **not checked** | none |

## What was wrong

- **COBAC-GOV-2** asked for a review of the internal control charter every three years. Art. 22
  asks for an examination **every year** and an update at least every three years.
- **COBAC-REP-3** sent the compliance report to the COBAC. Art. 147 sends it to the executive
  body, with a copy to the General Secretariat by 31 March.
- **Other COBAC rows** cited one article for duties held by its neighbours (14 → 14 and 15,
  25 → 25 and 26, 36 → 35 and 36, 45 → 45 to 47, 57 → 56 and 57, 82 → 80 and 82), or asked for
  more than the article does (EXT-1, LIM-1).
- **ANTIC-ACC-2** presented art. 34 as a duty to take content down. It is a condition that
  releases the host from liability.
- **ANTIC-SI-2** put the Agency's visa on the intrusion protection of art. 26(4). The visa of
  art. 26(3) covers the mechanisms of art. 26(2), so it moved to SI-1.
- **SOX ITGC rows** cited "SOX ITGC (COSO), Domain …", which does not exist (#1188). They now cite
  SEC Release No. 33-8810 (2007), section II.A.1.d, guidance to management that names the four areas
  as examples. The rows are conditional, as the guidance is, and their evidence examples are ours.
- **SOX-404** left out the exemption of section 404(c); **SOX-906** left out "in all material respects".
- **COBAC-GOV-1** also gave the board the approval of the risk policy under art. 14; it is art. 15.
- **Eleven other ANTIC rows** (RES-1 to RES-3, SI-3 to SI-6, CONT-1, ACC-1, ACC-3, ACC-4) did not say
  whom their article binds. **AUDIT-2** said "at least once a year" where art. 32 says each year or
  when circumstances require. **SI-3, SI-4, SI-6 and ACC-4** also dropped a condition or part
  of the duty. **SIG-1** cited art. 18 for an equivalence set by art. 17.
- **GDPR** Art.17 told processors to act where the text says other controllers; Art.9, 20, 22 and 33
  dropped conditions or added a duty.
- **SOX-806** included a confidential reporting channel. That is section 301, now `SOX-301`.
  **SOX-802** was written as a general retention duty; it is a criminal provision, and the
  five-year retention binds the accountants who audit an issuer.
- **ISO 27005** (#1035): risk criteria are 6.4 (were 6.3), the Statement of Applicability is 8.5
  (was 8.4), the treatment plan 8.6.1 (was 8.5), residual risk acceptance 8.6.3 (was 8.6), monitoring
  10.5 (was 10.2). 6.3, 6.5, 8.4, 8.6.2, 10.2, 10.4 and 10.6 to 10.8 were missing or held another meaning.
- **Generated text carried debris:** RE2690-13.3 ended with the Official Journal's page footer, AU-2
  and AU-12 showed raw links. The generators now strip both, and a test refuses markup in any row.
- **DORA and NIS2** are generated from the act as first published. `cmd/catalogsync` now applies
  the French corrigenda that touch a quoted article, and fails if one no longer matches.

## Sources

| Catalogue | Source read on 2026-12-28 |
|---|---|
| `nist-800-53-r5`, `nist-csf-2.0` | https://github.com/usnistgov/oscal-content (SP 800-53 rev. 5 release 5.2.0; CSF 2.0) |
| `hipaa-security` | https://www.ecfr.gov/current/title-45/part-164/subpart-C (text at 2026-12-01) |
| `gdpr-2016-679` | https://eur-lex.europa.eu/eli/reg/2016/679/oj |
| `nis2-2022-2555` | https://eur-lex.europa.eu/eli/dir/2022/2555/oj · https://eur-lex.europa.eu/eli/reg_impl/2024/2690/oj · corrigendum http://data.europa.eu/eli/dir/2022/2555/corrigendum/2025-07-24/oj |
| `dora-2022-2554` | https://eur-lex.europa.eu/eli/reg/2022/2554/oj · corrigenda http://data.europa.eu/eli/reg/2022/2554/corrigendum/2024-10-25/oj and http://data.europa.eu/eli/reg/2022/2554/corrigendum/2025-07-30/oj |
| `sox-2002` | https://www.govinfo.gov/content/pkg/PLAW-107publ204/html/PLAW-107publ204.htm · as amended https://www.govinfo.gov/content/pkg/COMPS-1883/pdf/COMPS-1883.pdf (section 404(c)) · https://www.sec.gov/files/rules/interp/2007/33-8810.pdf (pages 19 and 20) |
| `antic-cm` | https://art.cm/sites/default/files/documents/loi_2010-012_cybersecurite_cybercriminalite.pdf |
| `cobac` | https://basereglementaire.com/ , one page per article (secondary; the site itself says only the official version is authentic) |
| `iso27005-2022` | table of contents, https://cdn.standards.iteh.ai/samples/80585/7bca93ac16fd426a9bc717cadc9284d9/ISO-IEC-27005-2022.pdf |
| `iso22301-2019` | table of contents, https://cdn.standards.iteh.ai/samples/75106/93796e84e77c4ea283721dff7333671e/ISO-22301-2019.pdf |
| `iso31000-2018` | table of contents (redline), https://cdn.standards.iteh.ai/samples/65694/7ced163880234659809e5202d306b3a4/ISO-31000-2018.pdf |
| `iso27001-2022` | table of contents of ISO/IEC 27002:2022 (redline), whose controls Annex A lists, https://cdn.standards.iteh.ai/samples/75652/0430bd40787c42488cea9c48525b8fc2/ISO-IEC-27002-2022.pdf |
| `soc2-tsc` | criteria codes in NIST's crosswalk, https://www.nist.gov/itl/applied-cybersecurity/privacy-engineering/american-institute-certified-public-accountants-aicpa |
| `pci-dss-4.0` | PCI DSS v4.0.1, copy hosted by Middlebury College, https://www.middlebury.edu/sites/default/files/2025-01/PCI-DSS-v4_0_1.pdf |
| `cis-v8` | https://www.cisecurity.org/controls/cis-controls-list |

### Official files supplied by the owner on 2026-12-29

The owner downloaded these from the publishers. SHA-256, first 16 characters.

| File | SHA-256 | Result |
|---|---|---|
| DORA (FR) | `e88558b2460095ae` | 105/105 rows found word for word, corrigenda aside |
| NIS2 (FR) · 2024/2690 (FR) | `06d7535339614204` · `d917d6a5809a9983` | 77/77 rows found word for word, corrigendum aside |
| GDPR (FR) | `5b67a45c2529b7bc` | the French text confirms the five corrections |
| NIST SP 800-53 rev. 5 · SP 800-53B | `fc63bcd61715d018` · `8a9dae903c2e4924` | 287/287 statements and titles; baseline identical |
| NIST CSF 2.0 (EN) | `3c31f46fee98cac0` | 22/22 titles and codes |
| HIPAA Security Rule, CFR 2025 | `4698cbe33bd5c931` | same standards as eCFR |
| PCI DSS v4.0.1 | `5e6b9093b84007b9` | 12/12 titles after correction; each description fits its requirement |
| ANTIC, signed French scan · English | `a9fc408faefd975d` · `f2fa6ace2167abb8` | see gap 7 |
| BCEAO, 8 files | same bytes as bceao.int | the texts read on 2026-12-25, so that record still holds |

The SOX file is the same Public Law 107-204 already read. A French CSF 2.0 was supplied; the
catalogue is in English, so it was not used.

## Gaps

1. No qualified professional has signed any catalogue.
2. **COBAC:** the official text was not reached. beac.int did not answer, and sgcobac.org now
   redirects to an unrelated commercial site: do not link to it. No sign was found that
   R-2016/04 was repealed, but that rests on a web search only.
3. **ISO, SOC 2, CIS:** only codes and titles were checked. Descriptions need a licensed copy
   (D-145-open). The ISO 27005 rows added or changed here extend the
   clause titles with our own reading; their content is not verified.
4. **Editions:** PCI SSC retired v4.0 on 31 December 2024 (#1796); CIS is at v8.1 (#1797). A
   revision of ISO 22301 is reported in progress, with 2019 still the published edition.
5. **Coverage** is not the subject here. These catalogues are partial by design: SOC 2 privacy has
   8 of 18 criteria (#1790), NIST CSF stops at categories (#1789), GDPR groups articles (#1791).
6. **DORA Art.26(4)** still reads "test groupé de pénétration". The corrigendum replaces "test de
   pénétration" across the regulation "dans la forme grammaticale appropriée", which may cover this
   phrase. It was left as published, for the reviewer to decide.
7. **ANTIC:** the copies of art. 24 disagree. The signed French scan says providers inform users of
   the "**in**existence de moyens techniques" to secure their communications; the French copy on
   art.cm and the English version say "existence". RES-1 follows the last two. A Cameroonian lawyer should
   decide. Press sources also report a draft law to replace Loi 2010/012; none was found adopted.
8. **GDPR:** the Digital Omnibus proposal would change art. 33 (96 hours). It was not law in
   October 2026, the date of the latest source found.
9. **ISO 22301** rows cite "Article". #1194 asks for "Clause"; the row texts are in French, so the
   right French term is left to the reviewer.
10. The 29 crosswalk links between frameworks were not checked.
11. **Tenants who already imported a corrected catalogue keep their rows.** Re-importing adds the
    new codes and rewrites none. ISO 27005 is the exception: five held controls take their correct
    number in the same framework, with their status and evidence, and text the tenant did not edit
    may take the new wording. The old 8.6 covered both approval and acceptance: its status goes to
    8.6.3 and 8.6.2 starts as not implemented, so a partial status on 8.6.3 must be confirmed by the
    tenant. 6.4 now also asks to keep the criteria current. Rows imported before provenance was
    recorded are recognised by their shipped name. The import is refused, and names the control, when
    such a row was renamed or when the new number is already used by another control.
12. **SOX-802:** the seven years of SEC Rule 2-06 were read on
    https://www.law.cornell.edu/cfr/text/17/210.2-06, a reproduction; eCFR did not answer.
