# 0002: Serve the HR API and the admin API on separate listeners

Status: accepted

## Context

HR staff and administrators have different permissions, and the admin API can destroy
data. A network rule must be able to expose one API without the other.

## Decision

- `hr.v1` and `admin.v1` are separate Protobuf packages with separate services.
- One process, `cmd/api`, serves them on two addresses: port 8080 and port 8081.
- Each listener requires its own group. See [0003](0003-oidc-and-group-authorization.md).
- Both use the same domain service, so the business rules exist once.

## Consequences

- A firewall or a gateway can restrict the admin port alone.
- The APIs deploy and scale together. If that becomes a problem, split `cmd/api` into
  two commands. The packages already allow it.
- The two list operations have the same shape and are defined twice, so each API can
  change alone.
