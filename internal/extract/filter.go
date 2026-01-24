package extract

import (
	"fmt"
	"path/filepath"
	"strings"
)

// ValidatePatterns checks that all patterns are valid glob patterns.
// Returns an error for the first invalid pattern found.
func ValidatePatterns(patterns []string) error {
	for _, pattern := range patterns {
		if _, err := filepath.Match(pattern, ""); err != nil {
			return fmt.Errorf("invalid glob pattern %q: %w", pattern, err)
		}
	}
	return nil
}

// MatchesPatterns returns true if the path matches any of the patterns.
// Patterns are matched against the base name of the path using filepath.Match.
// Callers should validate patterns with ValidatePatterns before calling this.
func MatchesPatterns(path string, patterns []string) bool {
	base := filepath.Base(path)

	for _, pattern := range patterns {
		matched, err := filepath.Match(pattern, base)
		if err != nil {
			// Pattern validation should catch this, but handle gracefully
			continue
		}
		if matched {
			return true
		}
	}

	return false
}

// IsManifestFile checks if a file looks like a Kubernetes manifest based on extension.
func IsManifestFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".yaml" || ext == ".yml" || ext == ".json"
}
