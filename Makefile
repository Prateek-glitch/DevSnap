# DevSnap Makefile
# ==========================================
# Build, test, and development automation
# ==========================================

# Variables
BINARY_NAME := devsnap
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
LDFLAGS := -ldflags "-s -w \
	-X github.com/devsnap-io/devsnap/internal/buildinfo.Version=$(VERSION) \
	-X github.com/devsnap-io/devsnap/internal/buildinfo.Commit=$(COMMIT) \
	-X github.com/devsnap-io/devsnap/internal/buildinfo.BuildTime=$(BUILD_TIME)"

GO := go
GOTEST := $(GO) test
GOBUILD := $(GO) build
GOVET := $(GO) vet
GOFMT := gofmt

# Directories
CMD_DIR := ./cmd/devsnap
BIN_DIR := ./bin
COVER_DIR := ./coverage

# ==========================================
# Default target
# ==========================================

.PHONY: all
all: lint test build ## Run lint, test, and build

# ==========================================
# Build
# ==========================================

.PHONY: build
build: ## Build the devsnap binary
	@echo "==> Building $(BINARY_NAME)..."
	@mkdir -p $(BIN_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BIN_DIR)/$(BINARY_NAME) $(CMD_DIR)
	@echo "==> Binary: $(BIN_DIR)/$(BINARY_NAME)"

.PHONY: install
install: ## Install devsnap to $GOPATH/bin
	@echo "==> Installing $(BINARY_NAME)..."
	$(GO) install $(LDFLAGS) $(CMD_DIR)

# ==========================================
# Development
# ==========================================

.PHONY: run
run: build ## Build and run devsnap
	$(BIN_DIR)/$(BINARY_NAME)

.PHONY: dev
dev: ## Run with go run (faster iteration)
	$(GO) run $(CMD_DIR) $(ARGS)

# ==========================================
# Testing
# ==========================================

.PHONY: test
test: ## Run all tests
	@echo "==> Running tests..."
	$(GOTEST) -v -race -count=1 ./...

.PHONY: test-short
test-short: ## Run tests without integration tests
	@echo "==> Running short tests..."
	$(GOTEST) -v -race -short ./...

.PHONY: test-cover
test-cover: ## Run tests with coverage report
	@echo "==> Running tests with coverage..."
	@mkdir -p $(COVER_DIR)
	$(GOTEST) -v -race -coverprofile=$(COVER_DIR)/coverage.out -covermode=atomic ./...
	$(GO) tool cover -html=$(COVER_DIR)/coverage.out -o $(COVER_DIR)/coverage.html
	@echo "==> Coverage report: $(COVER_DIR)/coverage.html"

.PHONY: bench
bench: ## Run benchmarks
	@echo "==> Running benchmarks..."
	$(GOTEST) -bench=. -benchmem ./...

# ==========================================
# Code Quality
# ==========================================

.PHONY: lint
lint: ## Run linters
	@echo "==> Running vet..."
	$(GOVET) ./...
	@echo "==> Checking formatting..."
	@test -z "$$($(GOFMT) -l .)" || (echo "Files not formatted:" && $(GOFMT) -l . && exit 1)

.PHONY: fmt
fmt: ## Format all Go files
	@echo "==> Formatting..."
	$(GOFMT) -w .

# ==========================================
# Dependencies
# ==========================================

.PHONY: deps
deps: ## Download and tidy dependencies
	@echo "==> Downloading dependencies..."
	$(GO) mod download
	$(GO) mod tidy

.PHONY: deps-verify
deps-verify: ## Verify dependencies
	$(GO) mod verify

# ==========================================
# Cleanup
# ==========================================

.PHONY: clean
clean: ## Remove build artifacts
	@echo "==> Cleaning..."
	@rm -rf $(BIN_DIR) $(COVER_DIR)
	$(GO) clean -cache -testcache

# ==========================================
# Help
# ==========================================

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'
