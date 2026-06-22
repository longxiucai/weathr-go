.PHONY: build run clean test install help

# Binary name
BINARY_NAME=weathr-go
VERSION=1.0.0
LDFLAGS=-ldflags "-s -w"

# Build the application
build:
	go build $(LDFLAGS) -o $(BINARY_NAME) .

# Run the application
run:
	go run .

# Run with auto-location
run-auto:
	go run . --auto-location

# Run with simulated weather
run-rain:
	go run . --simulate rain

run-snow:
	go run . --simulate snow --night

run-thunder:
	go run . --simulate thunderstorm

run-clear-night:
	go run . --simulate clear --night

run-leaves:
	go run . --simulate clear --leaves

run-random:
	go run . --random-weather

# Clean build artifacts
clean:
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_NAME)-linux-*
	rm -f $(BINARY_NAME)-darwin-*
	rm -f $(BINARY_NAME)-windows-*

# Run tests
test:
	go test -v ./...

# Install to GOPATH/bin
install:
	go install .

# Download dependencies
deps:
	go mod download
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Vet code
vet:
	go vet ./...

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BINARY_NAME)-linux-amd64 .
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(BINARY_NAME)-linux-arm64 .
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BINARY_NAME)-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(BINARY_NAME)-darwin-arm64 .
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BINARY_NAME)-windows-amd64.exe .

# Display help
help:
	@echo "Weathr - Terminal Weather Application (Go Version)"
	@echo ""
	@echo "Usage:"
	@echo "  make build            Build the application"
	@echo "  make run              Run the application"
	@echo "  make run-auto         Run with auto-location detection"
	@echo "  make run-rain         Simulate rain"
	@echo "  make run-snow         Simulate snow at night"
	@echo "  make run-thunder      Simulate thunderstorm"
	@echo "  make run-clear-night  Simulate clear night (moon + stars)"
	@echo "  make run-leaves       Simulate clear day with falling leaves"
	@echo "  make run-random       Run with random weather cycling"
	@echo "  make clean            Remove build artifacts"
	@echo "  make test             Run tests"
	@echo "  make install          Install to GOPATH/bin"
	@echo "  make deps             Download dependencies"
	@echo "  make fmt              Format code"
	@echo "  make vet              Vet code"
	@echo "  make lint             Lint code"
	@echo "  make build-all        Build for multiple platforms"
