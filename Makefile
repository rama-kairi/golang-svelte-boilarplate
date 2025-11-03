# Go linting and formatting scripts

.PHONY: lint format tidy vet test check

# Run golangci-lint if available, otherwise use go vet
lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run --timeout=30s ./...; \
	else \
		echo "golangci-lint not found, using go vet instead"; \
		go vet ./...; \
	fi

# Format Go code
format:
	@echo "Formatting Go code..."
	@gofmt -w -l . || true
	@echo "Formatting complete"

# Run go mod tidy
tidy:
	@echo "Running go mod tidy..."
	@go mod tidy
	@echo "Go mod tidy complete"

# Run go vet
vet:
	@echo "Running go vet..."
	@go vet ./...

# Run tests
test:
	@echo "Running tests..."
	@go test ./...

# Run all checks
check: format tidy vet lint test
	@echo "All checks complete"
