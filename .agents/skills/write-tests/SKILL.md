---
name: write-tests
description: Choose the kind of a test, its place, and its size in this repository. Use before you add, change, move, or review a test in backend/ or frontend/.
---

# Write a test

## Choose the kind

Take the first line that fits.

1. The types, the linter, Protovalidate, or an existing test already catch the mistake.
   Write no test.
2. The rule is a decision or a conversion that needs only its arguments. Write a
   **unit test**.
3. The rule is mixed with a query, a request, or a component. If the logic makes sense
   as a function with its own name, move it there and write a unit test. An example is
   `readEmployeeForm` in `employee-form.tsx`. If the function would only repeat its one
   caller, do not extract it. Go to 4 or 5.
4. The behavior needs SQL, a transaction, authentication, HTTP, or a file. Write a
   **backend integration test**.
5. The behavior is what a user sees or does on a page. Write a **page test**.

| Kind | Place | Command | Example |
| --- | --- | --- | --- |
| Unit, backend | `*_test.go` next to the code | `make test-backend-unit` | `internal/employee/employee_test.go` |
| Unit, frontend | `*.test.ts` next to the code | `make test-frontend` | `employee-form.test.ts` |
| Integration | `backend/integration` | `make test-backend-integration` | `api_test.go` |
| Page | `*.test.tsx` next to the page | `make test-frontend` | `employees-page.test.tsx` |

## Rules

- A unit test passes values in and checks the values that come out. Pass the time as an
  argument. The linter rejects `os`, `net/http`, and database imports in backend unit
  tests. Frontend unit tests have no DOM.
- Do not use mocks or a mock library, and do not replace MySQL with SQLite or an
  in-memory store. They test the substitute. SQL, locks, and constraints need MySQL.
- A fake is allowed only at the network edge of an integration or page test: the
  identity provider, or the API as seen by the CLI or the web UI.
- Test one rule once, at the cheapest kind that can prove it. Do not repeat the cases of
  a unit test through the API.
- Do not test getters, constant tables, generated code, or libraries.
- Use a table only if the cases share one rule. Prefer one case for each outcome. If a
  table needs more than about ten rows, test fewer cases.
- Name the test after the rule, for example `TestMaskWaitsForTheRetentionPeriod`.
- Break the code once and see the test fail before you commit.

## When to write an ADR

A new test does not need one. A new kind of test, such as browser tests, or another
way to provide the database does. [ADR 0009](../../../docs/adr/0009-pure-unit-tests.md)
has the reasons for the current rules.
