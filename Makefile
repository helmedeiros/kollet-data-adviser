.PHONY: build test test-coverage clean install run-funnel run-behavior

# Build the binary
build:
	go build -o kollet cmd/kollet/main.go

# Build optimized for production
build-prod:
	go build -ldflags="-s -w" -o kollet cmd/kollet/main.go

# Run all tests
test:
	go test ./... -v

# Run tests with coverage
test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out
	@echo "\nTo view HTML coverage report, run: make coverage-html"

# Generate HTML coverage report
coverage-html:
	go tool cover -html=coverage.out

# Run tests with race detector
test-race:
	go test ./... -race -v

# Clean build artifacts
clean:
	rm -f kollet kollet-linux kollet.exe coverage.out
	rm -rf data/*.db

# Install dependencies
deps:
	go mod download
	go mod tidy

# Initialize database
init-db: build
	./kollet init-db

# Run funnel analysis
run-funnel: build
	./kollet analyze funnel

# Run behavior analysis
run-behavior: build
	./kollet analyze behavior

# Cross-compile for Linux
build-linux:
	GOOS=linux GOARCH=amd64 go build -o kollet-linux cmd/kollet/main.go

# Cross-compile for Windows
build-windows:
	GOOS=windows GOARCH=amd64 go build -o kollet.exe cmd/kollet/main.go

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	go vet ./...

# Full check (format, lint, test)
check: fmt lint test

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build the binary"
	@echo "  build-prod     - Build optimized binary"
	@echo "  test           - Run all tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  coverage-html  - Generate HTML coverage report"
	@echo "  test-race      - Run tests with race detector"
	@echo "  clean          - Clean build artifacts"
	@echo "  deps           - Install dependencies"
	@echo "  init-db        - Initialize database"
	@echo "  run-funnel     - Run funnel analysis"
	@echo "  run-behavior   - Run behavior analysis"
	@echo "  build-linux    - Cross-compile for Linux"
	@echo "  build-windows  - Cross-compile for Windows"
	@echo "  fmt            - Format code"
	@echo "  lint           - Run linter"
	@echo "  check          - Format, lint, and test"
