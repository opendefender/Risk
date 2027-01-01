# OpenDefender Risk licensing

OpenDefender Risk (formerly OpenRisk) has an **open-source core**. Its Enterprise
Edition modules are **not open source**, but they are **free to self-host** for your
own organization. This file says what you may do with each part.

| Part | License | SPDX in file headers | License file |
|---|---|---|---|
| **Community Edition (CE)**: the core | **GNU AGPL v3.0** | `AGPL-3.0-only` | [`LICENSE`](LICENSE) |
| **Enterprise Edition (EE)**: the modules listed below | **OpenRisk Commercial License** | `LicenseRef-OpenRisk-Commercial` | [`LICENSE.commercial`](LICENSE.commercial) |
| **Design system**: `frontend/design-system/` and `frontend/src/shared/ds/` | **Apache License 2.0** | `Apache-2.0` | [`frontend/design-system/LICENSE`](frontend/design-system/LICENSE) |

The license names and identifiers keep the former product name, OpenRisk.

This file explains the licenses; it does not replace them. If an explanation differs
from a license text, the license text applies. One section is not an explanation:
"Additional permission under GNU AGPL version 3 section 7" is a grant. It is part of
the license terms of the core and supplements `LICENSE`.

## What you may do

There are three separate cases. The first comes from an open-source license. The
second comes from OpenDefender's commercial policy. The third needs a contract.

| | 1. What the AGPL lets you do | 2. What you may self-host free of charge | 3. What needs a commercial agreement |
|---|---|---|---|
| **Code covered** | The core only. | The Enterprise Edition modules, alongside the core. | The Enterprise Edition modules. |
| **Legal basis** | The GNU AGPL v3.0, in [`LICENSE`](LICENSE). | For the modules: the free grant in [`LICENSE.commercial`](LICENSE.commercial), section 2. For the core: still the AGPL. | A paid agreement with OpenDefender. The reserved uses are in [`LICENSE.commercial`](LICENSE.commercial), section 4. |
| **What it allows** | Use, study, modify, share, sell and host the core, for any purpose. | Run the whole product in production for your own organization, and copy, modify and back it up. | Resell the modules, or provide them to others as a service. |
| **Price** | Free. | Free. No subscription, no license key, no cap on users or instances. | Set by the agreement. |
| **Main condition** | Follow the AGPL, including its source-code duties. | Internal use only. | Follow the agreement. |

### 1. What you may freely do with the AGPL code

This covers the core: every file that is neither in the Enterprise Edition list nor
in the two design system directories.

- You may use, study, modify, share and sell it, for any purpose.
- You may also host it for others, even as a competing service. We add no
  restriction to the AGPL.
- If you share copies, you must pass on the source code and the same freedoms.
- If you modify the core and let people use it over a network, you must offer those
  users the source code of your modified version (AGPL section 13).

These rights do not extend to the Enterprise Edition modules. Today the repository
has no core-only build. The backend does not compile without the Enterprise Edition
files, so anyone who wants to share or host the core alone must first remove or
replace those modules.

### 2. What you may use free of charge when you self-host

This covers the Enterprise Edition modules, running with the core. Any person or
organization may use them in production for its own internal use, with no
subscription and no cap on users or instances. You may modify them for that use and
keep backups.

| Situation | Free self-hosting? |
|---|---|
| Your company and the companies in its group, including a group IT company that hosts the instance | Yes |
| You rent a cloud server, or use a build, registry or backup service, for your own instance | Yes |
| Your auditor, a regulator or a supplier signs in to take part in your work | Yes |
| A contractor runs your instance, on servers you own or rent in your own name from someone else | Yes. The contractor may charge for its work. |
| An outside provider both supplies the infrastructure, itself or through its own group, and runs the instance for you | No, see part 3 |
| A consultant manages clients' programs from the consultant's own instance | No, see part 3. The consultant may work in each client's own instance. |

The exact definitions are in [`LICENSE.commercial`](LICENSE.commercial), section 3.

**Third-party services are not included.** Some modules connect to services such as a
cloud provider, Jira, ServiceNow, Slack or an AI provider. You use your own accounts
and pay your own fees.

**AI features need your own provider account and API key.** The backend reads the key
from the `ANTHROPIC_API_KEY` environment variable. The Docker Compose files in this
repository do not pass that variable yet. Until they do, put the key in your `.env` file
and add `ANTHROPIC_API_KEY: ${ANTHROPIC_API_KEY:-}` to the `environment` of the
`backend` service. Never write the key itself in the Compose file. Anthropic is the only
AI provider supported today. The free grant includes no AI service and covers no
provider fees. With a key, the AI features send the data they need to that provider,
under your own agreement with it. Without a key, no AI provider is called: only the
built-in deterministic templates answer. The templates also answer when a call to the
provider fails.

