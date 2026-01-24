package extract

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMatchesPatterns(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		patterns []string
		want     bool
	}{
		{
			name:     "matches yaml",
			path:     "manifests/deployment.yaml",
			patterns: []string{"*.yaml", "*.yml"},
			want:     true,
		},
		{
			name:     "matches yml",
			path:     "config/service.yml",
			patterns: []string{"*.yaml", "*.yml"},
			want:     true,
		},
		{
			name:     "matches json",
			path:     "kustomization.json",
			patterns: []string{"*.json"},
			want:     true,
		},
		{
			name:     "no match",
			path:     "README.md",
			patterns: []string{"*.yaml", "*.yml", "*.json"},
			want:     false,
		},
		{
			name:     "empty patterns",
			path:     "deployment.yaml",
			patterns: []string{},
			want:     false,
		},
		{
			name:     "nested path",
			path:     "apps/frontend/base/deployment.yaml",
			patterns: []string{"*.yaml"},
			want:     true,
		},
		{
			name:     "case sensitive",
			path:     "Deployment.YAML",
			patterns: []string{"*.yaml"},
			want:     false,
		},
		{
			name:     "specific filename",
			path:     "kustomization.yaml",
			patterns: []string{"kustomization.yaml", "kustomization.yml"},
			want:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MatchesPatterns(tt.path, tt.patterns)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestIsManifestFile(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"deployment.yaml", true},
		{"service.yml", true},
		{"config.json", true},
		{"README.md", false},
		{"script.sh", false},
		{"Dockerfile", false},
		{"values.YAML", true},
		{"config.JSON", true},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := IsManifestFile(tt.path)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestValidatePatterns(t *testing.T) {
	tests := []struct {
		name     string
		patterns []string
		wantErr  string
	}{
		{
			name:     "valid patterns",
			patterns: []string{"*.yaml", "*.yml", "*.json"},
		},
		{
			name:     "empty patterns",
			patterns: []string{},
		},
		{
			name:     "specific filename pattern",
			patterns: []string{"kustomization.yaml"},
		},
		{
			name:     "invalid bracket pattern",
			patterns: []string{"[invalid"},
			wantErr:  "invalid glob pattern",
		},
		{
			name:     "mixed valid and invalid",
			patterns: []string{"*.yaml", "[bad", "*.json"},
			wantErr:  "invalid glob pattern",
		},
		{
			name:     "character class pattern",
			patterns: []string{"[a-z]*.yaml"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePatterns(tt.patterns)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
