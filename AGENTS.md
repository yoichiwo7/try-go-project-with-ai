# Working rules

Rules for everyone who changes this repository, AI agents included. The
repository language is English.

## Principles

1. **Keep it small.** This is a proof of concept. Build what the task needs. Do not
   add layers, options, or compatibility code for later.
2. **Prefer standards.** Use OIDC, OAuth 2.0, OpenTelemetry, and Protovalidate, and
   use their official libraries, before you write your own mechanism.
3. **Pin everything.** Tools go in `mise.toml` and `mise.lock`, actions have a full
   version tag and an entry in `.github/workflows/actions.lock`, and dependencies have a
   lockfile.
4. **Protect personal data.** Name, gender, and age never go into logs, traces, or
   error messages. See [the employee domain](docs/domain/employee.md).
5. **Prove it.** Run the check that shows the change works, and report its real result.

## Commands

Use the `make` targets. They run the pinned tools. `make help` lists them.

- Before you commit, run `make check`. Docker must run, because the backend
  integration tests use MySQL. `make test-backend-unit` needs no Docker.
- After a change in `proto/`, run `make generate` and commit the result. Never edit
  `backend/gen/` or `frontend/src/gen/`.
- After a change in `mise.toml`, run `make tools-lock`.
- After a change of a `uses:` line in `.github/`, run `make actions-lock`. Refer to an
  action of this repository as `$/path`, not `./path`, so that its own actions are locked.
- After a change in login, authorization, logging, or `dev/`, run `make dev-up` and
  `make smoke-test`.

## Where code goes

- `backend/internal/employee` has the business rules. It must not import storage,
  transport, or generated code. The linter enforces this rule.
- `backend/internal/rpc` translates between the APIs and the domain. Validation of
  request fields is in `proto/`.
- `backend/internal/mysql` has the queries and the migrations. Never edit a migration
  that is on `main`. Add a new one.
- `backend/integration` has every backend test that needs a database, a server, or files.
- `frontend/src/features` has one folder per page.
- `.agents/skills` has the agent skills. `.claude/skills` has only a symbolic link to
  each one, because Claude Code does not read `.agents/skills`.

## Tests

Before you add or change a test, read
[the test guide](.agents/skills/write-tests/SKILL.md).

- **Unit tests** check pure logic: values in, values out. They are next to the code:
  `*_test.go` in the backend, `*.test.ts` in the frontend.
- **Integration tests** in `backend/integration` call the real programs and APIs with a
  real MySQL.
- **Page tests**, `*.test.tsx` in the frontend, drive the rendered page with a fake
  transport. They are the frontend counterpart of integration tests.
- Do not use mocks, and do not replace MySQL with SQLite. If logic needs a mock to be
  tested, move it to a function that does not.
- Add only essential tests. Do not skip a test to make a run pass.

## Commits, issues, and pull requests

- Write titles as [Conventional Commits](https://www.conventionalcommits.org), for
  example `feat(backend): add employee search`.
- Before you write an issue or a pull request, read
  [the writing guide](.agents/skills/write-issue-or-pr/SKILL.md).
- Record a decision that is costly to reverse as an [ADR](docs/adr/README.md).

## Claude cloud sessions

`scripts/cloud/setup.sh` prepares a session. If a download, Docker, or a GitHub
request fails, read [the cloud session guide](docs/cloud-sessions.md) first.
