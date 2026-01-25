package config

import (
	"os"
	"sort"
	"strconv"
	"strings"
)

// Params holds parsed Argo CD CMP parameters.
type Params struct {
	BlobRef  string
	Policy   string
	Patterns []string
}

// ParseParams parses Argo CD CMP parameters from environment variables.
// Parameters are exposed as PARAM_<NAME> with names uppercased and hyphens
// replaced with underscores.
func ParseParams() Params {
	return Params{
		BlobRef:  os.Getenv("PARAM_BLOB_REF"),
		Policy:   os.Getenv("PARAM_POLICY"),
		Patterns: parseArrayParam("PARAM_PATTERNS"),
	}
}

// parseArrayParam parses an array parameter from environment variables.
// Array parameters are exposed as PARAM_<NAME>_0, PARAM_<NAME>_1, etc.
func parseArrayParam(prefix string) []string {
	var results []string //nolint:prealloc // size unknown until we scan env
	indexed := make(map[int]string)
	maxIdx := -1

	for _, env := range os.Environ() {
		if !strings.HasPrefix(env, prefix+"_") {
			continue
		}

		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}

		suffix := strings.TrimPrefix(parts[0], prefix+"_")
		idx, err := strconv.Atoi(suffix)
		if err != nil {
			continue
		}

		indexed[idx] = parts[1]
		if idx > maxIdx {
			maxIdx = idx
		}
	}

	if len(indexed) == 0 {
		return nil
	}

	// Build sorted list of indices
	indices := make([]int, 0, len(indexed))
	for idx := range indexed {
		indices = append(indices, idx)
	}
	sort.Ints(indices)

	// Collect values in order
	for _, idx := range indices {
		results = append(results, indexed[idx])
	}

	return results
}
