package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// ErrVerificationRequired is returned when verification is required but no policy is configured.
var ErrVerificationRequired = errors.New("verification required but no policy configured")

// DefaultPatterns are the file patterns used when none are configured.
var DefaultPatterns = []string{"*.yaml", "*.yml", "*.json"}

// Load reads and parses a policy configuration file.
func Load(path string) (*PolicyConfig, error) {
	data, err := os.ReadFile(path) //nolint:gosec // Path is from CLI flag, not user input
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return defaultConfig(), nil
		}
		return nil, fmt.Errorf("read config file: %w", err)
	}

	return Parse(data)
}

// Parse parses policy configuration from YAML bytes.
func Parse(data []byte) (*PolicyConfig, error) {
	cfg := defaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if err := validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// ParseInlinePolicy parses an inline policy from YAML.
// Returns nil policy (not an error) when data is empty, indicating no inline policy.
func ParseInlinePolicy(data string) (*PolicySpec, error) {
	if data == "" {
		return nil, nil //nolint:nilnil // nil policy means no inline policy specified
	}

	var spec PolicySpec
	if err := yaml.Unmarshal([]byte(data), &spec); err != nil {
		return nil, fmt.Errorf("parse inline policy: %w", err)
	}

	if err := validatePolicy(&spec); err != nil {
		return nil, fmt.Errorf("invalid inline policy: %w", err)
	}

	return &spec, nil
}

// ResolvePolicy determines which policy to apply for a blob reference.
// Returns ErrVerificationRequired if requireVerification is true but no policy is found.
func (c *PolicyConfig) ResolvePolicy(blobRef string, inlinePolicy *PolicySpec) (*PolicySpec, error) {
	if inlinePolicy != nil {
		if !c.AllowInlinePolicy {
			return nil, errors.New("inline policies are disabled by central configuration")
		}
		return inlinePolicy, nil
	}

	// Match against repository rules
	for _, rule := range c.Policies.Repositories {
		matched, err := filepath.Match(rule.Match, blobRef)
		if err != nil {
			// Invalid patterns are caught at validation time, but handle gracefully
			continue
		}
		if matched {
			return &rule.Policy, nil
		}
	}

	// Fall back to default policy
	if c.Policies.Default != nil {
		return c.Policies.Default, nil
	}

	// No policy found - check if verification is required
	if c.Defaults.RequireVerification {
		return nil, fmt.Errorf("%w: no matching policy for %q", ErrVerificationRequired, blobRef)
	}

	return nil, nil //nolint:nilnil // nil policy means verification not required
}

// EffectivePatterns returns the patterns to use for manifest extraction.
func (c *PolicyConfig) EffectivePatterns(paramPatterns []string) []string {
	if len(paramPatterns) > 0 {
		return paramPatterns
	}
	if len(c.Defaults.Patterns) > 0 {
		return c.Defaults.Patterns
	}
	return DefaultPatterns
}

func defaultConfig() *PolicyConfig {
	return &PolicyConfig{
		APIVersion:        "blob-cmp.meigma.io/v1alpha1",
		Kind:              "PolicyConfig",
		AllowInlinePolicy: true,
		Defaults: Defaults{
			RequireVerification: true,
			Patterns:            DefaultPatterns,
		},
	}
}

func validate(cfg *PolicyConfig) error {
	for i, rule := range cfg.Policies.Repositories {
		if rule.Match == "" {
			return fmt.Errorf("repository rule %d: match pattern is required", i)
		}
		// Validate glob pattern syntax
		if _, err := filepath.Match(rule.Match, ""); err != nil {
			return fmt.Errorf("repository rule %d: invalid glob pattern %q: %w", i, rule.Match, err)
		}
		if err := validatePolicy(&rule.Policy); err != nil {
			return fmt.Errorf("repository rule %d: %w", i, err)
		}
	}

	if cfg.Policies.Default != nil {
		if err := validatePolicy(cfg.Policies.Default); err != nil {
			return fmt.Errorf("default policy: %w", err)
		}
	}

	return validateCache(cfg.Cache)
}

func validatePolicy(p *PolicySpec) error {
	if p == nil {
		return nil
	}

	switch p.Type {
	case "sigstore":
		if p.Sigstore == nil {
			return errors.New("sigstore policy requires sigstore configuration")
		}
		if p.Sigstore.Issuer == "" || p.Sigstore.Subject == "" {
			return errors.New("sigstore policy requires issuer and subject")
		}
	case "slsa":
		if p.SLSA == nil {
			return errors.New("slsa policy requires slsa configuration")
		}
		if p.SLSA.Repository == "" {
			return errors.New("slsa policy requires repository")
		}
	case "all", "any":
		if len(p.Policies) == 0 {
			return fmt.Errorf("%s policy requires at least one sub-policy", p.Type)
		}
		for i, sub := range p.Policies {
			if err := validatePolicy(&sub); err != nil {
				return fmt.Errorf("sub-policy %d: %w", i, err)
			}
		}
	case "none":
		// No validation needed
	case "":
		return errors.New("policy type is required")
	default:
		return fmt.Errorf("unknown policy type: %s", p.Type)
	}

	return nil
}
