# 0004: Clear personal info in place with a batch job

Status: accepted

## Context

The company must not keep the personal info of former employees without limit, but the
employee ID, the job title, and the dates stay useful.

## Decision

- `cmd/mask-offboarded` sets the name, gender, and age to `NULL` when the retention
  period after offboarding is over. It does not write placeholder text.
- Each employee is one transaction. A later run completes an interrupted one.
- A database constraint rejects a row that is masked in part.
- Deletion by an administrator removes the row. There is no soft delete.

## Consequences

- An external scheduler must run the job, for example once a day. The job is safe to
  run twice or in parallel.
- Between the end of the period and the next run, the data still exists.
