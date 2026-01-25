# Contributing to Blob Argo CMP

Thank you for your interest in contributing to Blob Argo CMP! This document provides guidelines and instructions for contributing.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Workflow](#development-workflow)
- [Code Style](#code-style)
- [Commit Guidelines](#commit-guidelines)
- [Testing](#testing)
- [Pull Request Process](#pull-request-process)
- [Getting Help](#getting-help)

## Code of Conduct

We are committed to providing a welcoming and inclusive environment. Please be respectful and constructive in all interactions. Harassment, discrimination, or abusive behavior will not be tolerated.

## Getting Started

### Prerequisites

- **Go 1.25+** - [Installation guide](https://go.dev/doc/install)
- **Docker** - Required for building container images
- **golangci-lint** - Go linter ([installation](https://golangci-lint.run/welcome/install/))
- **kubectl** - For testing with Kubernetes (optional)

### Setup

1. Fork the repository on GitHub

2. Clone your fork:
   ```bash
   git clone https://github.com/YOUR_USERNAME/blob-argo-cmp.git
   cd blob-argo-cmp
   ```

3. Add the upstream remote:
   ```bash
   git remote add upstream https://github.com/meigma/blob-argo-cmp.git
   ```

4. Verify your setup:
   ```bash
   make test
   make lint
   ```

## Development Workflow

### Creating a Branch

Create a feature branch from `master`:

```bash
git checkout master
git pull upstream master
git checkout -b feat/your-feature-name
```

Use descriptive branch names with prefixes like `feat/`, `fix/`, `docs/`, or `refactor/`.

### Available Commands

Use `make` to run common development tasks:

| Command | Description |
|---------|-------------|
| `make build` | Build the blob-cmp binary |
| `make test` | Run unit tests with race detection |
| `make lint` | Run golangci-lint |
| `make docker` | Build Docker image |
| `make docker-push` | Build and push Docker image |
| `make tidy` | Run go mod tidy |
| `make clean` | Remove build artifacts |

### Testing with Argo CD

To test the plugin with a real Argo CD installation:

1. Build and push the image to a registry accessible by your cluster:
   ```bash
   make docker-push IMAGE=your-registry/blob-cmp VERSION=dev
   ```

2. Update the image reference in `deploy/patch-repo-server.yaml`

3. Apply the deployment manifests:
   ```bash
   kubectl apply -f deploy/configmap.yaml
   kubectl apply -f deploy/policy-configmap.yaml
   kubectl patch deployment argocd-repo-server -n argocd --patch-file deploy/patch-repo-server.yaml
   ```

4. Create a test Application that uses the plugin

## Code Style

### Formatting

Code must be formatted with `gofmt`:

```bash
gofmt -l .        # Check formatting
gofmt -w .        # Fix formatting
```

Imports must be organized in groups:
1. Standard library
2. External packages
3. Local packages (`github.com/meigma/blob-argo-cmp`)

### Linting

All code must pass `golangci-lint` with no errors:

```bash
make lint
```

### Best Practices

- Keep functions focused and concise
- Use meaningful variable and function names
- Add godoc comments for exported functions and types
- Handle errors explicitly; avoid ignoring them
- Use `context.Context` for cancellation and timeouts

## Commit Guidelines

This project uses [Conventional Commits](https://www.conventionalcommits.org/) for automated versioning and changelog generation.

### Format

```
<type>[optional scope]: <description>

[optional body]

[optional footer(s)]
```

### Types and Version Impact

| Type | Version Bump | Example |
|------|--------------|---------|
| `fix:` | Patch (0.0.x) | `fix: handle empty policy file gracefully` |
| `feat:` | Minor (0.x.0) | `feat: add support for tag-based caching` |
| `feat!:` | Major (x.0.0) | `feat!: change policy configuration format` |
| `BREAKING CHANGE:` | Major (x.0.0) | Footer indicating breaking change |

Other types (no version bump, but tracked in changelog):
- `docs:` - Documentation changes
- `chore:` - Maintenance tasks
- `test:` - Test additions or fixes
- `ci:` - CI/CD changes
- `refactor:` - Code refactoring

### Examples

```bash
# Bug fix
git commit -m "fix: prevent panic when policy file is missing"

# New feature
git commit -m "feat: add caching support for OCI blob archives"

# Breaking change
git commit -m "feat!: require apiVersion in policy config"

# With scope
git commit -m "fix(extract): handle multi-document YAML correctly"
```

## Testing

### Unit Tests

Run unit tests:

```bash
make test
```

Tests run with race detection enabled.

### Writing Tests

- Use [testify](https://github.com/stretchr/testify) for assertions
- Place test files alongside source files (`foo_test.go`)
- Use table-driven tests for multiple test cases

Example:

```go
func TestResolvePolicy(t *testing.T) {
    tests := []struct {
        name    string
        blobRef string
        config  *PolicyConfig
        want    *PolicySpec
        wantErr bool
    }{
        // test cases...
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // test implementation
        })
    }
}
```

## Pull Request Process

### Before Submitting

1. **Sync with upstream**:
   ```bash
   git fetch upstream
   git rebase upstream/master
   ```

2. **Run all checks**:
   ```bash
   make test
   make lint
   ```

### Submitting a PR

1. Push your branch to your fork:
   ```bash
   git push origin feat/your-feature-name
   ```

2. Open a Pull Request against `meigma/blob-argo-cmp:master`

3. Fill out the PR template with:
   - Summary of changes
   - Related issues (use `Fixes #123` to auto-close)
   - Testing performed

### PR Requirements

- All CI checks must pass
- Code must be formatted and lint-free
- Tests must pass (including any new tests for new functionality)
- Commits must follow Conventional Commits format
- Changes should be focused and atomic

### Review Process

- A maintainer will review your PR
- Address feedback by pushing additional commits
- Once approved, a maintainer will merge the PR

## Getting Help

- **Questions**: Open a [GitHub Discussion](https://github.com/meigma/blob-argo-cmp/discussions)
- **Bugs**: Open a [GitHub Issue](https://github.com/meigma/blob-argo-cmp/issues)
- **Blob library**: See the [Blob repository](https://github.com/meigma/blob)

## License

By contributing, you agree that your contributions will be licensed under the [Apache License 2.0](LICENSE-APACHE) or [MIT License](LICENSE-MIT), at the user's option.
