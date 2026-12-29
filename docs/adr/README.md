# Architecture decision records

Each record states one decision that is costly to reverse. To add one, copy the
headings of an existing record and use the next number. Do not rewrite an accepted
record. Add a new one that replaces it.

| Number | Decision |
| --- | --- |
| [0001](0001-connect-rpc-with-local-plugins.md) | Use Connect RPC v2 and generate code with local plugins |
| [0002](0002-separate-hr-and-admin-apis.md) | Serve the HR API and the admin API on separate listeners |
| [0003](0003-oidc-and-group-authorization.md) | Authenticate with OIDC and authorize by group |
| [0004](0004-clear-personal-info-in-place.md) | Clear personal info in place with a batch job |
| [0005](0005-route-logs-in-the-collector.md) | Separate log categories in the OpenTelemetry Collector |
| [0006](0006-local-development-environment.md) | Run applications on the host and services in Compose |
| [0007](0007-mise-as-the-only-tool-installer.md) | Install every tool with mise and a lockfile |
| [0008](0008-lock-github-actions.md) | Lock GitHub Actions with `actions.lock` |
| [0009](0009-pure-unit-tests.md) | Keep unit tests pure and integration tests in their own directory |
