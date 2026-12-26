# 0008: Lock GitHub Actions with `actions.lock`

Status: accepted

## Context

A commit SHA in a `uses:` line pins that action, but not the actions that it uses. The
SHA also hides the version from the reader. GitHub has a lockfile for workflows that
covers both.

## Decision

- `.github/workflows/actions.lock` has the commit of each direct and indirect action.
  GitHub runs these commits. `uses:` lines have a full version tag.
- mise installs the official tool, `gh-actions-lock`, for people and for CI.
- `make lint-repo` checks offline that each action has an entry. The workflow
  `verify-lockfile.yml` also checks each entry against the repository of the action.
- That workflow uses no actions. GitHub does not start a workflow whose entries are
  stale, so a check that depends on the lockfile could not report the problem.

## Consequences

- After an edit of a `uses:` line, run `make actions-lock`.
- According to GitHub, Dependabot updates the lockfile together with the version.
- The lockfile does not cover container images or reusable workflows of other
  repositories. This repository uses neither in its workflows.
