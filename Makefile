GO := go

.PHONY: test test-cover test-cover-check fmt lint clean build check release-test release help

# Testing
test:
	@echo "Running tests..."
	$(GO) test ./...

test-cover:
	@echo "Running tests with coverage..."
	$(GO) test -cover ./...

test-cover-check:
	@echo "Running tests with coverage gate (100%)..."
	$(GO) test -race -coverprofile=coverage.out -covermode=atomic ./... > /dev/null
	@total=$$($(GO) tool cover -func=coverage.out | awk '/^total:/ {gsub(/%/,"",$$3); print $$3}'); \
	if [ "$$total" != "100.0" ]; then \
		echo "Coverage is $$total%, required 100%"; \
		$(GO) tool cover -func=coverage.out | awk '$$3 != "100.0%"'; \
		exit 1; \
	fi; \
	echo "Coverage is 100%"
	@rm -f coverage.out

# Code quality
fmt:
	@echo "Formatting code..."
	gofmt -s -w .

fmt-check:
	@echo "Checking code formatting..."
	@if [ "$$(gofmt -s -l . | wc -l)" -gt 0 ]; then \
		echo "The following files are not formatted:"; \
		gofmt -s -l .; \
		exit 1; \
	fi

lint:
	@echo "Running linter..."
	$(GO) vet ./...
	@if command -v golangci-lint >/dev/null 2>&1; then \
		if ! golangci-lint version 2>&1 | grep -q 'version 2\.'; then \
			echo "golangci-lint v2 is required. Install it with:"; \
			echo "  go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2"; \
			exit 1; \
		fi; \
		echo "Running golangci-lint..."; \
		golangci-lint run; \
	else \
		echo "golangci-lint not found, skipping advanced linting"; \
	fi

# Building
build:
	@echo "Building all packages..."
	$(GO) build ./...

# CI checks (same as GitHub Actions)
check: fmt-check lint test build test-cover-check
	@echo "All checks passed!"

# Release management
release-test:
	@echo "Testing release configuration..."
	goreleaser check
	goreleaser release --snapshot --clean

release:
	@echo "Creating release..."
	goreleaser release --clean

# Cleanup
clean:
	@echo "Cleaning up..."
	$(GO) clean ./...
	rm -f coverage.out
	rm -rf dist/
	@echo "Done!"

# Development
dev-deps:
	@echo "Installing development dependencies..."
	go install github.com/goreleaser/goreleaser@latest

# Help
help:
	@echo "Available commands:"
	@echo ""
	@echo "Testing:"
	@echo "  make test         - Run all tests"
	@echo "  make test-cover   - Run tests with coverage"
	@echo ""
	@echo "Code Quality:"
	@echo "  make fmt          - Format all Go files"
	@echo "  make fmt-check    - Check if code is formatted"
	@echo "  make lint         - Run go vet linter"
	@echo ""
	@echo "Building:"
	@echo "  make build        - Build all packages"
	@echo ""
	@echo "Release Management:"
	@echo "  make release-test   - Test release configuration"
	@echo "  make release        - Create actual release"
	@echo ""
	@echo "CI/CD:"
	@echo "  make check        - Run all CI checks (fmt, lint, test, build)"
	@echo ""
	@echo "Development:"
	@echo "  make dev-deps     - Install development dependencies"
	@echo "  make clean        - Clean build artifacts"
