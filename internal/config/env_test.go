package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseParams(t *testing.T) {
	// Clean environment
	os.Unsetenv("PARAM_BLOB_REF")
	os.Unsetenv("PARAM_POLICY")
	os.Unsetenv("PARAM_PATTERNS_0")
	os.Unsetenv("PARAM_PATTERNS_1")
	os.Unsetenv("PARAM_PATTERNS_2")

	t.Run("all empty", func(t *testing.T) {
		params := ParseParams()
		assert.Empty(t, params.BlobRef)
		assert.Empty(t, params.Policy)
		assert.Nil(t, params.Patterns)
	})

	t.Run("with values", func(t *testing.T) {
		os.Setenv("PARAM_BLOB_REF", "ghcr.io/org/repo:v1.0.0")
		os.Setenv("PARAM_POLICY", "type: none")
		defer func() {
			os.Unsetenv("PARAM_BLOB_REF")
			os.Unsetenv("PARAM_POLICY")
		}()

		params := ParseParams()
		assert.Equal(t, "ghcr.io/org/repo:v1.0.0", params.BlobRef)
		assert.Equal(t, "type: none", params.Policy)
	})

	t.Run("with array patterns", func(t *testing.T) {
		os.Setenv("PARAM_PATTERNS_0", "*.yaml")
		os.Setenv("PARAM_PATTERNS_1", "*.yml")
		os.Setenv("PARAM_PATTERNS_2", "*.json")
		defer func() {
			os.Unsetenv("PARAM_PATTERNS_0")
			os.Unsetenv("PARAM_PATTERNS_1")
			os.Unsetenv("PARAM_PATTERNS_2")
		}()

		params := ParseParams()
		assert.Equal(t, []string{"*.yaml", "*.yml", "*.json"}, params.Patterns)
	})

	t.Run("sparse array", func(t *testing.T) {
		os.Setenv("PARAM_PATTERNS_0", "first")
		os.Setenv("PARAM_PATTERNS_5", "sixth")
		os.Setenv("PARAM_PATTERNS_2", "third")
		defer func() {
			os.Unsetenv("PARAM_PATTERNS_0")
			os.Unsetenv("PARAM_PATTERNS_2")
			os.Unsetenv("PARAM_PATTERNS_5")
		}()

		params := ParseParams()
		assert.Equal(t, []string{"first", "third", "sixth"}, params.Patterns)
	})
}
