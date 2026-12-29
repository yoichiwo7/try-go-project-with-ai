#!/usr/bin/env bash
# Prepares a Claude cloud session. Idempotent: a repeated run takes seconds.
#
#   setup.sh         Install tools and dependencies, start Docker.
#   setup.sh --warm  Also pull images and fill the build cache. The setup script
#                    of the cloud environment runs this, and the result is cached.
#
# See docs/cloud-sessions.md.
set -euo pipefail
cd "$(dirname "$0")/../.."

export PATH="$HOME/.local/bin:$PATH"

mise_version=$(sed -n 's/^min_version = "\(.*\)"/\1/p' mise.toml)
if [[ $(mise --version 2>/dev/null) != "$mise_version "* ]]; then
  curl -fsSL https://mise.run | MISE_VERSION="v$mise_version" MISE_QUIET=1 sh
fi
mise trust --quiet

# The container has no init system that starts Docker.
if ! docker info >/dev/null 2>&1; then
  # The environment snapshot can contain the PID file of an earlier session.
  # dockerd refuses to start if another process has that PID now.
  pgrep -x dockerd >/dev/null || rm -f /var/run/docker.pid
  setsid nohup dockerd >/var/log/dockerd.log 2>&1 </dev/null &
  for _ in $(seq 30); do
    docker info >/dev/null 2>&1 && break
    sleep 1
  done
  docker info >/dev/null
fi

pids=()
if [ "${1:-}" = "--warm" ]; then
  docker compose -f dev/compose.yaml pull --quiet &
  pids+=($!)
fi

mise install
(cd frontend && mise exec -- bun install --frozen-lockfile) &
pids+=($!)
(
  cd backend
  mise exec -- go mod download
  if [ "${1:-}" = "--warm" ]; then
    mise exec -- go build ./... tool
    mise exec -- go test -race -run '^$' ./...
  fi
) &
pids+=($!)

for pid in "${pids[@]}"; do
  wait "$pid"
done
