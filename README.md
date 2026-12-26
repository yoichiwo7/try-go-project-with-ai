# try-go-project-with-ai

A small employee management system. Its purpose is to find out how reproducible
development can be when Claude does the work in Claude cloud sessions.

| Path | Content |
| --- | --- |
| `proto/` | API definitions. The source of all generated code. |
| `backend/` | Go server, batch job, migrations, and the `employeectl` CLI. |
| `frontend/` | React web UI for HR staff and administrators. |
| `dev/` | Local environment: Tilt, Docker Compose, Dex, OpenTelemetry Collector. |
| `scripts/` | Smoke test and cloud session setup. |
| `docs/` | [Domain](docs/domain/employee.md), [decisions](docs/adr/README.md), [cloud sessions](docs/cloud-sessions.md). |

## Start the system

You need Docker with Compose, `make`, and [mise](https://mise.jdx.dev). mise
installs every other tool at the version in `mise.lock`.

```sh
make setup
make dev-up
```

`make dev-up` returns when everything is ready and prints the URLs and the test
users. Open <http://localhost:5173> and sign in as `both@example.com` with the
password `password`.

## Use the CLI

```sh
cd backend
mise exec -- go run ./cmd/employeectl login
mise exec -- go run ./cmd/employeectl hr hire E001 --name "Aiko Tanaka" --gender female --age 34 --job-title Engineer
mise exec -- go run ./cmd/employeectl admin delete E001 --reason "registered by mistake"
```

## Work on the code

Run `make help` for all targets. The most used ones are:

| Command | Effect |
| --- | --- |
| `make check` | Lint, test, and build everything. CI also checks that the generated code is up to date. |
| `make test-backend-unit` | Run the backend unit tests. They need no Docker. |
| `make generate` | Regenerate code after a change in `proto/`. |
| `make fix` | Format the code and apply automatic fixes. |
| `make smoke-test` | Check the running local environment end to end. |
| `make mask MASK_RETENTION=0s` | Run the masking job and mask all offboarded employees now. |
| `make audit-log` | Print the audit log. |
| `make dev-down` | Stop the local environment and keep its data. |

[AGENTS.md](AGENTS.md) has the working rules for people and AI agents.
