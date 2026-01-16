# Cercalia SDK for Go - Makefile
# ================================

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt
GOVET=$(GOCMD) vet
GOLINT=golangci-lint

# Project parameters
MODULE=github.com/cercalia/cercalia-sdk-go
PACKAGES=$(shell go list ./... | grep -v /examples/)
COVERAGE_FILE=coverage.out
COVERAGE_HTML=coverage.html

# Version (can be overridden)
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

# Colors for output
GREEN=\033[0;32m
YELLOW=\033[0;33m
RED=\033[0;31m
NC=\033[0m # No Color

.PHONY: all build test test-coverage test-race clean fmt lint vet deps tidy docs help install-tools check ci release

# Default target
all: deps fmt lint vet test build

## help: Show this help message
help:
	@echo "Cercalia SDK for Go - Available targets:"
	@echo ""
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'
	@echo ""

## build: Build all packages
build:
	@echo "$(GREEN)Building packages...$(NC)"
	$(GOBUILD) -v ./...

## test: Run all tests
test:
	@echo "$(GREEN)Running tests...$(NC)"
	$(GOTEST) -v ./...

## test-short: Run tests in short mode (skip integration tests)
test-short:
	@echo "$(GREEN)Running short tests...$(NC)"
	$(GOTEST) -v -short ./...

## test-coverage: Run tests with coverage report
test-coverage:
	@echo "$(GREEN)Running tests with coverage...$(NC)"
	$(GOTEST) -v -coverprofile=$(COVERAGE_FILE) -covermode=atomic ./...
	$(GOCMD) tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)
	$(GOCMD) tool cover -func=$(COVERAGE_FILE)
	@echo "$(GREEN)Coverage report generated: $(COVERAGE_HTML)$(NC)"

## test-race: Run tests with race detector
test-race:
	@echo "$(GREEN)Running tests with race detector...$(NC)"
	$(GOTEST) -v -race ./...

## test-bench: Run benchmarks
test-bench:
	@echo "$(GREEN)Running benchmarks...$(NC)"
	$(GOTEST) -bench=. -benchmem ./...

## test-package: Run tests for a specific package (usage: make test-package PKG=geocoding)
test-package:
ifndef PKG
	$(error PKG is required. Usage: make test-package PKG=geocoding)
endif
	@echo "$(GREEN)Running tests for package: $(PKG)$(NC)"
	$(GOTEST) -v ./cercalia/$(PKG)/...

## fmt: Format code
fmt:
	@echo "$(GREEN)Formatting code...$(NC)"
	$(GOFMT) -s -w .

## fmt-check: Check if code is formatted
fmt-check:
	@echo "$(GREEN)Checking code formatting...$(NC)"
	@test -z "$$($(GOFMT) -s -l . | tee /dev/stderr)" || (echo "$(RED)Code is not formatted. Run 'make fmt'$(NC)" && exit 1)

## lint: Run linter
lint:
	@echo "$(GREEN)Running linter...$(NC)"
	@if command -v $(GOLINT) >/dev/null 2>&1; then \
		$(GOLINT) run ./...; \
	else \
		echo "$(YELLOW)golangci-lint not installed. Run 'make install-tools' to install it.$(NC)"; \
		echo "$(YELLOW)Falling back to go vet...$(NC)"; \
		$(GOVET) ./...; \
	fi

## vet: Run go vet
vet:
	@echo "$(GREEN)Running go vet...$(NC)"
	$(GOVET) ./...

## deps: Download dependencies
deps:
	@echo "$(GREEN)Downloading dependencies...$(NC)"
	$(GOMOD) download

## tidy: Tidy go.mod and go.sum
tidy:
	@echo "$(GREEN)Tidying modules...$(NC)"
	$(GOMOD) tidy

## verify: Verify dependencies
verify:
	@echo "$(GREEN)Verifying dependencies...$(NC)"
	$(GOMOD) verify

## clean: Clean build artifacts
clean:
	@echo "$(GREEN)Cleaning...$(NC)"
	$(GOCMD) clean
	rm -f $(COVERAGE_FILE) $(COVERAGE_HTML)
	rm -rf dist/

## docs: Generate and serve documentation locally using pkgsite
docs:
	@echo "$(GREEN)Starting documentation server at http://localhost:6060/$(MODULE)$(NC)"
	@echo "$(YELLOW)Press Ctrl+C to stop$(NC)"
	@if command -v pkgsite >/dev/null 2>&1; then \
		pkgsite -http=:6060; \
	else \
		echo "$(YELLOW)pkgsite not installed. Run 'make install-tools' to install it.$(NC)"; \
		godoc -http=:6060; \
	fi

## docs-publish: Request pkg.go.dev to update documentation (requires VERSION and CONFIRM=true)
docs-publish:
ifndef VERSION
	$(error VERSION is required. Usage: make docs-publish VERSION=v1.0.0)
endif
ifneq ($(CONFIRM),true)
	$(error This action will make the version public on pkg.go.dev. Run with CONFIRM=true to proceed)
endif
	@echo "$(GREEN)Publishing $(MODULE)@$(VERSION) to Go Proxy...$(NC)"
	@GOPROXY=https://proxy.golang.org go list -m $(MODULE)@$(VERSION)
	@echo "$(GREEN)Success! Documentation will be available at: https://pkg.go.dev/$(MODULE)@$(VERSION)$(NC)"

## docs-generate: Generate static documentation
docs-generate:
	@echo "$(GREEN)Generating static documentation...$(NC)"
	@mkdir -p docs
	@if command -v gomarkdoc >/dev/null 2>&1; then \
		gomarkdoc --output docs/api.md ./...; \
		echo "$(GREEN)Documentation generated in docs/api.md$(NC)"; \
	else \
		echo "$(YELLOW)gomarkdoc not installed. Run 'make install-tools' to install it.$(NC)"; \
	fi

## install-tools: Install development tools
install-tools:
	@echo "$(GREEN)Installing development tools...$(NC)"
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/godoc@latest
	go install golang.org/x/pkgsite/cmd/pkgsite@latest
	go install github.com/princjef/gomarkdoc/cmd/gomarkdoc@latest
	go install github.com/goreleaser/goreleaser@latest
	@echo "$(GREEN)Tools installed successfully$(NC)"

## check: Run all checks (format, lint, vet, test)
check: fmt-check lint vet test
	@echo "$(GREEN)All checks passed!$(NC)"

## ci: Run CI pipeline (deps, check, coverage)
ci: deps check test-coverage
	@echo "$(GREEN)CI pipeline completed!$(NC)"

## release: Create a new release (usage: make release VERSION=v1.0.0)
release:
ifndef VERSION
	$(error VERSION is required. Usage: make release VERSION=v1.0.0)
endif
	@echo "$(GREEN)Creating release $(VERSION)...$(NC)"
	@if [ -z "$$(git status --porcelain)" ]; then \
		git tag -a $(VERSION) -m "Release $(VERSION)"; \
		git push origin $(VERSION); \
		echo "$(GREEN)Release $(VERSION) created and pushed!$(NC)"; \
	else \
		echo "$(RED)Working directory is not clean. Commit or stash changes first.$(NC)"; \
		exit 1; \
	fi

## release-dry-run: Test release process without pushing
release-dry-run:
	@echo "$(GREEN)Testing release process...$(NC)"
	@if command -v goreleaser >/dev/null 2>&1; then \
		goreleaser release --snapshot --skip-publish --clean; \
	else \
		echo "$(YELLOW)goreleaser not installed. Run 'make install-tools' to install it.$(NC)"; \
	fi

## update-deps: Update all dependencies
update-deps:
	@echo "$(GREEN)Updating dependencies...$(NC)"
	$(GOGET) -u ./...
	$(GOMOD) tidy
	@echo "$(GREEN)Dependencies updated!$(NC)"

## security: Run security scan
security:
	@echo "$(GREEN)Running security scan...$(NC)"
	@if command -v gosec >/dev/null 2>&1; then \
		gosec ./...; \
	else \
		echo "$(YELLOW)gosec not installed. Install with: go install github.com/securego/gosec/v2/cmd/gosec@latest$(NC)"; \
	fi

## vulncheck: Check for known vulnerabilities
vulncheck:
	@echo "$(GREEN)Checking for vulnerabilities...$(NC)"
	@if command -v govulncheck >/dev/null 2>&1; then \
		govulncheck ./...; \
	else \
		echo "$(YELLOW)govulncheck not installed. Install with: go install golang.org/x/vuln/cmd/govulncheck@latest$(NC)"; \
	fi

## version: Show version information
version:
	@echo "Module: $(MODULE)"
	@echo "Version: $(VERSION)"
	@echo "Go version: $(shell go version)"

## count-tests: Count total number of tests
count-tests:
	@echo "$(GREEN)Counting tests...$(NC)"
	@$(GOTEST) -v ./... 2>&1 | grep -c "^--- PASS" || true

## list-packages: List all packages
list-packages:
	@echo "$(GREEN)Packages:$(NC)"
	@go list ./...

## env: Show environment information
env:
	@echo "$(GREEN)Environment:$(NC)"
	@echo "GOPATH: $(shell go env GOPATH)"
	@echo "GOROOT: $(shell go env GOROOT)"
	@echo "GOOS: $(shell go env GOOS)"
	@echo "GOARCH: $(shell go env GOARCH)"
	@echo "GO111MODULE: $(shell go env GO111MODULE)"
