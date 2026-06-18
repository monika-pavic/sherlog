#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

DEMO_BINARY="$SCRIPT_DIR/../mvp/DEMO/logger-demo/main"

USER_NAME="${SUDO_USER:-$USER}"

WATCH_DIRS=(
  "/media/$USER_NAME"
  "/run/media/$USER_NAME"
)

POLL_INTERVAL=2

declare -A seen_mounts=()
declare -A demo_pids=()

# --- CHECK ---
if [[ ! -x "$DEMO_BINARY" ]]; then
  echo "ERROR: Demo binary not found: $DEMO_BINARY" >&2
  exit 1
fi

echo "USB LOGGER WATCHER STARTED..."
echo "Watching: ${WATCH_DIRS[*]}"

# --- START LOGGER / DEMO ---
start_demo() {
  echo "LOGGER STARTING..." >&2
  # echtes logger binary starten
  "$DEMO_BINARY" > /home/$USER_NAME/log/demo.log 2>&1 &
  echo $!
}

# --- STOP LOGGER ---
stop_demo() {
  local pid="$1"

  if [[ -n "$pid" ]] && kill -0 "$pid" 2>/dev/null; then
    echo "LOGGER STOPPING (PID $pid)" >&2
    kill "$pid" 2>/dev/null || true
  fi
}

# --- USB detection ---
get_usb_mounts() {
  [[ -d "/media/$USER_NAME" ]] && ls -A "/media/$USER_NAME" 2>/dev/null | head -1
}

# --- LOOP ---
while true; do
  mount_dir=$(get_usb_mounts)
  
  # USB inserted
  if [[ -n "$mount_dir" ]]; then
    if [[ -z "${seen_mounts[$mount_dir]+x}" ]]; then
      echo "USB DETECTED: /media/$USER_NAME/$mount_dir"
      
      pid="$(start_demo)"
      
      seen_mounts["$mount_dir"]=1
      demo_pids["$mount_dir"]="$pid"
    fi
  else
    # USB removed
    for mount in "${!seen_mounts[@]}"; do
      echo "USB REMOVED: $mount"

      pid="${demo_pids[$mount]:-}"
      stop_demo "$pid"

      unset 'seen_mounts[$mount]'
      unset 'demo_pids[$mount]'
    done
  fi

  sleep "$POLL_INTERVAL"
done