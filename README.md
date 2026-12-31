<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/opendefender-risk-stacked-dark.svg" />
    <img src="docs/brand/opendefender-risk-stacked-light.svg" alt="OpenDefender Risk logo" width="300" />
  </picture>

  # OpenDefender Risk

  **The GRC platform with an open-source core that links risks, assets, compliance, evidence and vendors.**

  Open a risk to see how its score was computed. Run it on your own server, or join the hosted beta.<br />
  COBAC, BCEAO and ANTIC Cameroon, next to ISO 27001, NIST CSF, SOC 2, DORA, NIS2 and more.

  [Website](https://opendefender.app/?utm_source=github&utm_medium=readme) ·
  [Self-host it](#quick-start-self-hosting) ·
  [Hosted beta, opening 18 January 2027](https://risk.opendefender.app/?utm_source=github&utm_medium=readme) ·
  [Discussions](https://github.com/opendefender/Risk/discussions)

  [![GitHub stars](https://img.shields.io/github/stars/opendefender/Risk?style=flat)](https://github.com/opendefender/Risk/stargazers)
  [![License: AGPL v3 + Commercial](https://img.shields.io/badge/license-AGPL%20v3%20%2B%20Commercial-blue.svg)](LICENSING.md)
  [![Latest release](https://img.shields.io/github/v/release/opendefender/Risk?include_prereleases)](https://github.com/opendefender/Risk/releases)
  [![CI](https://github.com/opendefender/Risk/workflows/CI%20Pipeline/badge.svg)](https://github.com/opendefender/Risk/actions/workflows/ci.yml)

  <img src="docs/assets/crq-dashboard.png" width="860" alt="Financial quantification screen: annual loss expectancy per risk, in FCFA" />

  **English** · [Français](README.fr.md)

  Part of the [OpenDefender](https://github.com/opendefender) ecosystem. Formerly named OpenRisk.
</div>

> If OpenDefender Risk is useful to you, a star helps other risk teams find it.

## What is it?

A risk never lives alone. It touches an asset, depends on a control, sometimes comes from a vendor, and one day you have to show an auditor what was done about it. OpenDefender Risk keeps those links in one web application, for risk teams, CISOs, compliance officers and consultants.

- **Risks you can explain.** `0.85 × 9.5 × 3.0 = 24.2 → Critical`: probability × impact × asset criticality. You can redo it by hand. Risks the system opens by itself (threat match, vulnerability rule, automation) do not get this formula when they are created.
- **Compliance.** Eighteen frameworks to import, from COBAC, BCEAO and ANTIC Cameroon to ISO 27001, SOC 2, DORA and NIS2, or your own in JSON. The text of the controls is reformulated and awaits professional review (Beta).
- **Evidence and audits.** Each file is hashed on upload and checked again on every download, and the audit trail detects tampering.
- **Assets, vulnerabilities, incidents, vendors.** A register for each, next to the risks, with approvals and automation to follow up (vendors in Beta).
- **Risk in money.** An annual loss for each risk whose loss amount and yearly frequency you entered, stored in XAF and shown in eleven currencies (Beta).

---

## Quick start (self-hosting)

You need Docker with Docker Compose, Git, and about 2 GB of RAM.

```bash
git clone https://github.com/opendefender/Risk.git
cd Risk
./install.sh
```

The installer asks for the email address of your administrator account (or take it from `./install.sh --admin-email you@example.com`), generates the keys and secrets, starts everything, and prints that address with a generated password. Then open `http://localhost:3000` and sign in. No account is ever created under an address you did not give. If you start the stack another way and set no `INITIAL_ADMIN_EMAIL`, the server creates no account: open `/setup` and create it there with the one-time setup token the server wrote to a file ([how](docs/SELF_HOSTING.md)). Running the installer again keeps your configuration and your account.

Going further: [upgrades and backups](docs/SELF_HOSTING.md) · [Kubernetes](docs/KUBERNETES_DEPLOYMENT.md) · [development setup](docs/LOCAL_DEVELOPMENT.md). Prefer not to host it? The [hosted beta](https://risk.opendefender.app/?utm_source=github&utm_medium=readme) opens on 18 January 2027.

---

## What you can do with it

Every line below comes from our [claim matrix](docs/MARKETING_CLAIM_MATRIX.md), the public file where each statement about the product is recorded with its proof. The last column gives the row to look up.

- **GA**: verified against the code and its tests. 28 lines today.
- **Beta**: available, but part of it is not proven yet or has a limit, which is written next to it. 43 lines today.

"Enterprise Edition code" means the module is not open source, but is free to self-host for your own organisation ([License](#license)). The product itself still ships as a release candidate.

### Track and score risks

| You can | Level | Good to know | Claim |
|---|---|---|---|
| Keep a risk register: create, edit, import, follow each risk through its lifecycle and timeline | **GA** | — | C-013 |
| Score your risks with one formula, probability × impact × asset criticality, and fixed thresholds | **GA** | Probability 0–1, impact 0–10, asset criticality 0.1–3. Critical from 7, high from 4, medium from 2 ([the code](backend/pkg/scoring/engine.go)). Risks the system opens by itself (threat match, vulnerability rule, automation) get it too; the change does not recalculate those it opened before. | C-014 |
| Open a score to see its terms, the linked assets and the working | Beta | Served by a dedicated API endpoint; list and detail responses were not checked for it. | C-096 |
| See a SmartScore (0–100, eight weighted factors) next to the risk score | **GA** | It never replaces the risk score. Depends on the plan on the hosted offer. | C-015 |
| Classify risks in your own categories and choose the SmartScore weights | Beta | Your own categories are created through the API only. The weights change the SmartScore only. The database tests of the categories were not run in the last sweep. | C-077 |
| Plan the treatment: mitigation plans with sub-actions and progress | **GA** | Sub-actions are available through the API only; no screen yet. | C-016 |
| Put a yearly cost on a risk (FAIR-style), computed in XAF and shown in eleven currencies | Beta | Per-risk figure on every hosted plan; portfolio dashboard and Monte-Carlo from Pro. No live run on a reproducible stack is recorded, and the projection chart clips its axis labels ([#655](https://github.com/opendefender/Risk/issues/655)). | C-004 |
| Change the status or owner of many risks at once, export them or delete them | Beta | Tested on the engine and the handler; no browser run is recorded. | C-079 |
| Define your own fields, without a schema migration | Beta | Definitions only, through the API: the fields cannot be filled in or shown on a risk yet. | C-078 |

### Know your assets and vulnerabilities

| You can | Level | Good to know | Claim |
|---|---|---|---|
| Inventory assets, their dependencies and their topology | **GA** | — | C-025 |
| Navigate the topology as a map and export it as an image | Beta | The drawing of the universe view and the PNG export have no test. | C-071 |
| Choose the attributes recorded for each asset category | Beta | Eight fixed categories; you cannot add a new one. | C-070 |
| Discover assets with ten collectors (AWS, Azure, Google Cloud, Kubernetes, Docker, VMware vCenter, Active Directory, Microsoft 365, GitHub, GitLab) and an on-premise agent (nmap) | Beta | Enterprise Edition code. The AWS and Azure collectors have no test, Google Cloud only has tests of its refusal paths; no scan against a real account is recorded. | C-006 |
| Keep a vulnerability register sorted from P1 to P4 | **GA** | A vulnerability known to be exploited (CISA KEV) is always P1. | C-026 |
| Bring in findings from Nessus, OpenVAS, Qualys VMDR, Microsoft Defender (Endpoint and Cloud), AWS Inspector and CrowdStrike Falcon Spotlight | Beta | Only Nessus has an end-to-end ingestion test. | C-072 |
| Receive findings through a webhook, with one token per integration | Beta | The token check itself has no test. | C-073 |
| Poll a scanner on demand or on a schedule (Defender for Endpoint, Defender for Cloud, CrowdStrike, Nessus, Qualys) | Beta | Enterprise Edition code. The schedule needs `VULN_LIVEPULL_ENABLED=true`, which the self-hosting Compose file does not pass yet; Defender for Cloud has no test. | C-074 |
| Attach a finding to the asset it concerns | Beta | Only when the match is certain; the others wait for your review. | C-075 |
| Write the rule that turns a finding into a tracked risk: severity, known exploitation, known asset | Beta | The risk it opens is a draft, linked to the asset and scored with its criticality. Tested on the rule, the ingestion and the opened risk, and run once on a live server with a made-up finding. | C-076 |

### Follow your compliance

| You can | Level | Good to know | Claim |
|---|---|---|---|
| Work with COBAC R-2016/04 and R-2024/01, BCEAO 15/2002/CM/UEMOA and ANTIC Cameroon Loi 2010/012 | Beta | Text reformulated, not yet reviewed by a professional ([#1469](https://github.com/opendefender/Risk/issues/1469)). | C-005 |
| Work with the UMOA Banking Commission's cybersecurity circular, n°011-2026/CB/CS, in force on 1 January 2027 | Beta | Same caveat. Deadlines are in the text of the controls; the product does not track the incident deadlines yet ([#1813](https://github.com/opendefender/Risk/issues/1813)), and the official self-assessment template is not included. | C-098 |
| Import fourteen other frameworks, from ISO 27001 to DORA ([full list](#compliance-content)) | Beta | Same caveat. | C-024 |
| Import your own framework from a JSON file | **GA** | 2 MiB and 2000 controls at most, all or nothing. No CSV, no OSCAL. | C-011 |
| Export a framework as JSON | **GA** | JSON only. | C-012 |
| See the gaps and produce a compliance report per framework | **GA** | — | C-021 |
| Get the status of your internal controls computed from their evidence and tests | Beta | Through the API only: the screens and figures still use the status set by hand ([#1429](https://github.com/opendefender/Risk/issues/1429), [#1465](https://github.com/opendefender/Risk/issues/1465)). Its database tests were skipped in the last sweep. | C-022 |
| Record exceptions per control | **GA** | Through the API only; no screen yet. | C-023 |
| Let work done for one framework count towards another | Beta | The resulting coverage is available through the API; no screen shows it yet. Only mapped controls count, on full matches backed by evidence. | C-081 |

### Keep evidence and pass audits

| You can | Level | Good to know | Claim |
|---|---|---|---|
| Keep an evidence library, see what is missing and what is about to expire | **GA** | — | C-031 |
| Trust the files: each one is hashed on upload and checked again on every download, and an altered file is never served | **GA** | Files uploaded before this feature are served flagged as unverified. A coordinated change of a file and its stored hash is not detected. | C-010 |
| Upload one piece of evidence and link it to several controls | Beta | Not tested across two frameworks. | C-080 |
| Run compliance audits that generate their remediation plans | **GA** | — | C-030 |
| Show who changed what: a hash-chained audit trail that detects tampering, which an admin can verify and export | **GA** | — | C-029 |

### Handle incidents and decisions as a team

| You can | Level | Good to know | Claim |
|---|---|---|---|
| Record incidents with their timeline and post-mortem | **GA** | — | C-027 |
| Run an incident from a War Room: timeline, task board, closing | Beta | No chat and no participant invitations ([#207](https://github.com/opendefender/Risk/issues/207)). | C-028 |
| Approve decisions through workflows, with delegations | **GA** | — | C-017 |
| Invite members into organisations, with seat limits | **GA** | — | C-018 |
| Give each person a role, and create personal access tokens | **GA** | — | C-019 |
| Automate the follow-up: rules triggered by events, SLA tracking and escalation | **GA** | Enterprise Edition code. | C-020 |
| Try an automation rule on real data, without side effects, before turning it on | Beta | Enterprise Edition code. | C-086 |
| Get notified in the console, by email, in Slack or in Microsoft Teams | Beta | The self-hosting Compose file does not pass the email settings yet, so add them to it to send email. The dispatcher that picks the channel has no test. Slack and Teams are Enterprise Edition code. | C-084 |
| Open a Jira or ServiceNow ticket from a finding, by hand or by rule | Beta | Tested against simulated servers only. Enterprise Edition code. | C-085 |

### Assess your vendors

| You can | Level | Good to know | Claim |
|---|---|---|---|
| Keep a vendor register, send questionnaires by link (no vendor account), get a 0–100 vendor score and reminders, and link vendors to assets and risks | Beta | The vendor score never changes a risk's score. Business and Enterprise hosted plans, and every self-hosted install. Reminders were not replayed live. | C-009 |

### Use threat intelligence and AI

| You can | Level | Good to know | Claim |
|---|---|---|---|
| Follow a threat list and dismiss what does not concern you | **GA** | Business and above on the hosted offer; every self-hosted install. | C-034 |
| Match public CVEs to your assets and enrich your vulnerabilities | Beta | Tested on simulated data; no run against the real NVD API is recorded. Depends on the plan on the hosted offer. | C-035 |
| Let a threat match open a risk that records where it came from | Beta | The new risk is linked to the asset and scored with its criticality. Tested on SQLite and PostgreSQL, and run once on a live server with a made-up CVE. | C-082 |
| Ask the AI advisor for treatment plans, emerging risks, an audit summary or an evidence analysis | Beta | Enterprise Edition code; depends on the plan on the hosted offer. When self-hosting, add your `ANTHROPIC_API_KEY` to the Compose file, which does not pass it yet. The path that calls a model has no recorded run. | C-036 |
| Use the advisor without an API key: fixed templates answer instead of a model | Beta | Unit-tested only ([#559](https://github.com/opendefender/Risk/issues/559)). | C-037 |

### Report and decide

| You can | Level | Good to know | Claim |
|---|---|---|---|
| Get a first view of your posture, from your own risks and controls, in under 8 minutes | Beta | The full activation suite has not yet passed in one run on CI. | C-002 |
| Follow an onboarding checklist that counts the work already done | Beta | The `profile` step cannot be deduced from existing data. | C-003 |
| Open an executive view of where you stand | Beta | Tested on the use case; no live run is recorded. | C-090 |
| Follow one security score out of 100 and what moved it | Beta | Separate from the score of each risk. No live run is recorded. | C-091 |
| See how your risks evolve over time | Beta | Needs some history first. No live run is recorded. | C-092 |
| Generate reports, keep them in a library and export the register | Beta | The export of the register has no test. | C-093 |
| Search risks, assets, vulnerabilities, controls, audits, reports and CVEs from one bar (⌘K) | Beta | Incidents, evidence, vendors and mitigation plans are not searched. | C-094 |
| Work in English or in French | Beta | A few screens, such as the board report, still have text in French only. | C-089 |

### Run it and connect it

| You can | Level | Good to know | Claim |
|---|---|---|---|
| Install with one command, and back up and restore with the scripts provided | Beta | Checked by an automated run on a fresh Ubuntu 24.04 machine, not at every version. | C-059 |
| Self-host with no cap on users, risks, assets, frameworks, rules, scans or approval workflows | Beta | The absence of caps rests on unit tests. Free for your own organisation, Enterprise Edition modules included ([License](#license)). | C-008 |
| Deploy on Kubernetes with the Helm chart | Beta | Tested on a kind cluster. ARM64 is not proven. | C-060 |
| Use the REST API, documented in OpenAPI 3.1 | Beta | How much of the live API the specification covers has not been measured. | C-083 |
| Monitor it: health and Prometheus metrics endpoints | Beta | The metrics endpoint was not tested in the last sweep. | C-088 |

### Security of the product

| Protection | Level | Good to know | Claim |
|---|---|---|---|
| Passwords hashed with Argon2id, random salt per hash | **GA** | — | C-038 |
| Password policy: length, character classes, weak passwords rejected | **GA** | — | C-039 |
| Signed access tokens that expire | **GA** | — | C-040 |
| Multi-factor authentication (TOTP and backup codes), locked after five wrong codes | **GA** | — | C-041 |
| Rate limits, stricter on sign-in | **GA** | — | C-042 |
| Security headers: CSP always, HSTS over TLS | **GA** | — | C-043 |
| Organisations isolated from each other, with cross-tenant probes that check it | Beta | Enforced by the application; PostgreSQL row-level security is not in place. | C-044 |
| Outbound requests to private and internal addresses blocked (SSRF guard) | **GA** | — | C-045 |
| Production refuses to start without its secrets | **GA** | — | C-046 |
| Integration credentials encrypted with AES-256-GCM and not returned by the API | Beta | No test asserts that an API response leaves them out. | C-087 |
| CycloneDX SBOMs and a `SHA256SUMS` file with release candidates since `v1.1.0-rc.7` | Beta | Nothing has yet shown that a failing dependency gate blocks a release. | C-007 |

---

## Before you choose

What is missing or not proven today:

- **Single sign-on is configured by the operator, not in the product.** Google, GitHub, Microsoft Entra and one SAML 2.0 identity provider are set with environment variables. SAML has not been tried with a commercial identity provider yet, and has no single logout. An account that has a password cannot switch to a provider.
- **No framework has been reviewed by a qualified professional** ([#1469](https://github.com/opendefender/Risk/issues/1469)).
- **Release artifacts and container images are not signed** ([#795](https://github.com/opendefender/Risk/issues/795)).
- **Evidence signatures are stored but never verified.** The chain of custody is recorded, but no screen shows it yet and its matrix row awaits verification; the tamper-evident vault is planned ([#380](https://github.com/opendefender/Risk/issues/380)).
- **No performance figure is published.** Benchmark code exists ([procedure](docs/LOAD_TESTING_PROCEDURE.md)), but no result has been published with its hardware and date.

---

## Compliance content

> **Reformulated, pending professional validation.** The control descriptions are rewordings, not the regulatory text. Have them reviewed by a qualified professional before relying on them in a real audit ([#1469](https://github.com/opendefender/Risk/issues/1469)).

Shipping a framework is not a certification, and OpenDefender Risk holds none.

<details>
<summary><b>The 18 frameworks, with edition, number of controls and scope</b></summary>

| Catalogue | Edition | Controls | Scope | Key |
|---|---|---|---|---|
| COBAC (CEMAC) — internal control | R-2016/04 | 45 | Internal-control obligations | `cobac` |
| COBAC (CEMAC) — IT risk | R-2024/01 | 85 | IT risk management and information-system security; articles 35 and 41 not covered, their text has not been read | `cobac-r-2024-01` |
| BCEAO / UEMOA — payment systems | Règlement 15/2002/CM/UEMOA | 56 | The regulation and its instructions in force, incl. e-money as amended by Instruction n°020 (2026) | `bceao` |
| UMOA — cybersecurity | Circulaire n°011-2026/CB/CS | 107 | Articles 4 to 46 and 49. Banks, credit, payment and e-money institutions, financial companies; not microfinance | `umoa-cyber-2026` |
| ANTIC (Cameroon) — cybersecurity | Loi 2010/012 | 25 | Obligations of operators and certification authorities | `antic-cm` |
| ISO/IEC 27001 | 2022 | 93 | Annex A controls | `iso27001-2022` |
| ISO/IEC 27005 | 2022 | 28 | Process activities, clauses 5–10 | `iso27005-2022` |
| ISO 22301 | 2019 | 32 | Clauses 4–10, with sub-clauses of 8.2 and 8.4 | `iso22301-2019` |
| ISO 31000 | 2018 | 22 | Principles, framework components, process activities | `iso31000-2018` |
| NIST Cybersecurity Framework | 2.0 | 22 | Categories (6 functions) | `nist-csf-2.0` |
| NIST SP 800-53 | Rev. 5 | 287 | SP 800-53B MODERATE baseline only (controls and enhancements), not the full catalogue | `nist-800-53-r5` |
| CIS Critical Security Controls | 8 | 18 | Family level: the 18 controls, not the safeguards | `cis-v8` |
| SOC 2 (Trust Services Criteria) | 2017 (rev. 2022) | 51 | Common Criteria and the A, C, PI, P criteria | `soc2-tsc` |
| PCI DSS | 4.0 | 12 | Family level: the 12 core requirements, not the sub-requirements | `pci-dss-4.0` |
| HIPAA Security Rule | 45 CFR Part 164 Subpart C | 22 | Administrative, physical, technical, organisational and documentation standards | `hipaa-security` |
| GDPR (EU 2016/679) | 2016 | 22 | Key operational articles only | `gdpr-2016-679` |
| NIS2 (EU 2022/2555) | 2022 | 77 | Art. 20, 21, 23 and the annex of Implementing Regulation (EU) 2024/2690 | `nis2-2022-2555` |
| DORA (EU 2022/2554) | 2022 | 105 | Entity-facing paragraphs of art. 5–30, and art. 45 | `dora-2022-2554` |
| SOX (Sarbanes-Oxley) | 2002 | 11 | Seven statutory sections and four IT general control areas (SEC Release 33-8810) | `sox-2002` |

</details>

---

## Check it yourself

The levels follow one rule: a `VERIFIED` row in the matrix is GA, a `PARTIAL` row is Beta. Only our `product-verifier` review can set `VERIFIED`. A statement marked `MOCKED` or `ABSENT` in the matrix never appears here as something that exists. Last full sweep: 17 December 2026; rows C-070 to C-096 were added on 19 December.

<details>
<summary><b>Code and tests behind each claim</b></summary>

| Claim | Code and tests |
|---|---|
| C-002 | `tests/e2e/activation.spec.ts` |
| C-003 | `backend/internal/infrastructure/repository/gorm_activation_backfill_test.go` |
| C-004 | `backend/pkg/crq/` |
| C-005 | `backend/pkg/compliance/catalog_test.go` (`TestExpectedControlCounts`) |
| C-006 | `backend/internal/scanner/collectors/` |
| C-007 | [matrix](docs/MARKETING_CLAIM_MATRIX.md) |
| C-008 | `backend/pkg/entitlements/selfhosted_test.go` |
| C-009 | `backend/internal/application/tprm/` › `score_assessment_test.go`, `public_assessment_test.go` · `backend/pkg/vendorscore/vendorscore_test.go` |
| C-010 | [matrix](docs/MARKETING_CLAIM_MATRIX.md) |
| C-011 | [matrix](docs/MARKETING_CLAIM_MATRIX.md) |
| C-012 | [matrix](docs/MARKETING_CLAIM_MATRIX.md) |
| C-013 | `backend/internal/application/risk/` › `create_risk_test.go`, `import_risks_test.go` · UI `frontend/src/features/risks/` |
| C-014 | `backend/pkg/scoring/engine.go` · `backend/pkg/scoring/scorer_test.go` (`TestCalculate_Nominal_Cases`, `TestToCriticality_Thresholds`) · `backend/internal/application/risk/open_system_risk_test.go` (`TestOpenSystemRisk_Success`) |
| C-015 | `backend/pkg/scoring/smart.go` · `backend/pkg/scoring/smart_test.go` |
| C-016 | `backend/internal/application/mitigation/` › `create_plan_usecase_test.go`, `complete_subaction_usecase_test.go` |
| C-017 | `backend/internal/application/governance/` › `governance_test.go`, `approval_ownership_test.go` |
| C-018 | `backend/internal/application/membership/` › `invitations_test.go`, `seat_quota_test.go` |
| C-019 | `backend/internal/middleware/pat_roles_test.go` (`TestPATRoles_ScopedAdminTokenFailsRoleGuards`) |
| C-020 | `backend/internal/application/automation/` › `engine_test.go`, `sla_test.go` |
| C-021 | `backend/internal/application/compliance/` › `gap_analysis_test.go`, `generate_compliance_report_test.go` |
| C-022 | `backend/internal/application/controlstatus/` › `compute_test.go` · [docs/adr/0012-control-status-engine.md](docs/adr/0012-control-status-engine.md) |
| C-023 | `backend/internal/application/controlexception/control_exception_test.go` |
| C-024 | `backend/pkg/compliance/catalog_*.go` · `backend/pkg/compliance/catalog_test.go` (`TestExpectedControlCounts`) |
| C-025 | `backend/internal/application/asset/` › `create_asset_test.go`, `topology_test.go` · UI `frontend/src/features/assets/` |
| C-026 | `backend/internal/application/vulnerability/vulnerability_test.go` · `backend/pkg/vulnprio/vulnprio_test.go` |
| C-027 | `backend/internal/handler/incident_handler_test.go` (`TestIncidentE2EFlow`, `TestIncident_CrossTenant`) · `backend/internal/application/incident/postmortem_test.go` |
| C-028 | `frontend/src/features/incidents/WarRoom.tsx` |
| C-029 | `backend/internal/infrastructure/audittrail/plugin_test.go` · `backend/internal/handler/audit_trail_e2e_test.go` (`TestAuditTrail_TamperingIsDetectedThroughTheRepository`) |
| C-030 | `backend/internal/application/complianceaudit/` › `create_audit_test.go`, `generate_remediations_test.go` |
| C-031 | `backend/internal/application/evidence/` › `usecases_test.go`, `missing_test.go` · `backend/internal/infrastructure/workers/evidence_expiry_worker_test.go` |
| C-034 | `backend/internal/application/threatintel/threatintel_test.go` |
| C-035 | `backend/pkg/cti/nvd_cpe_test.go` · `backend/internal/application/vulnerability/cti_enrich_test.go` |
| C-036 | `backend/internal/application/ai/ai_test.go` |
| C-037 | `backend/pkg/ai/factory.go` · `backend/pkg/ai/template_advisor_test.go` (`TestNewAdvisor_FallsBackToTemplateWithoutKey`) |
| C-038 | `backend/internal/auth/password_hasher.go` · `backend/internal/auth/password_hasher_test.go` (`TestArgon2id_HashAndVerifyRoundTrip`, `TestArgon2id_SaltIsRandomPerHash`) |
| C-039 | `backend/pkg/pwpolicy/` · `backend/pkg/pwpolicy/pwpolicy_test.go` |
| C-040 | `backend/pkg/auth/` · `backend/pkg/auth/jwt_test.go` (`TestValidateAccessToken_Expired`, `TestValidateAccessToken_RejectsTypedTokens`) |
| C-041 | `backend/pkg/otp/`, `backend/internal/handler/auth/` · `backend/internal/handler/auth/mfa_challenge_e2e_test.go`, `backend/internal/handler/auth/mfa_regenerate_backup_codes_e2e_test.go` |
| C-042 | `backend/internal/middleware/ratelimit.go`, `backend/internal/middleware/auth_limits.go` · `backend/internal/middleware/ratelimit_test.go`, `backend/internal/middleware/auth_limits_test.go` |
| C-043 | `backend/internal/middleware/` · `backend/internal/middleware/securityheaders_test.go` (`TestSecurityHeaders_EmitsCSP`, `TestSecurityHeaders_EmitsHSTSOverTLS`) |
| C-044 | `backend/internal/security/isolation/registry.go` · `backend/internal/security/isolation/coverage_test.go` (`TestEveryParameterisedRouteHasAnIsolationDecision`), `backend/internal/security/crosstenant/suite_test.go` |
| C-045 | `backend/pkg/netguard/` · `backend/pkg/netguard/netguard_test.go` |
| C-046 | `backend/cmd/server/` · `backend/cmd/server/production_secrets_test.go` |
| C-059 | `scripts/install.sh`, `scripts/backup.sh`, `scripts/restore.sh` · [`selfhost-install.yml`](.github/workflows/selfhost-install.yml) |
| C-060 | `helm/openrisk/` · [`helm-kind.yml`](.github/workflows/helm-kind.yml) |
| C-070 | `backend/internal/domain/asset_schema_test.go` (`TestAssetCategories_Complete`) |
| C-071 | `frontend/src/features/attackSurface/__tests__/` › `layerModel.test.ts`, `universeLayout.test.ts`, `topology.test.tsx` |
| C-072 | `backend/internal/application/vulnerability/` › `integrations_test.go`, `vulnerability_test.go` (`TestIngest_NessusFinding_NormalizesAndPrioritizes`) |
| C-073 | `backend/internal/handler/vuln_webhook_handler_test.go` (`TestParseWebhookFindings`) |
| C-074 | `backend/internal/vulnscan/livepull/livepull_test.go` · `backend/internal/application/vulnerability/livepull_test.go` |
| C-075 | `backend/internal/application/vulnerability/correlate_test.go` (`TestCorrelator_ConfidentMatchAttributes`) |
| C-076 | `backend/internal/domain/vuln_risk_rule_test.go` · `backend/internal/application/vulnerability/risk_auto_test.go` (`TestIngest_EnabledRule_CreatesAndLinks`) · `backend/internal/infrastructure/vulnrisk/creator_test.go` (`TestRiskCreator_Success`) |
| C-077 | `backend/internal/application/risk/` › `category_scope_test.go`, `compute_smart_score_test.go` |
| C-078 | `backend/internal/service/custom_field_service_test.go` (`TestCustomField_TenantIsolation`) |
| C-079 | `backend/internal/application/bulk/engine_hooks_test.go` · `backend/internal/handler/bulk_operation_handler_test.go` |
| C-080 | `backend/internal/application/evidence/usecases_test.go` (`TestCreate_LinksToSeveralControls`) |
| C-081 | `backend/pkg/compliance/crosswalks.go` · `backend/internal/application/compliance/inherited_coverage_test.go` |
| C-082 | `backend/internal/infrastructure/ctimatch/matcher.go` · `backend/internal/infrastructure/ctimatch/matcher_test.go` (`TestAutoRiskCreator_Success`) |
| C-083 | [docs/openapi.yaml](docs/openapi.yaml) |
| C-084 | `backend/internal/infrastructure/automation/notifier.go` · `backend/pkg/notify/chatops_test.go` |
| C-085 | `backend/pkg/ticketing/ticketing_test.go` · `backend/internal/application/vulnerability/ticketing_test.go` |
| C-086 | `backend/internal/application/automation/dryrun_test.go` (`TestDryRun_HasNoSideEffects`) |
| C-087 | `backend/pkg/crypto/aes.go` · `backend/internal/infrastructure/credrekey/rekey_test.go` |
| C-088 | `backend/cmd/server/health_wiring_test.go` · [docs/MONITORING_SETUP_GUIDE.md](docs/MONITORING_SETUP_GUIDE.md) |
| C-089 | `frontend/src/i18n/__tests__/parity.test.ts` |
| C-090 | `backend/internal/application/dashboard/executive_dashboard_test.go` |
| C-091 | `backend/internal/application/score/` › `get_score_test.go`, `history_test.go` |
| C-092 | `backend/internal/handler/trend_status_handler_test.go` |
| C-093 | `backend/internal/application/reportjob/report_job_usecases_test.go` |
| C-094 | `backend/internal/application/search/global_search_test.go` |
| C-096 | `backend/internal/application/risk/get_score_working_test.go` |
| C-098 | `backend/pkg/compliance/catalog_umoa_cyber_2026.go` · `backend/pkg/compliance/catalog_umoa_cyber_test.go` · `backend/pkg/onboarding/templates_test.go` (`TestSuggestedFrameworks_UMOACyberCircular`) |

</details>

`node scripts/ci/check-readme-paths.mjs` fails when this page cites a path or a test name that does not exist. It runs on every pull request.

---

## Architecture

A Go API, a React frontend, PostgreSQL and Redis. Several organisations can share one installation. Decisions are recorded in [docs/adr/](docs/adr/).

<details>
<summary><b>Components, and where to find them in the code</b></summary>

Each component is described from code that exists; the directory is where to check it. The Eventing and Workers rows are Beta (C-047, C-048): not every part was verified in the last sweep.

| Component | What exists | Where |
|---|---|---|
| Frontend | React 19, TypeScript, Zustand, Tailwind, React Router; one folder per feature | `frontend/src/features/`, `frontend/src/App.tsx` (routes) |
| API | Go and Fiber v2 REST API under `/api/v1`; handlers and middleware (authentication, RBAC, plan gates, rate limits, security headers) | `backend/internal/handler/`, `backend/internal/middleware/`, `backend/cmd/server/main.go` (composition root) |
| Domain and use cases | Entities without framework imports; one use case per file | `backend/internal/domain/`, `backend/internal/application/` |
| Shared engines | Risk score, SmartScore, FAIR quantification, compliance catalogues, vendor score, plan entitlements | `backend/pkg/scoring/`, `backend/pkg/crq/`, `backend/pkg/compliance/`, `backend/pkg/vendorscore/`, `backend/pkg/entitlements/` |
| PostgreSQL 16 | One database through GORM repositories; versioned SQL migrations. Tenant-scoped queries filter on `tenant_id`; a route registry and a cross-tenant probe suite check it | `migrations/`, `backend/internal/infrastructure/repository/`, `backend/internal/security/isolation/coverage_test.go`, `backend/internal/security/crosstenant/suite_test.go` |
| Redis | Cache, rate-limit counters, pub/sub channels | `backend/internal/infrastructure/redis/`, `backend/internal/middleware/ratelimit.go`, `backend/pkg/events/events.go` (channel names) |
| Eventing | Redis pub/sub between the API and the workers; a transactional outbox in PostgreSQL relayed to browsers over Server-Sent Events. No external message broker | `backend/pkg/events/`, `backend/internal/application/realtime/outbox_relay_test.go`, [docs/adr/0010-realtime-transactional-outbox.md](docs/adr/0010-realtime-transactional-outbox.md) |
| Workers | Background workers started inside the server process: score recalculation, scans, reminders, expiries, reports, outbox relay, retention | `backend/internal/infrastructure/workers/` |
| Integrations | Asset collectors, ticketing, OSV and NVD lookups, email; outbound requests go through an SSRF guard | `backend/internal/scanner/collectors/`, `backend/pkg/ticketing/`, `backend/internal/infrastructure/osv/`, `backend/pkg/netguard/` |
| AI | One `Advisor` interface: an Anthropic-backed advisor when `ANTHROPIC_API_KEY` is set, a deterministic template advisor otherwise | `backend/pkg/ai/`, `backend/internal/application/ai/` |

PostgreSQL row-level security is proposed, not implemented
([docs/adr/0011-postgres-row-level-security.md](docs/adr/0011-postgres-row-level-security.md)).
Architecture decisions: [docs/adr/](docs/adr/).

</details>

---

## Roadmap

Nothing in this section is available today. Module status lives in
[ROADMAP.md](ROADMAP.md); the work lives in GitHub milestones:

- [v1.0 — Launch](https://github.com/opendefender/Risk/milestone/21): will include the catalogue review record ([#1469](https://github.com/opendefender/Risk/issues/1469)).
- [trust-v1](https://github.com/opendefender/Risk/milestone/11): will sign release artifacts and images ([#795](https://github.com/opendefender/Risk/issues/795)).
- [Release 1.4 — Evidence Fabric](https://github.com/opendefender/Risk/milestone/15): will add the tamper-evident evidence vault ([#380](https://github.com/opendefender/Risk/issues/380)).
- [Release 1.5 — Governed AI](https://github.com/opendefender/Risk/milestone/16)
- [Release 1.6 — IT-native & Ecosystem](https://github.com/opendefender/Risk/milestone/17)

A comparison with other GRC vendors will be published with
[#406](https://github.com/opendefender/Risk/issues/406); this README carries none.

---

## Documentation

| Document | Purpose |
|---|---|
| [docs/SELF_HOSTING.md](docs/SELF_HOSTING.md) | Install, upgrade and back up a self-hosted instance |
| [docs/LOCAL_DEVELOPMENT.md](docs/LOCAL_DEVELOPMENT.md) | Development environment |
| [docs/KUBERNETES_DEPLOYMENT.md](docs/KUBERNETES_DEPLOYMENT.md) | Kubernetes deployment |
| [docs/API_REFERENCE.md](docs/API_REFERENCE.md) | API reference |
| [docs/PRICING.md](docs/PRICING.md) | Hosted plans and what a self-hosted install gets |
| [docs/MARKETING_CLAIM_MATRIX.md](docs/MARKETING_CLAIM_MATRIX.md) | Every public claim with its proof |
| [docs/adr/](docs/adr/) | Architecture decision records |

---

## License

The core is open source under **AGPL-3.0**: you can self-host, study, modify and redistribute it. The Enterprise Edition modules (AI advisor, automation, discovery collectors, scanner polling, ticketing, Slack and Teams, OAuth2 sign-in) are not open source, but they are free to self-host for your own organisation.

| | What | Covers |
|---|---|---|
| 1 | What the AGPL lets anyone do: use, study, modify, share, sell and host | The core |
| 2 | What you may self-host free of charge, for your own organisation, with no cap | The core and the Enterprise Edition modules |
| 3 | What needs a commercial agreement: reselling the modules, passing on copies, or providing them to others as a service (exceptions in `LICENSE.commercial`) | The Enterprise Edition modules |

When you self-host, AI answers written by a model need your own provider account and API key; without one, built-in templates answer. [`LICENSING.md`](LICENSING.md) explains each case.

<details>
<summary><b>The three licences in detail</b></summary>

OpenDefender Risk is **open-core**:

- **Community Edition** (the core GRC platform) — **GNU AGPL v3.0** ([`LICENSE`](LICENSE)).
  Free to self-host, study, modify and redistribute. The AGPL's network clause
  means anyone running a **modified** core as a hosted service must offer its users
  the source of that version.
- **Enterprise Edition** (the modules listed above) — **OpenRisk Commercial License**
  ([`LICENSE.commercial`](LICENSE.commercial)). Not open source. Free for internal
  self-hosting; reselling it or hosting it for third parties needs a commercial agreement.
- **The design system** (`frontend/design-system/` and `frontend/src/shared/ds/`)
  — **Apache License 2.0** ([`frontend/design-system/LICENSE`](frontend/design-system/LICENSE)).
  Deliberately permissive: the tokens and primitives are meant to be copied and
  extended, including by commercial code. Attribution lives in
  [`NOTICE`](frontend/design-system/NOTICE). Apache-2.0 grants no trademark
  rights — the OpenRisk and OpenDefender names and logos are not licensed by it.

Source files declare their edition via their `SPDX-License-Identifier` header
(`AGPL-3.0-only`, `LicenseRef-OpenRisk-Commercial` or `Apache-2.0`). The
authoritative boundary between the three is [`LICENSING.md`](LICENSING.md).

For commercial licensing: **licensing@opendefender.app**

</details>

---

## Contributing and support

- Contributing: [CONTRIBUTING.md](CONTRIBUTING.md)
- Bugs and requests: [GitHub issues](https://github.com/opendefender/Risk/issues)
- Discussions: [GitHub discussions](https://github.com/opendefender/Risk/discussions)
- Security reports: [SECURITY.md](SECURITY.md)
