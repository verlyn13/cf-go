# Makefile for cf-go CLI

# Variables
BINARY_NAME = cf
INSTALL_PATH = ~/bin
BUILD_DIR = .
# Build by package path to be robust to working directory
CMD_PKG = ./cmd/cf
VERSION = $(shell git describe --tags --always --dirty 2>/dev/null || echo "0.1.0")
LDFLAGS = -X main.version=$(VERSION)

# Colors for output
GREEN = \033[0;32m
YELLOW = \033[1;33m
NC = \033[0m # No Color

.PHONY: all build install clean test help

# Default target
all: build

# Build the binary

build:
	@echo "$(GREEN)Building $(BINARY_NAME)...$(NC)"
	@go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME) $(CMD_PKG)
	@echo "$(GREEN)✓ Build complete: $(BUILD_DIR)/$(BINARY_NAME)$(NC)"

# Install to ~/bin
install: build
	@echo "$(GREEN)Installing to $(INSTALL_PATH)...$(NC)"
	@mkdir -p $(INSTALL_PATH)
	@cp $(BUILD_DIR)/$(BINARY_NAME) $(INSTALL_PATH)/$(BINARY_NAME)-go
	@echo "$(GREEN)✓ Installed to $(INSTALL_PATH)/$(BINARY_NAME)-go$(NC)"
	@echo "$(YELLOW)Note: Installed as 'cf-go' to avoid conflict with existing bash version$(NC)"
	@echo "$(YELLOW)To replace the bash version, run: make replace$(NC)"

# Replace the existing bash version
replace: build
	@echo "$(YELLOW)Backing up existing cf to cf.bash...$(NC)"
	@if [ -f $(INSTALL_PATH)/$(BINARY_NAME) ]; then \
		mv $(INSTALL_PATH)/$(BINARY_NAME) $(INSTALL_PATH)/$(BINARY_NAME).bash; \
	fi
	@cp $(BUILD_DIR)/$(BINARY_NAME) $(INSTALL_PATH)/$(BINARY_NAME)
	@echo "$(GREEN)✓ Replaced $(INSTALL_PATH)/$(BINARY_NAME)$(NC)"
	@echo "$(GREEN)✓ Old version backed up to $(INSTALL_PATH)/$(BINARY_NAME).bash$(NC)"

# Clean build artifacts
clean:
	@echo "$(YELLOW)Cleaning...$(NC)"
	@rm -f $(BUILD_DIR)/$(BINARY_NAME)
	@echo "$(GREEN)✓ Clean complete$(NC)"

# Run tests
test:
	@echo "$(GREEN)Running tests...$(NC)"
	@GOCACHE=$(PWD)/.gocache GOTMPDIR=$(PWD)/.gocache/tmp go test -v ./...

# Format code
fmt:
	@echo "$(GREEN)Formatting code...$(NC)"
	@go fmt ./...
	@echo "$(GREEN)✓ Code formatted$(NC)"

# Lint code
lint:
	@echo "$(GREEN)Linting code...$(NC)"
	@golangci-lint run || true
	@echo "$(GREEN)✓ Linting complete$(NC)"

# Run tests with coverage
test-coverage:
	@echo "$(GREEN)Running tests with coverage...$(NC)"
	@mkdir -p $(PWD)/.gocache/tmp
	@GOCACHE=$(PWD)/.gocache GOTMPDIR=$(PWD)/.gocache/tmp go test ./... -covermode=atomic -coverprofile=coverage.out
	@go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)✓ Coverage report: coverage.html$(NC)"

# CI scan with Codex
ci-scan: test-coverage
	@echo "$(GREEN)Running CI coverage gate...$(NC)"
	@codex --profile ci run coverage-gate --input coverage.out --vars threshold=0.40

# Generate release notes with Codex
release-notes:
	@echo "$(GREEN)Generating release notes...$(NC)"
	@git fetch --tags
	@codex run release-notes --profile writer > RELEASE_NOTES.md
	@echo "$(GREEN)✓ Release notes: RELEASE_NOTES.md$(NC)"

# Architecture audit with Codex
arch-audit:
	@echo "$(GREEN)Running architecture audit...$(NC)"
	@codex run arch-audit --profile architect

# Bootstrap tests with Codex
test-bootstrap:
	@echo "$(GREEN)Bootstrapping test suite...$(NC)"
	@codex run test-bootstrap --profile qa

# Security threat model with Codex
threat-model:
	@echo "$(GREEN)Generating threat model...$(NC)"
	@codex run threat-model --profile security

# Documentation outline with Codex
docs-outline:
	@echo "$(GREEN)Creating documentation outline...$(NC)"
	@codex run docs-outline --profile writer

# Show help
help:
	@echo "Available targets:"
	@echo ""
	@echo "$(YELLOW)Build & Install:$(NC)"
	@echo "  $(GREEN)build$(NC)         - Build the binary"
	@echo "  $(GREEN)install$(NC)       - Install to ~/bin as cf-go"
	@echo "  $(GREEN)replace$(NC)       - Replace existing bash cf with Go version"
	@echo "  $(GREEN)clean$(NC)         - Remove build artifacts"
	@echo ""
	@echo "$(YELLOW)Testing & Quality:$(NC)"
	@echo "  $(GREEN)test$(NC)          - Run tests"
	@echo "  $(GREEN)test-coverage$(NC) - Run tests with coverage report"
	@echo "  $(GREEN)fmt$(NC)           - Format code"
	@echo "  $(GREEN)lint$(NC)          - Lint code (requires golangci-lint)"
	@echo "  $(GREEN)ci-scan$(NC)       - Run CI coverage gate with Codex"
	@echo ""
	@echo "$(YELLOW)Codex Commands:$(NC)"
	@echo "  $(GREEN)arch-audit$(NC)    - Architecture review with Codex"
	@echo "  $(GREEN)test-bootstrap$(NC)- Bootstrap test suite with Codex"
	@echo "  $(GREEN)threat-model$(NC)  - Generate security threat model"
	@echo "  $(GREEN)docs-outline$(NC)  - Create documentation outline"
	@echo "  $(GREEN)release-notes$(NC) - Generate release notes from commits"
	@echo "  $(GREEN)preflight$(NC)     - Run cf-go preflight report"
	@echo "  $(GREEN)token-audit$(NC)   - Audit CF token needs and gaps"
	@echo "  $(GREEN)docs-fix$(NC)      - Propose minimal docs patch for guard"
	@echo ""
	@echo "  $(GREEN)help$(NC)          - Show this help message"

# Convenience wrappers for Codex commands
preflight:
	@echo "$(GREEN)Running preflight...$(NC)"
	@codex run preflight --profile agent || true

token-audit:
	@echo "$(GREEN)Auditing tokens...$(NC)"
	@codex run token-audit --profile security || true

docs-fix:
	@echo "$(GREEN)Checking docs guard compliance...$(NC)"
	@codex run docs-fix --profile writer || true
