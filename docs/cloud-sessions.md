# Develop in Claude cloud sessions

This page lists the limits of an Anthropic-hosted cloud session and how the repository
handles them. The limits were measured on 2026-12-26 in an environment with unrestricted
network access. The [Claude Code documentation](https://code.claude.com/docs/en/cloud-environments)
is the authority.

## Set up the cloud environment

Two settings work together. The repository side works alone. The environment side makes
the start faster, because its result is cached.

1. **Repository.** The SessionStart hook in `.claude/settings.json` runs
   `scripts/cloud/setup.sh` in each session. The script installs mise, the tools, and the
   dependencies, and it starts Docker. It does nothing on a local machine.
2. **Environment.** In the settings of the cloud environment, enter this setup script:

   ```bash
   #!/bin/bash
   if [ -f try-go-project-with-ai/scripts/cloud/setup.sh ]; then
     try-go-project-with-ai/scripts/cloud/setup.sh --warm || true
   fi
   ```

   `--warm` also pulls the images and compiles the Go packages. The snapshot keeps files
   but no processes, so the hook still starts Docker in each session.

With **Limited** network access, keep **Allow package managers** on. `mise.run`,
`mise.jdx.dev`, `mise-versions.jdx.dev`, `dl.google.com`, `buf.build`, and Docker Hub
must be reachable. This setup has not been tested with limited access.

## Limits and how the repository handles them

| Limit | Handling |
| --- | --- |
| `api.github.com` and GitHub release pages return 403 for repositories outside the session. Downloads of release files work. | `mise.lock` has every download URL, so mise does not call the API. |
| `make actions-lock` fails, because it reads other repositories through the API. | Push the change. The failed check "Verify actions.lock" prints a patch that updates the lockfile. |
| Tilt extensions (`ext://`) come from GitHub at startup. | `dev/Tiltfile` does not use them. |
| All HTTPS traffic goes through a proxy with its own certificate authority. Host processes trust it. Containers do not. | Applications run on the host. Containers use only published images. |
| No init system runs, so Docker is installed but not started. | `scripts/cloud/setup.sh` starts `dockerd`. |
| Go, Node.js, and Bun are installed in other versions. | The hook puts the mise shims first in `PATH`. |
| The disk is discarded after the session. | Commit and push. Do not keep state in the home directory. |
| A foreground command stops after 2 minutes by default and 10 minutes at most. | `make dev-up` runs Tilt in the background. |
| A setup script that takes more than about 5 minutes is not cached. | `--warm` runs its downloads in parallel. |
| Hooks of the repository do not run in a session with several repositories. | Run `scripts/cloud/setup.sh` yourself. |

These points are not limits. The session runs as root, the home directory, `/etc`, `/opt`,
and `/usr/local` are writable, and there are 4 CPUs and 16 GB of memory. The local
environment uses about 1.5 GB of that memory.

## Find the cause of a failure

- Setup: `/tmp/cloud-setup.log`
- Docker: `/var/log/dockerd.log`
- Local environment: `dev/.tilt/tilt.log`
- Proxy: `/root/.ccr/README.md`
