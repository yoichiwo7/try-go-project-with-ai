# 0009: Keep unit tests pure and integration tests in their own directory

Status: accepted

## Context

People and AI agents need a fast check after each edit, and proof that the programs
work with a real database. Mocks and SQLite look like a shortcut to both. A mock repeats
the assumptions of the code that it replaces, and SQLite has other locks, types, and
constraints than MySQL. Both can pass while the real system fails.

## Decision

- A unit test covers pure logic and has no mock, database, network, or file.
- Every other backend test is in `backend/integration`. The database is always a real
  MySQL. Only what is at the other end of the network can be a fake: the identity
  provider, and the API in the tests of the CLI.
- The directory is the only marker. The linter rejects database, HTTP, and `os` imports
  in the unit tests. Frontend unit tests run without a DOM.
- There is no `integration` build tag. With a tag, `go test ./...` passes and does not
  mention the tests that it left out, and `go vet` and editors skip the tagged files.

## Consequences

- `make test-backend-unit` needs no Docker, and Go caches its result.
- A plain `go test ./...` without MySQL fails and names the `make` target to use.
- Logic that is mixed with I/O must move to a function of its own, or only an
  integration test covers it.
