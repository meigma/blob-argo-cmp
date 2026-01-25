package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name: "valid sigstore policy",
			input: `
apiVersion: blob-cmp.meigma.io/v1alpha1
kind: PolicyConfig
policies:
  default:
    type: sigstore
    sigstore:
      issuer: "https://token.actions.githubusercontent.com"
      subject: "https://github.com/org/repo/.github/workflows/build.yaml"
`,
		},
		{
			name: "valid slsa policy",
			input: `
apiVersion: blob-cmp.meigma.io/v1alpha1
kind: PolicyConfig
policies:
  default:
    type: slsa
    slsa:
      repository: "org/repo"
      branches: ["main"]
`,
		},
		{
			name: "valid combined policy",
			input: `
policies:
  default:
    type: all
    policies:
      - type: sigstore
        sigstore:
          issuer: "https://issuer"
          subject: "https://subject"
      - type: slsa
        slsa:
          repository: "org/repo"
`,
		},
		{
			name: "valid none policy",
			input: `
policies:
  default:
    type: none
`,
		},
		{
			name: "missing policy type",
			input: `
policies:
  default:
    sigstore:
      issuer: "https://issuer"
`,
			wantErr: "policy type is required",
		},
		{
			name: "sigstore missing issuer",
			input: `
policies:
  default:
    type: sigstore
    sigstore:
      subject: "https://subject"
`,
			wantErr: "sigstore policy requires issuer and subject",
		},
		{
			name: "slsa missing repository",
			input: `
policies:
  default:
    type: slsa
    slsa:
      branches: ["main"]
`,
			wantErr: "slsa policy requires repository",
		},
		{
			name: "all without sub-policies",
			input: `
policies:
  default:
    type: all
    policies: []
`,
			wantErr: "all policy requires at least one sub-policy",
		},
		{
			name: "unknown policy type",
			input: `
policies:
  default:
    type: unknown
`,
			wantErr: "unknown policy type: unknown",
		},
		{
			name: "repository rule missing match",
			input: `
policies:
  repositories:
    - policy:
        type: none
`,
			wantErr: "match pattern is required",
		},
		{
			name: "invalid glob pattern",
			input: `
policies:
  repositories:
    - match: "[invalid"
      policy:
        type: none
`,
			wantErr: "invalid glob pattern",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Parse([]byte(tt.input))
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, cfg)
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	cfg, err := Load("/nonexistent/path/policy.yaml")
	require.NoError(t, err)
	require.NotNil(t, cfg)
	assert.True(t, cfg.AllowInlinePolicy)
	assert.Equal(t, DefaultPatterns, cfg.Defaults.Patterns)
}

func TestLoadValidFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "policy.yaml")

	content := `
apiVersion: blob-cmp.meigma.io/v1alpha1
kind: PolicyConfig
allowInlinePolicy: false
`
	err := os.WriteFile(path, []byte(content), 0o644)
	require.NoError(t, err)

	cfg, err := Load(path)
	require.NoError(t, err)
	assert.False(t, cfg.AllowInlinePolicy)
}

func TestParseInlinePolicy(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantNil bool
		wantErr string
	}{
		{
			name:    "empty string returns nil",
			input:   "",
			wantNil: true,
		},
		{
			name: "valid sigstore",
			input: `
type: sigstore
sigstore:
  issuer: "https://issuer"
  subject: "https://subject"
`,
		},
		{
			name: "valid none",
			input: `
type: none
`,
		},
		{
			name:    "invalid yaml",
			input:   "::invalid",
			wantErr: "parse inline policy",
		},
		{
			name: "invalid policy",
			input: `
type: sigstore
`,
			wantErr: "sigstore policy requires sigstore configuration",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec, err := ParseInlinePolicy(tt.input)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			if tt.wantNil {
				assert.Nil(t, spec)
			} else {
				assert.NotNil(t, spec)
			}
		})
	}
}

func TestResolvePolicy(t *testing.T) {
	cfg := &PolicyConfig{
		AllowInlinePolicy: true,
		Policies: PolicyRules{
			Default: &PolicySpec{Type: "none"},
			Repositories: []RepositoryRule{
				{
					Match: "ghcr.io/myorg/*",
					Policy: PolicySpec{
						Type: "sigstore",
						Sigstore: &SigstoreSpec{
							Issuer:  "https://issuer",
							Subject: "https://subject",
						},
					},
				},
			},
		},
	}

	t.Run("inline policy takes precedence", func(t *testing.T) {
		inline := &PolicySpec{Type: "slsa", SLSA: &SLSASpec{Repository: "foo/bar"}}
		resolved, err := cfg.ResolvePolicy("ghcr.io/myorg/app", inline)
		require.NoError(t, err)
		assert.Equal(t, "slsa", resolved.Type)
	})

	t.Run("matches repository pattern", func(t *testing.T) {
		resolved, err := cfg.ResolvePolicy("ghcr.io/myorg/app", nil)
		require.NoError(t, err)
		assert.Equal(t, "sigstore", resolved.Type)
	})

	t.Run("falls back to default", func(t *testing.T) {
		resolved, err := cfg.ResolvePolicy("docker.io/library/nginx", nil)
		require.NoError(t, err)
		assert.Equal(t, "none", resolved.Type)
	})

	t.Run("inline disabled", func(t *testing.T) {
		cfgNoInline := &PolicyConfig{AllowInlinePolicy: false}
		inline := &PolicySpec{Type: "none"}
		_, err := cfgNoInline.ResolvePolicy("ghcr.io/myorg/app", inline)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "inline policies are disabled")
	})

	t.Run("verification required with no policy", func(t *testing.T) {
		cfgNoDefault := &PolicyConfig{
			AllowInlinePolicy: true,
			Defaults:          Defaults{RequireVerification: true},
			Policies:          PolicyRules{}, // No default, no repositories
		}
		_, err := cfgNoDefault.ResolvePolicy("unmatched.io/foo/bar", nil)
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrVerificationRequired)
	})

	t.Run("verification not required with no policy", func(t *testing.T) {
		cfgOptional := &PolicyConfig{
			AllowInlinePolicy: true,
			Defaults:          Defaults{RequireVerification: false},
			Policies:          PolicyRules{}, // No default, no repositories
		}
		resolved, err := cfgOptional.ResolvePolicy("unmatched.io/foo/bar", nil)
		require.NoError(t, err)
		assert.Nil(t, resolved)
	})
}

func TestEffectivePatterns(t *testing.T) {
	tests := []struct {
		name          string
		cfgPatterns   []string
		paramPatterns []string
		want          []string
	}{
		{
			name:          "param patterns take precedence",
			cfgPatterns:   []string{"*.yaml"},
			paramPatterns: []string{"*.json"},
			want:          []string{"*.json"},
		},
		{
			name:        "falls back to config patterns",
			cfgPatterns: []string{"*.yaml", "*.yml"},
			want:        []string{"*.yaml", "*.yml"},
		},
		{
			name: "falls back to defaults",
			want: DefaultPatterns,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &PolicyConfig{
				Defaults: Defaults{Patterns: tt.cfgPatterns},
			}
			got := cfg.EffectivePatterns(tt.paramPatterns)
			assert.Equal(t, tt.want, got)
		})
	}
}
