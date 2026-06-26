default:
  just --list

# Run a specific file
run:
  go build -o sherlog cmd/sherlog/main.go
  #generate go tool bpf2go -tags linux -target amd64 bpf keylogger.bpf.c -- -I. -O2
  sudo ./sherlog

build: 
  go build -o sherlog cmd/sherlog/main.go

update:
  go mod tidy

# Run tests
test: 
  echo "Running tests is not implemented yet"

# Setup the environment
install:
  echo "Installing dependencies is not implemented yet"

tui:
  go build -o sherlog-tui ./cmd/sherlog-tui
  ./sherlog-tui

notify:
    go build -o notification-client cmd/notification-client/main.go
    ./notification-client



logger-demo:
  go build -o logger mvp/logger-demo/main.go mvp/logger-demo/mapCodes.go
  sudo ./logger