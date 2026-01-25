// Package extract provides manifest extraction from blob archives.
package extract

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/meigma/blob"
	"gopkg.in/yaml.v3"
)

// Manifests extracts and outputs Kubernetes manifests from a blob archive.
// Manifests are written to w in YAML format with "---" separators.
// Only files matching the given patterns are included.
func Manifests(archive *blob.Archive, patterns []string, w io.Writer) error {
	if err := ValidatePatterns(patterns); err != nil {
		return err
	}

	paths := collectMatchingPaths(archive, patterns)
	if len(paths) == 0 {
		return errors.New("no manifest files found matching patterns")
	}

	for i, path := range paths {
		if err := writeManifest(archive, path, w, i > 0); err != nil {
			return err
		}
	}

	return nil
}

// collectMatchingPaths returns sorted paths matching the patterns.
func collectMatchingPaths(archive *blob.Archive, patterns []string) []string {
	var paths []string
	for entry := range archive.Entries() {
		path := entry.Path()
		if MatchesPatterns(path, patterns) {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	return paths
}

// writeManifest reads, normalizes, and writes a single manifest.
func writeManifest(archive *blob.Archive, path string, w io.Writer, writeSeparator bool) error {
	content, err := archive.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read file %s: %w", path, err)
	}

	normalized, err := normalizeManifest(content, path)
	if err != nil {
		return fmt.Errorf("invalid manifest %s: %w", path, err)
	}

	if writeSeparator {
		if _, err := io.WriteString(w, "---\n"); err != nil {
			return fmt.Errorf("write separator: %w", err)
		}
	}

	if _, err := w.Write(normalized); err != nil {
		return fmt.Errorf("write manifest %s: %w", path, err)
	}

	if len(normalized) > 0 && normalized[len(normalized)-1] != '\n' {
		if _, err := io.WriteString(w, "\n"); err != nil {
			return fmt.Errorf("write newline: %w", err)
		}
	}

	return nil
}

// normalizeManifest validates and normalizes manifest content.
// JSON manifests are converted to YAML for consistent output.
func normalizeManifest(content []byte, path string) ([]byte, error) {
	ext := strings.ToLower(path[strings.LastIndex(path, ".")+1:])

	switch ext {
	case "json":
		return jsonToYAML(content)
	case "yaml", "yml":
		return validateYAML(content)
	default:
		return nil, fmt.Errorf("unsupported file type: %s", ext)
	}
}

// validateYAML checks that content is valid YAML.
// It also handles multi-document YAML files.
func validateYAML(content []byte) ([]byte, error) {
	decoder := yaml.NewDecoder(strings.NewReader(string(content)))

	var docs []any
	for {
		var doc any
		if err := decoder.Decode(&doc); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("invalid YAML: %w", err)
		}
		docs = append(docs, doc)
	}

	if len(docs) == 0 {
		return nil, errors.New("empty YAML document")
	}

	// Re-encode for consistent formatting
	var buf strings.Builder
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)

	for _, doc := range docs {
		if doc == nil {
			continue
		}
		if err := encoder.Encode(doc); err != nil {
			return nil, fmt.Errorf("encode YAML: %w", err)
		}
	}

	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("close encoder: %w", err)
	}

	return []byte(buf.String()), nil
}

// jsonToYAML converts JSON content to YAML.
func jsonToYAML(content []byte) ([]byte, error) {
	var doc any
	if err := json.Unmarshal(content, &doc); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	var buf strings.Builder
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)

	if err := encoder.Encode(doc); err != nil {
		return nil, fmt.Errorf("encode YAML: %w", err)
	}

	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("close encoder: %w", err)
	}

	return []byte(buf.String()), nil
}
