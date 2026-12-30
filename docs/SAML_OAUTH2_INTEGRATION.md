# Single sign-on: OAuth2 and SAML 2.0

Sign-in with Google, GitHub, Microsoft Entra, or one SAML 2.0 identity provider. The operator
configures them with environment variables; there is no settings screen. The code is part of
the Enterprise Edition, free for internal self-hosting (see [LICENSING.md](../LICENSING.md)).

How people get an account, by invitation or by allowed domain, is the same for all of them:
see [SSO accounts](SELF_HOSTING.md#sso-accounts). An account signs in with a password or with
one provider, never both. A user who set up MFA here is still asked for it after SSO.

## OAuth2

| Provider | Variables | Redirect URI to register |
|---|---|---|
| Google | `OAUTH2_GOOGLE_CLIENT_ID`, `OAUTH2_GOOGLE_CLIENT_SECRET` | `<OAUTH2_REDIRECT_URI>/google` |
| GitHub | `OAUTH2_GITHUB_CLIENT_ID`, `OAUTH2_GITHUB_CLIENT_SECRET` | `<OAUTH2_REDIRECT_URI>/github` |
| Microsoft Entra | `OAUTH2_AZURE_CLIENT_ID`, `OAUTH2_AZURE_CLIENT_SECRET`, `OAUTH2_AZURE_TENANT_ID` | `<OAUTH2_REDIRECT_URI>/azure` |

`OAUTH2_REDIRECT_URI` is usually `https://<your-host>/api/v1/auth/oauth2/callback`.
`OAUTH2_AZURE_TENANT_ID` must name your directory. Without it, or with `common`,
`organizations` or `consumers`, Microsoft sign-in stays off.

## SAML 2.0

### Configure

1. At your identity provider, create a SAML application with:
   - **Entity ID / audience:** a name you choose, for example `https://risk.example.com/saml`;
   - **ACS / reply URL:** `https://risk.example.com/api/v1/auth/saml2/acs`, HTTP-POST binding;
   - **NameID:** persistent or email address, never transient;
   - **Signature:** SHA-256 or stronger, on the assertion or on the response;
   - **Encryption of assertions:** off.
2. Send the email address as an attribute, unless the NameID is the address in
   `emailAddress` format. These names are recognised: `email`, `mail`, `emailAddress`,
   `urn:oid:0.9.2342.19200300.100.1.3` and
   `http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress`. For another name,
   set `SAML2_EMAIL_ATTRIBUTE`.
3. Download the provider's metadata XML and set:

| Variable | Value |
|---|---|
| `SAML2_IDP_METADATA_FILE` | Path of the metadata file, as the backend sees it. Setting it turns SAML on |
| `SAML2_SP_ENTITY_ID` | The entity ID of step 1 |
| `SAML2_ACS_URL` | The ACS URL of step 1. HTTPS, except on `localhost` |
| `SAML2_EMAIL_ATTRIBUTE` | Optional. The only attribute read for the address |

With Docker Compose, mount the file by adding `docker-compose.override.yml` next to
`deploy/selfhost/docker-compose.yml`:

```yaml
services:
  backend:
    volumes:
      - ./idp-metadata.xml:/etc/openrisk/idp-metadata.xml:ro
```

and set `SAML2_IDP_METADATA_FILE=/etc/openrisk/idp-metadata.xml` in `.env`.

After a restart, the login screen shows *Company SSO (SAML)*. The backend refuses to start if
the file is missing, is not identity provider metadata, has no readable signing certificate or no
HTTPS sign-in address for the HTTP-Redirect binding, or if a required variable is missing.
Our own metadata is then at `/api/v1/auth/saml2/metadata`.

### What is checked

Every response must be signed by a certificate of the metadata file and come from its entity
ID. It must be addressed to this deployment, be within its validity window, answer a sign-in
started in the same browser, and never have been used. SHA-1 signatures are refused. The checks are made by
[`crewjam/saml`](https://github.com/crewjam/saml); [ADR 0018](adr/0018-saml-service-provider-library.md) gives the reasons.

### What to know first

- **You trust the provider for the addresses it sends.** An address in a signed assertion
  counts as verified. Do not let users edit it themselves. In Microsoft Entra, assign the
  application to members only: a guest's address was typed by whoever invited them.
- **Prefer a persistent NameID.** With an email NameID, someone who is later given the same
  address reaches the same account.
- **Sign-in starts from the login screen.** A tile in the provider's portal leads to an
  "expired session" message.
- **One provider per deployment,** for all its organisations.
- **Certificate change:** replace the metadata file and restart. Do it before the old
  certificate expires: after that, SAML sign-ins are refused, and the backend logs it at boot.
- **Not supported:** signed requests, encrypted assertions, single logout, SCIM, and roles or
  groups taken from the provider.

### When it fails

The person sees a short reason on the login screen. The backend logs the precise one, on a
line starting with `saml: response refused`.

| Message code | Usual cause |
|---|---|
| `assertion_rejected` | Wrong audience or ACS URL, changed certificate, SHA-1, transient NameID, or clocks that differ by more than three minutes |
| `state_invalid` | Started from the provider's portal, took more than ten minutes, or reached another replica |
| `provider_error` | The provider refused, often because the user is not assigned to the application |
| `no_email` | The assertion has no recognised address |
| `no_account` | No account, and the address is not on an allowed domain |
| `password_account` | The address belongs to an account that signs in with a password |

Tested against the signing identity provider of the library. No commercial provider (Entra,
Okta, ADFS) has been tried yet.
