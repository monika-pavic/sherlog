#!/usr/bin/env bash

set -euo pipefail

FORCE=0
for arg in "$@"; do
  case "$arg" in
    --force) FORCE=1 ;;
    *) ;;
  esac
done

# 1. Update package lists (skip if updated within last 24h unless --force)
if [ "$FORCE" -ne 1 ] && [ -f /var/lib/apt/periodic/update-success-stamp ]; then
  last=$(stat -c %Y /var/lib/apt/periodic/update-success-stamp)
  now=$(date +%s)
  diff=$(( now - last ))
  if [ $diff -lt $((24*3600)) ]; then
    echo "Skipping apt update (ran less than 24 hours ago)"
  else
    echo "Running apt update..."
    #sudo apt-get update
  fi
else
  echo "Running apt update..."
  #sudo apt-get update
fi

# 2. Install dependencies for building the project (example placeholder)
# if you want to install `just`, check and install
if [ "$FORCE" -ne 1 ] && command -v just &> /dev/null; then
  echo "Skipping install of 'just' — already installed"
else
  echo "(Optional) Install 'just' if needed: sudo apt-get install -y just"
fi

# 3. Install Go if not installed
GOLANG_URL="https://go.dev/dl/go1.26.5.linux-amd64.tar.gz"
GOLANG_SHA256="5c2c3b16caefa1d968a94c1daca04a7ca301a496d9b086e17ad77bb81393f053"
if [ "$FORCE" -ne 1 ] && command -v go &> /dev/null; then
  echo "Skipping Go install — found: $(go version)"
else
  echo "Installing Go..."
  pushd /tmp >/dev/null
  wget -qO go.tar.gz "${GOLANG_URL}"
  if ! echo "${GOLANG_SHA256}  go.tar.gz" | sha256sum -c - >/dev/null 2>&1; then
    echo "Go tarball hash mismatch" >&2
    rm -f go.tar.gz
    exit 1
  fi
  sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go.tar.gz
  # Add to bashrc if not present
  if ! grep -qxF 'export PATH=$PATH:/usr/local/go/bin' ~/.bashrc 2>/dev/null; then
    echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
  fi
  rm -f go.tar.gz
  popd >/dev/null
fi

# 4. ebpf installation
EBPF_MARKER="$HOME/.sherlog_ebpf_installed"
if [ "$FORCE" -ne 1 ] && [ -f "$EBPF_MARKER" ]; then
  echo "Skipping eBPF install — marker present"
else
  if [ -x ./install-ebpf.sh ]; then
    echo "Running eBPF install script..."
    ./install-ebpf.sh
    touch "$EBPF_MARKER"
  else
    echo "install-ebpf.sh not found or not executable; skipping eBPF step" >&2
  fi
fi

# 5. Build bpf-generated Go sources and binaries — skip if binaries already exist
if [ "$FORCE" -ne 1 ] && [ -x ./sherlog ]; then
  echo "Skipping backend build — 'sherlog' binary exists"
else
  echo "Building bpf and backend..."
  go tool bpf2go -tags linux -output-dir internal/ebpf -target amd64 -go-package=ebpf xclients internal/ebpf/xclients.bpf.c -- -I. -O2 || true
  go tool bpf2go -tags linux -output-dir internal/ebpf -target amd64 -go-package=ebpf kernel_keyboard_notifier internal/ebpf/kernel_keyboard_notifier.bpf.c -- -I. -O2 || true
  go build -o sherlog cmd/sherlog/main.go
fi

# Notification client
if [ "$FORCE" -ne 1 ] && [ -x ./notification-client ]; then
  echo "Skipping notification-client build — binary exists"
else
  echo "Building notification-client..."
  go build -o notification-client cmd/notification-client/main.go
fi

# TUI
if [ "$FORCE" -ne 1 ] && [ -x ./sherlog-tui ]; then
  echo "Skipping TUI build — 'sherlog-tui' exists"
else
  echo "Building TUI..."
  go build -o sherlog-tui cmd/sherlog-tui/main.go
fi

# 6. Move binaries to /opt/sherlog if not already moved
if [ "$FORCE" -ne 1 ] && [ -x /opt/sherlog/sherlog-backend ]; then
  echo "Skipping move — binaries already installed in /opt/sherlog"
else
  echo "Moving binaries to /opt/sherlog (requires sudo)..."
  sudo mkdir -p /opt/sherlog/tui/
  sudo mv -f sherlog /opt/sherlog/sherlog-backend || true
  sudo mv -f notification-client /opt/sherlog/ || true
  sudo mv -f sherlog-tui /opt/sherlog/tui/sherlog || true
fi

# 7. Enable services if not already enabled
if [ "$FORCE" -ne 1 ] && systemctl --user is-enabled notification-client >/dev/null 2>&1 && systemctl is-enabled sherlog >/dev/null 2>&1; then
  echo "Skipping service enable — services already enabled"
else
  echo "Enabling systemd services (requires sudo)..."
  if [ -f ./services/sherlog.service ]; then
    sudo mv -f ./services/sherlog.service /etc/systemd/system/
    sudo systemctl daemon-reload
    sudo systemctl enable sherlog || true
  fi
  if [ -f ./services/notification-client.service ]; then
    sudo mv -f ./services/notification-client.service /etc/systemd/user/
    systemctl --user enable notification-client || true
  fi
fi

# 8. Add tui to PATH in ~/.bashrc if missing
if grep -qxF 'export PATH=$PATH:/opt/sherlog/tui/' ~/.bashrc 2>/dev/null && [ "$FORCE" -ne 1 ]; then
  echo "Skipping PATH update — already in ~/.bashrc"
else
  echo "Adding /opt/sherlog/tui/ to PATH in ~/.bashrc"
  echo 'export PATH=$PATH:/opt/sherlog/tui/' >> ~/.bashrc
  # shellcheck disable=SC1090
  source ~/.bashrc || true
fi

echo "Setup completed"
