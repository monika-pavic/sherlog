default:
  just --list

# Build and run the application
run: build
  sudo ./sherlog

# Build the application
build: 
  go tool bpf2go -tags linux -output-dir internal/kernel/ebpf -target amd64 -go-package=ebpf bpf internal/kernel/ebpf/keylogger.bpf.c -- -I. -O2
  go build -o sherlog cmd/sherlog/main.go

update:
  go mod tidy

# Run all tests
test: 
  echo "Running tests is not implemented yet"

# Setup the environment
install:
  go mod tidy
  sudo ./scripts/ebpf-install.sh