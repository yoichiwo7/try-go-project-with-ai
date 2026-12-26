# 0006: Run applications on the host and services in Compose

Status: accepted

## Context

The local environment must behave the same on a laptop and in a Claude cloud session.
A cloud session sends all traffic through a proxy that replaces TLS certificates.
Containers do not trust that proxy, so image builds that download dependencies fail
without extra configuration.

## Decision

- Docker Compose runs MySQL, Dex, the collector, and Grafana from published images.
- Tilt starts Compose and runs the backend and the frontend as host processes, with the
  tools from mise.
- `make dev-up` starts Tilt in the background and returns when everything is ready.

## Consequences

- No image build is needed, so a code change is live in seconds and no proxy
  certificates enter the repository.
- The browser, the CLI, and the backend all reach Dex at the same `localhost` URL, which
  OIDC requires for the issuer.
- There is no production image yet. Add a Dockerfile together with the first deployment.
