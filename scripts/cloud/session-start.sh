#!/usr/bin/env bash
# SessionStart hook. Standard output becomes context for Claude, so it stays short.
[ "${CLAUDE_CODE_REMOTE:-}" = "true" ] || exit 0

root=$(cd "$(dirname "$0")/../.." && pwd)
log=/tmp/cloud-setup.log

if [ -n "${CLAUDE_ENV_FILE:-}" ]; then
  # Puts the pinned tools before the preinstalled Go, Node.js, and Bun.
  echo "export PATH=\"\$HOME/.local/share/mise/shims:\$HOME/.local/bin:\$PATH\"" >>"$CLAUDE_ENV_FILE"
fi

if "$root/scripts/cloud/setup.sh" >"$log" 2>&1; then
  echo "Cloud setup is done: mise tools, dependencies, and Docker are ready. Use the make targets."
else
  echo "Cloud setup failed. Read $log, fix the cause, and run scripts/cloud/setup.sh again."
fi
