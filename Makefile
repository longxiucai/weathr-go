.PHONY: build run clean test install help

# Binary name
BINARY_NAME=weathr

# Build the application
build:
	go build -o $(BINARY_NAME) ./cmd/weathr

# Run the application
run:
	go run ./cmd/weathr

# Run with auto-location
run-auto:
	go run ./cmd/weathr --auto-location

# Run with simulated weather
run-rain:
	go run ./cmd/weathr --simulate rain

run-snow:
	go run ./cmd/weathr --simulate snow --night

run-thunder:
	go run ./cmd/weathr --simulate thunderstorm

# Clean build artifacts
clean:
	rm -f $(BINARY_NAME)

# Run tests
test:
	go test -v ./...

# Install to GOPATH/bin
install:
	go install ./cmd/weathr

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

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -o $(BINARY_NAME)-linux-amd64 ./cmd/weathr
	GOOS=linux GOARCH=arm64 go build -o $(BINARY_NAME)-linux-arm64 ./cmd/weathr
	GOOS=darwin GOARCH=amd64 go build -o $(BINARY_NAME)-darwin-amd64 ./cmd/weathr
	GOOS=darwin GOARCH=arm64 go build -o $(BINARY_NAME)-darwin-arm64 ./cmd/weathr
	GOOS=windows GOARCH=amd64 go build -o $(BINARY_NAME)-windows-amd64.exe ./cmd/weathr

# Display help
help:
	@echo "Weathr - Terminal Weather Application (Go Version)"
	@echo ""
	@echo "Usage:"
	@echo "  make build          Build the application"
	@echo "  make run            Run the application"
	@echo "  make run-auto       Run with auto-location detection"
	@echo "  make run-rain       Simulate rain"
	@echo "  make run-snow       Simulate snow at night"
	@echo "  make run-thunder    Simulate thunderstorm"
	@echo "  make clean          Remove build artifacts"
	@echo "  make test           Run tests"
	@echo "  make install        Install to GOPATH/bin"
	@echo "  make deps           Download dependencies"
	@echo "  make fmt            Format code"
	@echo "  make lint           Lint code"
	@echo "  make build-all      Build for multiple platforms"
