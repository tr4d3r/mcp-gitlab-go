.PHONY: build clean test lint run install

# Variables
BINARY_NAME=mcp-server-gitlab
BUILD_DIR=dist
GO_FILES=$(shell find . -name "*.go" -type f)

# Default target
all: build

# Build the binary
build: $(BUILD_DIR)/$(BINARY_NAME)

$(BUILD_DIR)/$(BINARY_NAME): $(GO_FILES)
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) .
	@chmod +x $(BUILD_DIR)/$(BINARY_NAME)

# Install dependencies
install:
	go mod download
	go mod tidy

# Run tests
test:
	go test -v ./...

# Run linter
lint:
	golangci-lint run

# Clean build artifacts
clean:
	rm -rf $(BUILD_DIR)
	go clean

# Run the server (requires environment variables)
run: build
	$(BUILD_DIR)/$(BINARY_NAME)

# Format code
fmt:
	go fmt ./...

# Check for security vulnerabilities
security:
	gosec ./...

# Generate documentation
docs:
	godoc -http=:6060

# Development mode with hot reload (requires air)
dev:
	air

# Check dependencies for updates
deps-check:
	go list -u -m all

# Update dependencies
deps-update:
	go get -u ./...
	go mod tidy

# Cross-compile for different platforms
build-all: build-linux build-darwin build-windows

build-linux:
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 .

build-darwin:
	@mkdir -p $(BUILD_DIR)
	GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 .

build-windows:
	@mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe .

# Help target
help:
	@echo "Available targets:"
	@echo "  build       - Build the binary"
	@echo "  install     - Install dependencies"
	@echo "  test        - Run tests"
	@echo "  lint        - Run linter"
	@echo "  clean       - Clean build artifacts"
	@echo "  run         - Build and run the server"
	@echo "  fmt         - Format code"
	@echo "  security    - Check for security vulnerabilities"
	@echo "  docs        - Generate and serve documentation"
	@echo "  dev         - Run in development mode with hot reload"
	@echo "  deps-check  - Check dependencies for updates"
	@echo "  deps-update - Update dependencies"
	@echo "  build-all   - Cross-compile for all platforms"
	@echo "  help        - Show this help message"