**The grant is lasting.** We cannot withdraw it for a version already published under
it; it ends only for someone who breaches it, as section 9 of
[`LICENSE.commercial`](LICENSE.commercial) explains. Later versions or new modules may come with other terms, and paid modules may come
to our hosted service. Neither changes your rights in the versions you already have.

### 3. What is reserved for paid services or commercial licenses

This covers the Enterprise Edition modules, and services that OpenDefender provides.
You need a commercial agreement to:

- sell, resell, rent or sublicense the Enterprise Edition modules;
- provide them to third parties as a hosted, managed or SaaS service, whether or not
  you are paid;
- include them in a product or service you provide to third parties;
- give copies of them to third parties, beyond the cases
  [`LICENSE.commercial`](LICENSE.commercial) allows.

Paid services from OpenDefender, such as any paid plan on its hosted service, are also
outside the free grant.

The core is not reserved. An organization that cannot accept the AGPL's terms may ask
us for a commercial license to the core instead.

Contact: **licensing@opendefender.app**

## What is in the Enterprise Edition

| Module | What it does today |
|---|---|
| **AI** | GRC assistant, board report, treatment plan suggestions, emerging risks, evidence analysis and audit report. See the API key note in part 2. |
| **Automation** | The rule engine, its templates and dry run, and Slack and Microsoft Teams alerts. A webhook and an SMS gateway can be configured and tested, but rules do not send to them yet ([#1036](https://github.com/opendefender/Risk/issues/1036)). |
| **Discovery collectors** | Asset discovery connectors for cloud and on-premise sources, with their console screens. |
| **Scanner polling** | Pulling findings from vulnerability scanners. |
| **Ticketing** | Jira and ServiceNow tickets. |
| **OAuth2 sign-in** | Google, GitHub and Microsoft Entra. It signs in an account already linked to the provider. It creates an account when someone accepts an invitation with a provider, or when the operator allowed the domain of their verified address. It never adds a link to an account that has a password. |

**SAML 2.0 sign-in** is part of the Enterprise Edition too. It is off until the operator
gives the metadata of their identity provider, and it follows the same account rules as OAuth2.

Email and password sign-in, multi-factor authentication, personal access tokens and
tenant isolation are part of the AGPL core.

## Enterprise Edition path list

These paths are under `LicenseRef-OpenRisk-Commercial`. A path that ends with `/`
covers every file below it, except the files named in the next section. Each file also
states its license in its header. If the list and a header disagree, the header
decides.

<!-- BEGIN ee-paths -->

**AI**

- `backend/internal/application/ai/`
- `backend/internal/application/board/`
- `backend/internal/handler/ai_handler.go`
- `backend/internal/handler/board_report_handler.go`
- `backend/internal/handler/board_report_handler_test.go`
- `backend/pkg/ai/`
- `frontend/src/features/ai/`
- `frontend/src/features/reports/BoardReportPage.tsx`
- `frontend/src/features/reports/__tests__/BoardReportApproval.test.tsx`
- `frontend/src/features/reports/__tests__/boardExposure.test.tsx`

**Automation and outbound channels**

- `backend/internal/application/automation/`
- `backend/internal/domain/automation_templates.go`
- `backend/internal/handler/automation_handler.go`
- `backend/internal/handler/automation_ops_handler.go`
- `backend/internal/infrastructure/automation/`
- `backend/pkg/notify/chatops.go`
- `backend/pkg/notify/outbound.go`
- `frontend/src/features/automation/`

**Discovery collectors, scanner polling and ticketing**

- `backend/internal/scanner/collectors/`
- `backend/internal/vulnscan/livepull/`
- `backend/pkg/ticketing/`
- `frontend/src/features/infrastructure/`

**Single sign-on**

- `backend/internal/handler/oauth2_azure_identity.go`
- `backend/internal/handler/oauth2_azure_identity_test.go`
- `backend/internal/handler/oauth2_azure_tenant_test.go`
- `backend/internal/handler/oauth2_flow_test.go`
- `backend/internal/handler/oauth2_handler.go`
- `backend/internal/handler/oauth2_invitation.go`
- `backend/internal/handler/oauth2_invitation_test.go`
- `backend/internal/handler/oauth2_password_account_test.go`
- `backend/internal/handler/oauth2_providers_test.go`
- `backend/internal/handler/oauth2_state_cookie_test.go`
- `backend/internal/handler/saml2_flow_test.go`
- `backend/internal/handler/saml2_handler.go`
- `backend/internal/handler/saml2_handler_test.go`
- `backend/internal/infrastructure/samlsp/`
- `backend/internal/handler/sso_mfa_test.go`
- `backend/internal/handler/sso_session.go`
- `backend/internal/handler/sso_session_test.go`

<!-- END ee-paths -->

## Exceptions to the Enterprise Edition path list

These test files are inside a listed directory, but their header is `AGPL-3.0-only`.
They are part of the core and the AGPL applies to them.

<!-- BEGIN ee-exceptions -->

- `backend/internal/application/automation/channels_ssrf_test.go`
- `backend/internal/application/automation/executions_test.go`
- `frontend/src/features/automation/__tests__/channelsView.test.tsx`

<!-- END ee-exceptions -->

## Additional permission under GNU AGPL version 3 section 7

The core and the Enterprise Edition modules are built into one program. This
permission lets you use and modify that program without having to put the modules under
the AGPL.

OpenDefender grants it for all the code of the core, with or without a license header,
whose copyright OpenDefender holds or that it may license under the
[contributor agreement](CLA.md). It also applies to the versions of the core published
in this repository under `AGPL-3.0-only` before this text was added. It does not cover
third-party code, which stays under its own license.

> If you modify this Program, or any covered work, by linking or combining it with the
> Enterprise Edition modules, or if you receive it already combined with them, the
> licensors of this Program grant you additional permission to run, modify, propagate
> and convey the resulting work without licensing those modules under the GNU Affero
> General Public License. The Corresponding Source of the resulting work, including the
> Corresponding Source to be offered under section 13, need not include the source code
> of those modules. It must include the Corresponding Source of everything else in the
> resulting work, including your modifications to this Program.
>
> "Enterprise Edition modules" means the files that OpenDefender publishes under
> `LicenseRef-OpenRisk-Commercial`, and versions of those files modified as
> `LICENSE.commercial` allows. Code taken from this Program stays under the GNU Affero
> General Public License, even if it is placed in one of those files.
>
> This permission does not extend to any other code that is incompatible with the GNU
> Affero General Public License.

This permission gives you no right in the Enterprise Edition modules themselves. Those
rights come only from [`LICENSE.commercial`](LICENSE.commercial).

## Why the core is under the AGPL

The AGPL also covers use over a network. Anyone who offers a **modified** core as a
hosted service must give its users the source code of that modified version. The AGPL
does not forbid a competing service.

Copyright is held by OpenDefender and the project's contributors. Outside contributions
are accepted under the [contributor agreement](CLA.md), so that OpenDefender can keep
offering the code under more than one license.

## Why Apache-2.0 for the design system

Exactly two directories are Apache-2.0, not AGPL:

| Directory | What it is | Why it is Apache-2.0 |
|---|---|---|
| `frontend/design-system/` | The design tokens (`openrisk.tokens.css`) and their README. | Our website shares them, and we want others to copy and extend them. |
| `frontend/src/shared/ds/` | The basic components: buttons, badges, fields, dialogs, tabs and their utilities. | Enterprise Edition code imports them, and third parties copy them. |

The owner settled this boundary on 2026-08-31 (D-014 and D-016 in
[`docs/DECISIONS.md`](docs/DECISIONS.md)).

[`frontend/design-system/NOTICE`](frontend/design-system/NOTICE) carries the attribution
for **both** directories, and the register of components taken from other projects.

Files next to them stay `AGPL-3.0-only`, unless they are in the Enterprise Edition list.
That includes `frontend/src/shared/ui.tsx`, `frontend/src/shared/EmptyState.tsx` and
everything else under `frontend/src/shared/`.

Apache-2.0 grants copyright and patent rights. It grants **no trademark rights**:
"OpenRisk" and "OpenDefender", their logos and product names are not licensed by it
(Apache-2.0 section 6).

## Third-party licenses

Third-party libraries remain under their own licenses. This project does not relicense
them.

The same tree builds the AGPL core and the Enterprise Edition. A dependency may
therefore only carry a license that both can ship: permissive licenses and public-domain
dedications, plus file-level MPL-2.0. GPL, LGPL, AGPL, SSPL, BUSL, Hippocratic and
non-commercial licenses are refused. The accepted list and its per-package exceptions
are in [`security/license-policy.yaml`](security/license-policy.yaml). The license gate
([`.github/workflows/license-gate.yml`](.github/workflows/license-gate.yml)) fails any
change that brings in a dependency outside it. Adding a license to that list is a
licensing decision and goes through [`docs/DECISIONS.md`](docs/DECISIONS.md).
