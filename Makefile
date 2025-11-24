.PHONY: test test-coverage fmt lint example clean

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Run example
example:
	go run example.go

# Clean build artifacts
clean:
	rm -f coverage.out coverage.html
	go clean

# Install dependencies
deps:
	go mod download
	go mod tidy

# Build (just verify it compiles)
build:
	go build -v ./...
