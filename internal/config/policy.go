package config

import (
	"errors"
	"fmt"

	"github.com/meigma/blob/policy"
	"github.com/meigma/blob/policy/sigstore"
	"github.com/meigma/blob/policy/slsa"
	"github.com/meigma/blob/registry"
)

// BuildPolicy creates a registry.Policy from a PolicySpec.
// Returns nil policy (not an error) if the spec is nil or type is "none".
func BuildPolicy(spec *PolicySpec) (registry.Policy, error) {
	if spec == nil {
		return nil, nil //nolint:nilnil // nil policy means no verification
	}

	switch spec.Type {
	case "sigstore":
		return buildSigstorePolicy(spec.Sigstore)
	case "slsa":
		return buildSLSAPolicy(spec.SLSA)
	case "all":
		return buildAllPolicy(spec.Policies)
	case "any":
		return buildAnyPolicy(spec.Policies)
	case "none":
		return nil, nil //nolint:nilnil // nil policy means skip verification
	default:
		return nil, fmt.Errorf("unknown policy type: %s", spec.Type)
	}
}

func buildSigstorePolicy(spec *SigstoreSpec) (registry.Policy, error) {
	if spec == nil {
		return nil, errors.New("sigstore spec is required")
	}

	return sigstore.NewPolicy(
		sigstore.WithIdentity(spec.Issuer, spec.Subject),
	)
}

func buildSLSAPolicy(spec *SLSASpec) (registry.Policy, error) {
	if spec == nil {
		return nil, errors.New("slsa spec is required")
	}

	var opts []any
	if len(spec.Branches) > 0 {
		opts = append(opts, slsa.WithWorkflowBranches(spec.Branches...))
	}
	if len(spec.Tags) > 0 {
		opts = append(opts, slsa.WithWorkflowTags(spec.Tags...))
	}

	return slsa.GitHubActionsWorkflow(spec.Repository, opts...)
}

func buildAllPolicy(specs []PolicySpec) (registry.Policy, error) {
	policies := make([]registry.Policy, 0, len(specs))
	for i, spec := range specs {
		p, err := BuildPolicy(&spec)
		if err != nil {
			return nil, fmt.Errorf("sub-policy %d: %w", i, err)
		}
		if p != nil {
			policies = append(policies, p)
		}
	}

	if len(policies) == 0 {
		return nil, nil //nolint:nilnil // empty policy list means no verification
	}

	return policy.RequireAll(policies...), nil
}

func buildAnyPolicy(specs []PolicySpec) (registry.Policy, error) {
	policies := make([]registry.Policy, 0, len(specs))
	for i, spec := range specs {
		p, err := BuildPolicy(&spec)
		if err != nil {
			return nil, fmt.Errorf("sub-policy %d: %w", i, err)
		}
		if p != nil {
			policies = append(policies, p)
		}
	}

	if len(policies) == 0 {
		return nil, nil //nolint:nilnil // empty policy list means no verification
	}

	return policy.RequireAny(policies...), nil
}
