#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

if [ -f .tilt/pid ]; then
  pid=$(cat .tilt/pid)
  # The PID can belong to another program after a reboot.
  if [[ $(ps -p "$pid" -o args= 2>/dev/null) == *"tilt up"* ]]; then
    kill "$pid"
    while kill -0 "$pid" 2>/dev/null; do sleep 0.2; done
  fi
  rm -f .tilt/pid
fi
tilt down
