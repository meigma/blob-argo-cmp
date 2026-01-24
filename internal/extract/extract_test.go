package extract

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateYAML(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name: "valid yaml",
			input: `
apiVersion: v1
kind: ConfigMap
metadata:
  name: test
`,
		},
		{
			name: "valid multi-document yaml",
			input: `
apiVersion: v1
kind: ConfigMap
metadata:
  name: config1
---
apiVersion: v1
kind: ConfigMap
metadata:
  name: config2
`,
		},
		{
			name:    "invalid yaml",
			input:   "foo: [bar",
			wantErr: "invalid YAML",
		},
		{
			name:    "empty document",
			input:   "",
			wantErr: "empty YAML document",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := validateYAML([]byte(tt.input))
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.NotEmpty(t, result)
		})
	}
}

func TestJSONToYAML(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantErr  string
		contains string
	}{
		{
			name:     "valid json",
			input:    `{"apiVersion": "v1", "kind": "ConfigMap"}`,
			contains: "apiVersion: v1",
		},
		{
			name:     "nested json",
			input:    `{"metadata": {"name": "test", "labels": {"app": "myapp"}}}`,
			contains: "name: test",
		},
		{
			name:    "invalid json",
			input:   `{invalid}`,
			wantErr: "invalid JSON",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := jsonToYAML([]byte(tt.input))
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Contains(t, string(result), tt.contains)
		})
	}
}

func TestNormalizeManifest(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		content string
		wantErr string
	}{
		{
			name:    "yaml file",
			path:    "deployment.yaml",
			content: "apiVersion: v1\nkind: Pod\n",
		},
		{
			name:    "yml file",
			path:    "service.yml",
			content: "apiVersion: v1\nkind: Service\n",
		},
		{
			name:    "json file",
			path:    "config.json",
			content: `{"apiVersion": "v1", "kind": "ConfigMap"}`,
		},
		{
			name:    "unsupported extension",
			path:    "README.md",
			content: "# Hello",
			wantErr: "unsupported file type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := normalizeManifest([]byte(tt.content), tt.path)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.NotEmpty(t, result)
			// Output should be valid YAML (re-parse to verify)
			_, err = validateYAML(result)
			require.NoError(t, err)
		})
	}
}

func TestValidateYAMLNullDocument(t *testing.T) {
	// YAML null documents should be skipped
	input := `
null
---
apiVersion: v1
kind: ConfigMap
---
`
	result, err := validateYAML([]byte(input))
	require.NoError(t, err)
	assert.Contains(t, string(result), "apiVersion: v1")
	// Should not contain literal "null"
	lines := strings.Split(strings.TrimSpace(string(result)), "\n")
	for _, line := range lines {
		assert.NotEqual(t, "null", strings.TrimSpace(line))
	}
}
