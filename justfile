default:
  just --list

# Build and run the application
run: build
  sudo ./sherlog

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
install:
  go mod tidy
  # Setup eBPF depdendencies
  sudo ./scripts/ebpf-install.sh

tui:
  go build -o sherlog-tui cmd/sherlog-tui
  ./sherlog-tui


logger-demo:
  go build -o logger mvp/logger-demo/main.go mvp/logger-demo/mapCodes.go
  sudo ./logger
