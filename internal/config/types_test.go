package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestPolicyConfigUnmarshal(t *testing.T) {
	input := `
apiVersion: blob-cmp.meigma.io/v1alpha1
kind: PolicyConfig
allowInlinePolicy: false
defaults:
  requireVerification: true
  patterns:
    - "*.yaml"
    - "*.yml"
policies:
  default:
    type: sigstore
    sigstore:
      issuer: "https://token.actions.githubusercontent.com"
      subject: "https://github.com/myorg/repo/.github/workflows/release.yaml@refs/heads/main"
  repositories:
    - match: "ghcr.io/myorg/*"
      policy:
        type: slsa
        slsa:
          repository: "myorg/repo"
          branches:
            - main
`

	var cfg PolicyConfig
	err := yaml.Unmarshal([]byte(input), &cfg)
	require.NoError(t, err)

	assert.Equal(t, "blob-cmp.meigma.io/v1alpha1", cfg.APIVersion)
	assert.Equal(t, "PolicyConfig", cfg.Kind)
	assert.False(t, cfg.AllowInlinePolicy)
	assert.True(t, cfg.Defaults.RequireVerification)
	assert.Equal(t, []string{"*.yaml", "*.yml"}, cfg.Defaults.Patterns)

	require.NotNil(t, cfg.Policies.Default)
	assert.Equal(t, "sigstore", cfg.Policies.Default.Type)
	require.NotNil(t, cfg.Policies.Default.Sigstore)
	assert.Equal(t, "https://token.actions.githubusercontent.com", cfg.Policies.Default.Sigstore.Issuer)

	require.Len(t, cfg.Policies.Repositories, 1)
	assert.Equal(t, "ghcr.io/myorg/*", cfg.Policies.Repositories[0].Match)
	assert.Equal(t, "slsa", cfg.Policies.Repositories[0].Policy.Type)
	require.NotNil(t, cfg.Policies.Repositories[0].Policy.SLSA)
	assert.Equal(t, "myorg/repo", cfg.Policies.Repositories[0].Policy.SLSA.Repository)
	assert.Equal(t, []string{"main"}, cfg.Policies.Repositories[0].Policy.SLSA.Branches)
}

func TestPolicySpecCombined(t *testing.T) {
	input := `
type: all
policies:
  - type: sigstore
    sigstore:
      issuer: "https://token.actions.githubusercontent.com"
      subject: "https://github.com/org/repo/.github/workflows/build.yaml@refs/heads/main"
  - type: slsa
    slsa:
      repository: "org/repo"
      tags:
        - "v*"
`

	var spec PolicySpec
	err := yaml.Unmarshal([]byte(input), &spec)
	require.NoError(t, err)

	assert.Equal(t, "all", spec.Type)
	require.Len(t, spec.Policies, 2)
	assert.Equal(t, "sigstore", spec.Policies[0].Type)
	assert.Equal(t, "slsa", spec.Policies[1].Type)
	assert.Equal(t, []string{"v*"}, spec.Policies[1].SLSA.Tags)
}
