#!/usr/bin/env bash
# Starts Tilt in the background, so that people, scripts, and AI agents without a
# terminal can use the same command. Safe to run again.
set -euo pipefail
cd "$(dirname "$0")"

if ! docker info >/dev/null 2>&1; then
  echo "Docker is not running. In a Claude cloud session, run scripts/cloud/setup.sh." >&2
  exit 1
fi

mkdir -p .tilt
pid=
if ! tilt get session >/dev/null 2>&1; then
  nohup tilt up --stream >.tilt/tilt.log 2>&1 &
  pid=$!
  echo "$pid" >.tilt/pid
fi

fail() {
  echo "$1 Last log lines (dev/.tilt/tilt.log):" >&2
  tail -n 40 .tilt/tilt.log >&2
  exit 1
}

# Unlike `tilt wait`, this stops at the first failed resource.
resources=(mysql dex lgtm otel-collector migrate api frontend)
for ((waited = 0; ; waited++)); do
  [ -z "$pid" ] || kill -0 "$pid" 2>/dev/null || fail "Tilt stopped."
  state=$(tilt get uiresource --ignore-not-found "(Tiltfile)" "${resources[@]}" -o json 2>/dev/null) || state='{}'
  failed=$(jq -r '[.items[]? | select(.status.updateStatus == "error" or .status.runtimeStatus == "error")
    | .metadata.name] | join(", ")' <<<"$state")
  [ -z "$failed" ] || fail "Failed to start: $failed."
  ready=$(jq '[.items[]? | select(.metadata.name != "(Tiltfile)") | .status.conditions[]? | select(.type == "Ready" and .status == "True")] | length' <<<"$state")
  [ "$ready" -eq "${#resources[@]}" ] && break
  [ "$waited" -lt 300 ] || fail "The environment is not ready after 5 minutes."
  sleep 1
done

cat <<'EOF'
Ready.
  Web UI     http://localhost:5173
  HR API     http://localhost:8080
  Admin API  http://localhost:8081
  Grafana    http://localhost:3000
  Tilt       http://localhost:10350
Users: hr@example.com, admin@example.com, both@example.com, nobody@example.com
Password: password
EOF
