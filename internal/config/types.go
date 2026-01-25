// Package config provides configuration types and parsing for the blob CMP.
package config

// PolicyConfig is the top-level configuration for the CMP.
type PolicyConfig struct {
	APIVersion        string       `yaml:"apiVersion"`
	Kind              string       `yaml:"kind"`
	AllowInlinePolicy bool         `yaml:"allowInlinePolicy"`
	Defaults          Defaults     `yaml:"defaults"`
	Policies          PolicyRules  `yaml:"policies"`
	Cache             *CacheConfig `yaml:"cache,omitempty"`
}

// Defaults contains default settings for all policies.
type Defaults struct {
	RequireVerification bool     `yaml:"requireVerification"`
	Patterns            []string `yaml:"patterns"`
}

// PolicyRules contains policy matching rules.
type PolicyRules struct {
	Default      *PolicySpec      `yaml:"default"`
	Repositories []RepositoryRule `yaml:"repositories"`
}

// RepositoryRule matches blob references to policies.
type RepositoryRule struct {
	Match  string     `yaml:"match"`
	Policy PolicySpec `yaml:"policy"`
}

// PolicySpec defines a verification policy.
type PolicySpec struct {
	Type     string        `yaml:"type"`
	Sigstore *SigstoreSpec `yaml:"sigstore,omitempty"`
	SLSA     *SLSASpec     `yaml:"slsa,omitempty"`
	Policies []PolicySpec  `yaml:"policies,omitempty"`
}

// SigstoreSpec configures Sigstore keyless signature verification.
type SigstoreSpec struct {
	Issuer  string `yaml:"issuer"`
	Subject string `yaml:"subject"`
}

// SLSASpec configures SLSA provenance verification.
type SLSASpec struct {
	Repository string   `yaml:"repository"`
	Branches   []string `yaml:"branches,omitempty"`
	Tags       []string `yaml:"tags,omitempty"`
}

// CacheConfig configures blob caching behavior.
type CacheConfig struct {
	// Enabled enables caching. Default: false.
	Enabled bool `yaml:"enabled"`
	// Directory is the base directory for all caches.
	// Required when Enabled is true.
	Directory string `yaml:"directory"`
	// RefTTL is the TTL for reference cache entries.
	// Default: 5m. Format: Go duration string (e.g., "5m", "1h").
	RefTTL string `yaml:"refTTL,omitempty"`
}
