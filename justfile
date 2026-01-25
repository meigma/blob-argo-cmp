# Blob Argo CMP build tasks
set shell := ["bash", "-euo", "pipefail", "-c"]

# Build configuration
version := env_var_or_default("VERSION", "dev")
image := env_var_or_default("IMAGE", "ghcr.io/meigma/blob-cmp")
ldflags := "-s -w -X github.com/meigma/blob-argo-cmp/internal/cli.Version=" + version

# Default recipe: validate code
default: fmt vet lint test

# CI recipe: full validation pipeline
ci: fmt vet lint test build

# Format check (fails if code needs formatting)
fmt:
    @echo "Checking formatting..."
    @test -z "$(gofmt -l .)" || (echo "Files need formatting:"; gofmt -l .; exit 1)

# Run go vet
vet:
    @echo "Running go vet..."
    go vet ./...

# Run golangci-lint
lint:
    @echo "Running golangci-lint..."
    golangci-lint run

# Run tests with race detection and coverage
test:
    @echo "Running tests..."
    go test -race -cover ./...

# Build the binary
build:
    @echo "Building blob-cmp..."
    go build -ldflags="{{ldflags}}" -o bin/blob-cmp ./cmd/blob-cmp

# Build Docker image
docker:
    @echo "Building Docker image {{image}}:{{version}}..."
    docker build -t {{image}}:{{version}} .

# Build and push Docker image
docker-push: docker
    @echo "Pushing Docker image {{image}}:{{version}}..."
    docker push {{image}}:{{version}}

# Run go mod tidy
tidy:
    @echo "Running go mod tidy..."
    go mod tidy

# Format code (modifies files)
fmt-write:
    @echo "Formatting code..."
    gofmt -w .

# Clean build artifacts
clean:
    @echo "Cleaning build artifacts..."
    rm -rf bin/

# Install development tools
tools:
    @echo "Installing development tools..."
    go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Show available recipes
help:
    @just --list
