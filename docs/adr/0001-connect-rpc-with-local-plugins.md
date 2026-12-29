# 0001: Use Connect RPC v2 and generate code with local plugins

Status: accepted

## Context

The web UI, the CLI, and the server need one typed API definition. Buf can run code
generators remotely, but anonymous calls are rate limited, and cloud sessions and CI
runners share IP addresses with other users.

## Decision

- Define the APIs in `proto/` and implement them with `connectrpc.com/connect/v2`.
- State the validation rules in the same files with Protovalidate.
- Run local plugins. `go tool` builds the Go plugins from the versions in
  `backend/go.mod`, and `protoc-gen-es` comes from `frontend/package.json`.
- Commit the generated code. CI fails if it differs from a fresh generation.

## Consequences

- Dependabot updates each plugin together with its runtime library. The pull request
  needs `make generate`.
- The first generation on a machine takes about a minute, because Go compiles the plugins.
- `buf` still downloads the Protovalidate module from the Buf Schema Registry, once per
  version in `buf.lock`.
