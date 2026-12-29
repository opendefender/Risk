# Copyright Notice

## OpenRisk — Risk Management Platform with an Open-Source Core

**Copyright © 2024-2026 OpenDefender Contributors**

---

## License

OpenRisk is **open-core** and ships as two editions in one repository, plus one
permissively-licensed layer that both editions share:

| Edition / layer | License | SPDX header |
|---|---|---|
| **Community Edition (CE)** — the core GRC platform | **GNU AGPL v3.0** ([`LICENSE`](./LICENSE)) | `AGPL-3.0-only` |
| **Enterprise Edition (EE)** — modules that are not open source, free to self-host | **OpenRisk Commercial License** ([`LICENSE.commercial`](./LICENSE.commercial)) | `LicenseRef-OpenRisk-Commercial` |
| **Design system** — `frontend/design-system/` and `frontend/src/shared/ds/` | **Apache License 2.0** ([`frontend/design-system/LICENSE`](./frontend/design-system/LICENSE)) | `Apache-2.0` |

Source files declare their license in their `SPDX-License-Identifier` header.
[`LICENSING.md`](./LICENSING.md) is the **authoritative boundary** between the three;
where this file and `LICENSING.md` disagree, `LICENSING.md` wins.

The design system is deliberately permissive — it is meant to be copied and
extended, including by commercial code — and its attribution notice is
[`frontend/design-system/NOTICE`](./frontend/design-system/NOTICE), which covers
both directories. The "CANNOT relicense" and AGPL §13 points below apply to the
Community Edition, **not** to those two directories.

**Key points for the Community Edition (AGPLv3):**

- ✅ You **CAN** use, modify and distribute it — including commercially.
- ✅ You **CAN** self-host it, for yourself or inside your organisation.
- ⚠️ You **MUST** preserve the copyright and license notices.
- ⚠️ You **MUST** release your modified source under the AGPL if you distribute it.
- ⚠️ You **MUST** also release it if you let others **use your modified version over a
  network** — this is AGPL §13, and it is the clause that distinguishes the AGPL from
  the GPL.
- ❌ You **CANNOT** relicense the Community Edition under different terms.

Enterprise Edition files are **not** covered by the AGPL and are **not** open source.
Anyone may self-host them free of charge for their own internal use. Reselling them, or
providing them to third parties as a service, needs a Commercial Agreement. Passing on
copies is also limited — see [`LICENSE.commercial`](./LICENSE.commercial), section 4.

---

## Copyright Ownership

Copyright is held collectively by the contributors who have submitted code to the
repository. By contributing to OpenRisk, you agree that:

1. Your contributions are submitted under the license declared by the
   `SPDX-License-Identifier` header of the file you edit — `AGPL-3.0-only` for the
   Community Edition, `LicenseRef-OpenRisk-Commercial` for the Enterprise Edition,
   `Apache-2.0` for the two design-system directories
2. You have the right to submit the contribution
3. Your contribution becomes part of the collective work
4. You agree to the [Contributor License Agreement](./CLA.md)

The CLA grants OpenDefender the rights it needs to **dual-license** the collective
work, which is what makes a commercial Enterprise Edition possible alongside an AGPL
core. You retain ownership of your contributions.

---

## Trademark Notice

**"OpenDefender"** and **"OpenRisk"** are trademarks of the OpenDefender project.

The licences cover the code, not the trademarks. The AGPL grants no trademark
rights. Use of the marks requires compliance with our trademark policy:

- ✅ Permitted: Referring to the original project, linking, academic citations
- ✅ Permitted: Unmodified redistribution of the Community Edition with clear attribution
- ⚠️ Requires Permission: Derivative project names, endorsements, implying affiliation
- ❌ Prohibited: Misleading use, implying official status without authorization

Note that redistributing a **modified** build under the OpenRisk name is a trademark
question, not a licensing one: the AGPL permits the fork, the trademark policy governs
what you may call it.

---

## Third-Party Components

This project includes third-party libraries and components, each with their own
copyright and license terms. All third-party components bundled into the Community
Edition are compatible with `AGPL-3.0-only`. See individual component documentation
for specific copyright notices.

---

## Attribution Requirements

The license texts set the requirements. In short:

1. **If you distribute the Community Edition**, keep its copyright and license notices,
   include [`LICENSE`](./LICENSE), mark your changes and provide the source.
2. **If you modify the Community Edition and let users interact with it over a
   network**, offer those users the source of your modified version (AGPL §13).
3. **For the Enterprise Edition**, follow section 5 of
   [`LICENSE.commercial`](./LICENSE.commercial). You may not distribute it beyond the
   cases that license allows.

We also appreciate a credit and a link to https://github.com/opendefender/Risk. This is
a request, not a license condition.

---

## DMCA & Copyright Violations

If you believe your copyright has been violated, contact us at:

- **GitHub Issues**: https://github.com/opendefender/OpenRisk/issues
- **Takedown Requests**: Follow GitHub's DMCA process

---

## Commercial Use

The AGPL permits commercial use of the Community Edition, including offering it as a
hosted service — **provided** you release your modifications under the AGPL to the users
of that service.

The Enterprise Edition is free for your own internal self-hosting, in a business too.
You need a commercial license to resell it or to provide it to third parties as a
service, and if you cannot accept the AGPL's source-disclosure obligations for the core.

For alternative licensing arrangements: **licensing@opendefender.app**

---

## Contact

For licensing questions or permissions:

- **Licensing**: licensing@opendefender.app
- **Repository**: https://github.com/opendefender/OpenRisk
- **Issues**: https://github.com/opendefender/OpenRisk/issues

---

*Last Updated: 2026-12-25*
