default:
  just --list

# Build and run the application
# flag --debug-level can be set to debug/info/warn/error
# Build and run the application
run log_level="":
    just build
    sudo ./sherlog {{ if log_level != "" { "--log-level " + log_level } else { "" } }}

# Build the application
build: 
  go tool bpf2go -tags linux -output-dir internal/ebpf -target amd64 -go-package=ebpf xclients internal/ebpf/xclients.bpf.c -- -I. -O2
  go tool bpf2go -tags linux -output-dir internal/ebpf -target amd64 -go-package=ebpf kernel_keyboard_notifier internal/ebpf/kernel_keyboard_notifier.bpf.c -- -I. -O2
  go build -o sherlog cmd/sherlog/main.go

update:
  go mod tidy

# Run all tests
test: 
  echo "Running tests is not implemented yet"


# Setup the environment
setup:
  go mod tidy
  # Setup eBPF depdendencies
  sudo ./scripts/install-dependencies.sh
  sudo ./scripts/install-ebpf.sh
  sudo ./scripts/install-sherlog.sh

install:
  just setup
  just build


tui:
  go build -o sherlog-tui cmd/sherlog-tui/main.go
  ./sherlog-tui

notify:
    go build -o notification-client cmd/notification-client/main.go
    ./notification-client


logger-demo:
  go build -o logger mvp/DEMO/logger-demo/main.go mvp/DEMO/logger-demo/mapCodes.go
  sudo ./scripts/usb-demo-watcher.sh

logger:
  go build -o logger mvp/DEMO/logger-demo/main.go mvp/DEMO/logger-demo/mapCodes.go
  sudo ./logger
