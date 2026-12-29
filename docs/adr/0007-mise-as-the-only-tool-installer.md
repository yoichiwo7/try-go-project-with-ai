# 0007: Install every tool with mise and a lockfile

Status: accepted

## Context

Laptops, CI, and Claude cloud sessions must use the same tool versions. Cloud sessions
have their own Go, Node.js, and Bun, and they block the GitHub API for other repositories.

## Decision

- `mise.toml` has the versions, and `mise.lock` has the URL and checksum of each download.
- `locked = true` makes mise install only what the lockfile has. mise then downloads
  release files directly and does not call the GitHub API.
- CI uses mise, not `setup-go` or similar actions.
- The `make` targets run tools through `mise exec`, so an inactive mise has no effect.

## Consequences

- After an edit of `mise.toml`, run `make tools-lock`.
- Dependabot does not support mise. A weekly workflow opens the update pull requests.
  CI starts on them only after someone closes and reopens them.
- The lockfile covers Linux on x64 and arm64, and macOS on arm64. Add other platforms to
  `LOCK_PLATFORMS` in the `Makefile`.
