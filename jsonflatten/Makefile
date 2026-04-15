# Makefile for jsonflatten
# Builds CLI binary, WASM module (standard Go and TinyGo), and provides development utilities

.PHONY: all all-tiny build wasm wasm-tiny web web-tiny test clean fmt lint install help

# Binary names
BINARY_NAME=jsonflatten
WASM_NAME=jsonflatten.wasm
WASM_TINY_NAME=jsonflatten-tiny.wasm

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOFMT=gofmt
GOGET=$(GOCMD) get

# TinyGo parameters
TINYGO_VERSION=0.40.1
TINYGO_DIR=./tools
TINYGO=$(TINYGO_DIR)/bin/tinygo
TINYGO_FLAGS=-gc=leaking -no-debug

# Build flags
LDFLAGS=-ldflags "-s -w"

# Default target
all: build wasm

# Build everything including TinyGo
all-tiny: build wasm wasm-tiny

# Build CLI binary for current platform
build:
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) ./cmd/jsonflatten
	@echo "Built: $(BINARY_NAME)"

# Build WASM module (standard Go - 3.1MB)
wasm:
	GOOS=js GOARCH=wasm $(GOBUILD) -o $(WASM_NAME) ./wasm
	@echo "Built: $(WASM_NAME) (standard Go)"
	@ls -lh $(WASM_NAME)

# Download and install TinyGo locally
install-tinygo:
	@if [ ! -f $(TINYGO) ]; then \
		echo "Downloading TinyGo $(TINYGO_VERSION)..."; \
		mkdir -p $(TINYGO_DIR); \
		curl -L -o /tmp/tinygo.tar.gz https://github.com/tinygo-org/tinygo/releases/download/v$(TINYGO_VERSION)/tinygo$(TINYGO_VERSION).linux-amd64.tar.gz; \
		tar -xzf /tmp/tinygo.tar.gz -C $(TINYGO_DIR) --strip-components=1; \
		rm /tmp/tinygo.tar.gz; \
		echo "TinyGo installed to $(TINYGO)"; \
	else \
		echo "TinyGo already installed at $(TINYGO)"; \
	fi

# Build WASM module (TinyGo - ~171KB)
wasm-tiny: install-tinygo
	$(TINYGO) build -o $(WASM_TINY_NAME) -target wasm-unknown $(TINYGO_FLAGS) ./wasm-tiny/
	@echo "Built: $(WASM_TINY_NAME) (TinyGo)"
	@ls -lh $(WASM_TINY_NAME)

# Copy wasm_exec.js to project directory (run once)
wasm-exec-js:
	@echo "Copying wasm_exec.js from Go installation..."
	@cp "$(shell go env GOROOT)/misc/wasm/wasm_exec.js" . 2>/dev/null || \
	 cp "/usr/share/go-1.22/misc/wasm/wasm_exec.js" . 2>/dev/null || \
	 echo "Please manually copy wasm_exec.js from your Go installation"

# Build everything including web dependencies
web: wasm wasm-exec-js
	@echo "Web build complete (standard Go). Serve with: python3 -m http.server 8888"
	@echo "Then open: http://localhost:8888/web/"

# Build with TinyGo
web-tiny: wasm-tiny
	@echo "Web build complete (TinyGo). Serve with: python3 -m http.server 8888"
	@echo "Then open: http://localhost:8888/web/tinygo.html"

# Run all tests
test:
	$(GOTEST) -v ./...

# Run tests with race detection
test-race:
	$(GOTEST) -race ./...

# Run benchmarks
bench:
	$(GOTEST) -bench=. -benchmem ./...

# Format all Go code
fmt:
	$(GOFMT) -w pkg/flatten/*.go cmd/jsonflatten/*.go wasm/*.go

# Clean build artifacts
clean:
	rm -f $(BINARY_NAME) $(WASM_NAME)
	rm -f coverage.out
	@echo "Cleaned build artifacts"

# Install binary to GOPATH/bin
install: build
	$(GOCMD) install ./cmd/jsonflatten
	@echo "Installed to $(shell go env GOPATH)/bin/$(BINARY_NAME)"

# Run the CLI with example
demo:
	echo '{"user":{"name":"John","address":{"city":"NYC"}},"items":["a","b"]}' | ./$(BINARY_NAME) -pretty

# Development server for web interface
dev-server:
	@echo "Starting development server on http://localhost:8888"
	@python3 -m http.server 8888 &

# Generate test coverage
coverage:
	$(GOTEST) -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Help
help:
	@echo "Available targets:"
	@echo "  make build      - Build CLI binary"
	@echo "  make wasm       - Build WASM module"
	@echo "  make web        - Build web components (wasm + wasm_exec.js)"
	@echo "  make test       - Run all tests"
	@echo "  make test-race  - Run tests with race detection"
	@echo "  make fmt        - Format Go code"
	@echo "  make clean      - Remove build artifacts"
	@echo "  make install    - Install binary to GOPATH/bin"
	@echo "  make demo       - Run demo with sample JSON"
	@echo "  make dev-server - Start HTTP server for web interface"
	@echo "  make coverage   - Generate test coverage report"
	@echo "  make help       - Show this help message"
