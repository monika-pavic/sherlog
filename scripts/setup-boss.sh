#!/usr/bin/env bash

sudo apt-get update

# 1. Install dependencies for building the project
sudo apt-get install just golang-go -y

# 2. Install go if not already installed

# GOLANG_URL="https://go.dev/dl/go1.26.5.linux-amd64.tar.gz"
# GOLANG_SHA256="5c2c3b16caefa1d968a94c1daca04a7ca301a496d9b086e17ad77bb81393f053"


# echo "Check for Go Installation"
# pushd /tmp
# echo "Go is not installed. Installing Go..."
# wget -qO- "${GOLANG_URL}" > go.tar.gz
# if ! echo "${GOLANG_SHA256}  go.tar.gz" | sha256sum -c - >/dev/null 2>&1; then
#     echo "hash is invalid"
# else
#     echo "hash verified"
# fi

# rm -rf /usr/local/go && tar -C /usr/local -xzf go.tar.gz
# echo "export PATH=$PATH:/usr/local/go/bin" >> ~/.bashrc
# source ~/.bashrc
# rm go.tar.gz


# 4. ebpf installation
echo "Running eBPF install script..."
sudo ./scripts/install-ebpf.sh

# 5. Build bpf-generated Go sources and binaries — skip if binaries already exist
echo "Building bpf and backend..."
go tool bpf2go -tags linux -output-dir internal/ebpf -target amd64 -go-package=ebpf xclients internal/ebpf/xclients.bpf.c -- -I. -O2 || true
go tool bpf2go -tags linux -output-dir internal/ebpf -target amd64 -go-package=ebpf kernel_keyboard_notifier internal/ebpf/kernel_keyboard_notifier.bpf.c -- -I. -O2 || true
go build -o sherlog cmd/sherlog/main.go

# Notification client
echo "Building notification-client..."
go build -o notification-client cmd/notification-client/main.go

# TUI
echo "Building TUI..."
go build -o sherlog-tui cmd/sherlog-tui/main.go

# 6. Move binaries to /opt/sherlog if not already moved
echo "Moving binaries to /opt/sherlog (requires sudo)..."
sudo mkdir -p /opt/sherlog/tui/
sudo mkdir -p /opt/sherlog/internal/ebpf

sudo cp -f sherlog /opt/sherlog/sherlog
sudo cp -f notification-client /opt/sherlog/
sudo cp -f sherlog-tui /opt/sherlog/tui/sherlog 

sudo cp -f internal/ebpf/xclients_x86_bpfel.o /opt/sherlog/internal/ebpf/
sudo cp -f internal/ebpf/kernel_keyboard_notifier_x86_bpfel.o /opt/sherlog/internal/ebpf/

# 7. Enable services if not already enabled
sudo cp -f ./services/sherlog.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now sherlog
sudo cp -f ./services/notification-client.service /etc/systemd/user/
systemctl --user enable --now notification-client 
sudo systemctl daemon-reload

# 8. Add tui to PATH in ~/.bashrc if missing
if grep -qxF 'export PATH=$PATH:/opt/sherlog/tui/' ~/.bashrc 2>/dev/null && [ "$FORCE" -ne 1 ]; then
  echo "Skipping PATH update — already in ~/.bashrc"
else
  echo "Adding /opt/sherlog/tui/ to PATH in ~/.bashrc"
  echo 'export PATH=$PATH:/opt/sherlog/tui/' >> ~/.bashrc
  # shellcheck disable=SC1090
  source ~/.bashrc || true
fi