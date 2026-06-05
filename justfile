default:
  just --list

# Run a specific file
run:
  go build -o sherlog cmd/sherlog/main.go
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
  go build -o sherlog-tui cmd/sherlog-tui/main.go
  ./sherlog-tui

