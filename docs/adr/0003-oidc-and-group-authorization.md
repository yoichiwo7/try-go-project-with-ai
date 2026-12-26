# 0003: Authenticate with OIDC and authorize by group

Status: accepted

## Context

The system needs minimal access control: which user can call which API. It runs only
locally for now, but the mechanism should work with a real identity provider.

## Decision

- Clients send a JWT access token. The server checks the signature, issuer, expiry, and
  audience with `go-oidc`.
- The `groups` claim decides access. `hr` opens the HR API, and `admin` opens the admin API.
- The web UI uses the authorization code flow with PKCE. The CLI uses the device
  authorization flow, which also works where no browser is available.
- Dex is the local identity provider. It is one small container with one configuration
  file. Keycloak offers more, but it needs more memory and a realm export to maintain.

## Consequences

- Another provider must supply a `groups` claim. The server then needs new values for
  `OIDC_ISSUER` and `OIDC_AUDIENCE`, and the web UI for `VITE_OIDC_AUTHORITY` and
  `VITE_OIDC_CLIENT_ID`. The clients also need another audience scope, because the
  current one is specific to Dex.
- A user who loses a group keeps access until the token expires. Local tokens last one hour.
- The local Dex allows the password grant, so that the smoke test can run without a
  browser. Do not copy that setting to a shared environment.
