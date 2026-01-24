# Blob Argo CMP

An Argo CD Config Management Plugin (CMP) for verified manifest delivery from OCI blob archives.

## Overview

Blob CMP integrates with the [Meigma Blob](https://github.com/meigma/blob) system to provide cryptographically verified manifest delivery to Argo CD. The plugin verifies blob archives against configurable policies (Sigstore signatures and/or SLSA provenance) before extracting Kubernetes manifests.

## Features

- **Sigstore verification**: Verify keyless signatures from GitHub Actions and other OIDC providers
- **SLSA provenance**: Validate SLSA build provenance attestations
- **Flexible policy configuration**: Per-application inline policies or centralized policy management
- **Combined verification**: Require multiple verification types (e.g., both Sigstore AND SLSA)

## Installation

### 1. Deploy the ConfigMaps

```bash
kubectl apply -f deploy/configmap.yaml
kubectl apply -f deploy/policy-configmap.yaml
```

### 2. Patch argocd-repo-server

```bash
kubectl patch deployment argocd-repo-server -n argocd --patch-file deploy/patch-repo-server.yaml
```

Or add the sidecar container manually to your argocd-repo-server deployment.

## Usage

**Note:** The plugin is named `blob-cmp` with version `v1.0`. When referencing it in Applications, use the combined name `blob-cmp-v1.0`.

### Basic Application (Inline Policy)

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: my-app
spec:
  source:
    repoURL: https://github.com/placeholder/repo
    path: .
    plugin:
      name: blob-cmp-v1.0
      parameters:
        - name: blob-ref
          string: "ghcr.io/myorg/manifests:v1.2.3"
        - name: policy
          string: |
            type: sigstore
            sigstore:
              issuer: "https://token.actions.githubusercontent.com"
              subject: "https://github.com/myorg/repo/.github/workflows/release.yaml@refs/heads/main"
  destination:
    server: https://kubernetes.default.svc
    namespace: my-app
```

### Policy Types

#### Sigstore

Verify keyless signatures:

```yaml
type: sigstore
sigstore:
  issuer: "https://token.actions.githubusercontent.com"
  subject: "https://github.com/myorg/repo/.github/workflows/release.yaml@refs/heads/main"
```

#### SLSA

Verify SLSA provenance:

```yaml
type: slsa
slsa:
  repository: "myorg/repo"
  branches: ["main"]
  tags: ["v*"]
```

#### Combined (All)

Require both Sigstore AND SLSA:

```yaml
type: all
policies:
  - type: sigstore
    sigstore:
      issuer: "https://token.actions.githubusercontent.com"
      subject: "https://github.com/myorg/repo/.github/workflows/release.yaml@refs/heads/main"
  - type: slsa
    slsa:
      repository: "myorg/repo"
      branches: ["main"]
```

#### Combined (Any)

Require Sigstore OR SLSA:

```yaml
type: any
policies:
  - type: sigstore
    sigstore:
      issuer: "https://issuer1"
      subject: "https://subject1"
  - type: sigstore
    sigstore:
      issuer: "https://issuer2"
      subject: "https://subject2"
```

#### None

Skip verification (for internal registries):

```yaml
type: none
```

### Central Policy Configuration

For environments where inline policies are not desired, configure policies centrally in `/etc/blob-cmp/policy.yaml`:

```yaml
apiVersion: blob-cmp.meigma.io/v1alpha1
kind: PolicyConfig

# Set to false to reject inline policies
allowInlinePolicy: true

defaults:
  requireVerification: true
  patterns: ["*.yaml", "*.yml", "*.json"]

policies:
  default:
    type: sigstore
    sigstore:
      issuer: "https://token.actions.githubusercontent.com"
      subject: "https://github.com/myorg/configs/.github/workflows/*"

  repositories:
    - match: "ghcr.io/myorg/prod-*"
      policy:
        type: all
        policies:
          - type: sigstore
            sigstore:
              issuer: "https://token.actions.githubusercontent.com"
              subject: "https://github.com/myorg/prod-configs/.github/workflows/release.yaml@refs/heads/main"
          - type: slsa
            slsa:
              repository: "myorg/prod-configs"
              branches: ["main"]

    - match: "internal.registry.io/*"
      policy:
        type: none
```

### Using Central Config (No Inline Policy)

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Application
spec:
  source:
    plugin:
      name: blob-cmp-v1.0
      parameters:
        - name: blob-ref
          string: "ghcr.io/myorg/manifests:v1.2.3"
        # No policy parameter - uses central config lookup
```

## Parameters

| Parameter | Required | Description |
|-----------|----------|-------------|
| `blob-ref` | Yes | OCI reference to blob archive (e.g., `ghcr.io/org/repo:tag`) |
| `policy` | No | Inline policy YAML. Overrides central config if set. |
| `patterns` | No | Glob patterns for manifest files (default: `*.yaml`, `*.yml`, `*.json`) |

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Verification failed (policy violation) |
| 2 | Configuration error |
| 3 | Network/registry error |
| 4 | Invalid archive format |

## Building

```bash
# Build binary
make build

# Run tests
make test

# Build Docker image
make docker VERSION=v1.0.0
```

## License

Licensed under either of Apache License, Version 2.0 or MIT license at your option.
