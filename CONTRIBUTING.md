# Contributing to OpenDefender Risk

Thank you for giving some of your time to this project. This page tells you where to start, how to run the code, and what we look at before merging.

New here? Pick a [good first issue](https://github.com/opendefender/Risk/issues?q=is%3Aissue%20is%3Aopen%20label%3A%22good%20first%20issue%22), leave a comment to say you are on it, and ask anything you need in the issue.

## Contents

1. [Ask a question](#ask-a-question)
2. [Report a bug](#report-a-bug)
3. [Suggest a feature](#suggest-a-feature)
4. [Set up the project](#set-up-the-project)
5. [Make a change](#make-a-change)
6. [Open a pull request](#open-a-pull-request)
7. [Code of conduct](#code-of-conduct)
8. [Contributor License Agreement (CLA)](#contributor-license-agreement-cla)

## Ask a question

- How to use or install the product: [the documentation](https://opendefender.app/docs).
- Anything else: [GitHub Discussions](https://github.com/opendefender/Risk/discussions).
- Not something you want to write in public: [contact@opendefender.app](mailto:contact@opendefender.app).

## Report a bug

**A security flaw never goes in a public issue.** Follow [SECURITY.md](SECURITY.md).

For everything else, [open an issue](https://github.com/opendefender/Risk/issues/new). One bug per issue, with:

```markdown
## What happened

## What you expected

## Steps to reproduce
1.
2.

## Environment
- Version: (shown by GET /api/v1/health)
- Installed with: Docker Compose / Helm / from source
- Browser, if it is a screen problem:

## Logs or screenshots
```

Remove passwords, tokens and real names before you paste a log.

## Suggest a feature

Search the [open issues](https://github.com/opendefender/Risk/issues) first: the backlog is long, and your idea may be in it. A comment on an existing issue helps as much as a new one.

If it is not there, open an issue that says who has the problem, what they do today, and what would be better. Describe the problem before the solution.

## Set up the project

You need Git and Docker with Docker Compose. Go (the version in [`backend/go.mod`](backend/go.mod)) and Node.js are only needed to run the code outside Docker.

```bash
# Fork the repository on GitHub, then
git clone https://github.com/YOUR_USERNAME/Risk.git
cd Risk
git remote add upstream https://github.com/opendefender/Risk.git
```

Then follow [docs/LOCAL_DEVELOPMENT.md](docs/LOCAL_DEVELOPMENT.md): environment file, first start, first sign-in, and what to do when a service does not come up. When it works, the application is on <http://localhost:5173>.

## Make a change

Work starts from `develop`, and goes back to `develop`:

```bash
git fetch upstream
git checkout -b fix/842-date-locale upstream/develop
```

Name the branch `<type>/<issue number>-<short description>`.

Before you push, run what the continuous integration runs on the part you touched:

```bash
# Backend
cd backend
go build ./...
go vet ./...
go test ./...

# Frontend
cd frontend
npm ci
npm run type-check
npm run lint
npm run format:check
npm test -- --run
```

What we ask of the code:

- A bug fix comes with a test that fails without it.
- Every query on customer data filters on the organisation (`tenant_id`).
- Text shown to users exists in English and in French.
- If you edit `docs/openapi.yaml`, run `npm run generate:api-types` in `frontend` and commit `frontend/src/types/openapi.generated.ts`. The checks fail when the two differ.
- Documentation says what the product does today, not what it will do.

### Commit messages

We use [conventional commits](https://www.conventionalcommits.org) and sign off every commit (see the [CLA](#contributor-license-agreement-cla)):

```bash
git commit -s -m "fix(i18n): show dates in the language of the application (#842)"
```

## Open a pull request

1. Push your branch to your fork.
2. Open the pull request against **`develop`**, and fill in the template.
3. Write `Closes #842` in the description, with your issue number.
4. For a visible change, add a screenshot before and after.

Keep it small: one issue, one pull request. A maintainer reads every one. If a check fails and you do not understand why, say so in the pull request, we will look at it with you.

## Code of conduct

Everyone taking part follows the [Code of Conduct](CODE_OF_CONDUCT.md). To report a problem: [contact@opendefender.app](mailto:contact@opendefender.app).

## Contributor License Agreement (CLA)

By contributing to OpenDefender Risk, you agree that your contributions will be licensed under the license
declared by the `SPDX-License-Identifier` header of the file you are editing. For almost every file
that is the project's [GNU Affero General Public License v3.0](LICENSE) (`AGPL-3.0-only`), the
license of the Community Edition. Two exceptions:

- a small set of Enterprise Edition paths carries `LicenseRef-OpenRisk-Commercial`, which is
  not open source and is free for internal self-hosting;
- the **design system** — `frontend/design-system/` and `frontend/src/shared/ds/` — carries
  `Apache-2.0`, so that it can be copied and extended freely. Contributions to those two
  directories are made under Apache-2.0.

[`LICENSING.md`](LICENSING.md) is the authoritative boundary between the three — read it before
contributing to a file whose SPDX header is not `AGPL-3.0-only`.

To ensure the OpenDefender project has the legal rights to distribute and potentially re-license the collective work in the future, we require all contributors to sign a Contributor License Agreement (CLA).

The agreement is [`CLA.md`](CLA.md). By agreeing to it, you confirm that:
1. You grant the OpenDefender project a perpetual, worldwide, non-exclusive, no-charge, royalty-free, irrevocable copyright license to reproduce, prepare derivative works of, publicly display, publicly perform, sublicense, and distribute your contributions.
2. You are legally entitled to grant the above license.
3. This is a license agreement only; you retain ownership of your original contributions.

### How to accept it — sign off every commit

You accept the agreement per commit, with a `Signed-off-by` trailer carrying your real name
and an email address you control ([`CLA.md`](CLA.md) §7):

```
Signed-off-by: Jane Doe <jane@example.com>
```

Pass `-s` and git writes it for you, from your `user.name` and `user.email`:

```bash
git commit -s -m "feat(risks): add residual score column (#123)"
```

**This is enforced.** The `DCO` check
([`.github/workflows/dco.yml`](.github/workflows/dco.yml)) runs on every pull request and
fails it when any commit lacks a well-formed trailer, naming the offending commits. If you
have already written commits without one, sign off the whole branch at once and update the
remote:

```bash
git rebase --signoff upstream/develop
git push --force-with-lease
```

Merge commits are exempt — the check ignores them. Nothing in your existing history outside
the pull request is touched.

## License

By contributing to OpenDefender Risk, you agree to the terms of the [CLA](CLA.md) and acknowledge the
GNU Affero General Public License v3.0 of the project core, together with the CE/EE boundary
defined in [`LICENSING.md`](LICENSING.md).
