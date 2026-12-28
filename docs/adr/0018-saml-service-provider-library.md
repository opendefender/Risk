# 0018 — SAML comes back on crewjam/saml, started from the product only

Status: **accepted**
Proposed and accepted: 2026-12-29 under D-089, recorded as D-167 (#1045)
Related: #866 (SAML turned off), #1165 (SSO accounts), #1150 (one way in per account)

## Context

SAML was turned off by #866: a hand-written parser read an address out of any XML it was
posted and opened a session, with no signature check. XML signature verification is the part
that must not be written here again.

## Options, read on 2026-12-28

| Library | Licence | Maintenance | Notes |
|---|---|---|---|
| `crewjam/saml` 0.6.5 | BSD-2-Clause | Pushed 2026-12-28, not archived | Service provider and identity provider. Can refuse SHA-1, unknown conditions and replays. Six advisories published on 2026-12-23, one high (custom `SignatureVerifier`, which we do not use), all fixed in 0.6.5 |
| `russellhaering/gosaml2` 0.13.0 | Apache-2.0 | Pushed 2026-12-28, not archived | Service provider only. Advisories published on 2026-12-27, two high, fixed in 0.13.0 |
| Our own code | — | — | What #866 removed |

Both rest on `russellhaering/goxmldsig` for signatures.

## Decision

1. `github.com/crewjam/saml` v0.6.5. It covers every check #1045 asks for, and its identity
   provider half lets the tests issue real signed assertions.
2. `goxmldsig` is held at v1.6.2 or later. The library asks for 1.6.1, which has three high
   denial-of-service advisories.
3. Sign-in starts from the product only. A response must answer a request we made
   (`InResponseTo`), in the browser that made it. Tiles in an identity provider's portal do
   not work.
4. One identity provider per deployment, from a local metadata file. No metadata is fetched
   over the network. A wrong configuration stops the boot.
5. SHA-1 signatures, unknown conditions, transient NameIDs and an address attribute with
   several values are refused.
6. After verification the rules are those of OAuth2: same linking, invitation, allowed
   domains and MFA gate. The account's subject is a hash of the provider's entity ID and the
   NameID, so changing provider never opens someone else's account.

## Consequences

- The provider is trusted for the addresses it sends. The operator chose it.
- Requests are not signed and assertions cannot be encrypted: there is no service provider
  key. TLS protects them. A provider that insists on either cannot be used yet.
- No single logout. Signing out of the product leaves the provider's session open.
- The flow cookie is `SameSite=None; Secure`, because the provider answers with a cross-site
  POST. Sign-in needs HTTPS, except on `localhost`.
- Requests in progress are held in process, like OAuth2 state: with several replicas, the
  response must reach the one that made the request, or it is refused.
- When the provider changes its signing certificate, the operator replaces the file and
  restarts.
