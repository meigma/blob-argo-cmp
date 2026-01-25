package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/meigma/blob"
	"github.com/spf13/cobra"

	"github.com/meigma/blob-argo-cmp/internal/config"
	"github.com/meigma/blob-argo-cmp/internal/extract"
)

// Exit codes as specified in the plan.
const (
	ExitSuccess           = 0
	ExitVerificationError = 1
	ExitConfigError       = 2
	ExitNetworkError      = 3
	ExitArchiveError      = 4
)

var (
	policyFile string
	verbose    bool
)

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate Kubernetes manifests from a verified blob archive",
	Long: `Generate extracts Kubernetes manifests from a blob archive after
verifying it against the configured policy. The manifests are output
to stdout in YAML format for Argo CD to consume.

This command is intended to be invoked by argocd-cmp-server.`,
	RunE: runGenerate,
}

func init() {
	generateCmd.Flags().StringVar(&policyFile, "policy-file", "/etc/blob-cmp/policy.yaml",
		"Path to policy configuration file")
	generateCmd.Flags().BoolVarP(&verbose, "verbose", "v", false,
		"Enable verbose output showing verification details")
}

func logVerbose(format string, args ...any) {
	if verbose {
		fmt.Fprintf(os.Stderr, "[blob-cmp] "+format+"\n", args...)
	}
}

func runGenerate(_ *cobra.Command, _ []string) error {
	exitCode := runWithContext()
	if exitCode != ExitSuccess {
		os.Exit(exitCode)
	}
	return nil
}

func runWithContext() int {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	return doGenerate(ctx)
}

func doGenerate(ctx context.Context) int {
	params := config.ParseParams()
	if params.BlobRef == "" {
		fmt.Fprintln(os.Stderr, "error: PARAM_BLOB_REF is required")
		return ExitConfigError
	}

	logVerbose("processing blob ref: %s", params.BlobRef)

	cfg, err := config.Load(policyFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: load config: %v\n", err)
		return ExitConfigError
	}

	logVerbose("loaded policy config from: %s", policyFile)

	inlinePolicy, err := config.ParseInlinePolicy(params.Policy)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return ExitConfigError
	}

	if inlinePolicy != nil {
		logVerbose("parsed inline policy: type=%s", inlinePolicy.Type)
	}

	policySpec, err := cfg.ResolvePolicy(params.BlobRef, inlinePolicy)
	if err != nil {
		if errors.Is(err, config.ErrVerificationRequired) {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return ExitVerificationError
		}
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return ExitConfigError
	}

	if policySpec != nil {
		logVerbose("resolved policy: type=%s", policySpec.Type)
		logPolicyDetails(policySpec, "  ")
	} else {
		logVerbose("no verification policy configured")
	}

	verificationPolicy, err := config.BuildPolicy(policySpec)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: build policy: %v\n", err)
		return ExitConfigError
	}

	clientOpts := []blob.Option{
		blob.WithDockerConfig(),
	}

	cacheOpts, err := cfg.CacheOptions()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return ExitConfigError
	}
	clientOpts = append(clientOpts, cacheOpts...)

	if verificationPolicy != nil {
		clientOpts = append(clientOpts, blob.WithPolicy(verificationPolicy))
		logVerbose("verification policy enabled")
	}

	client, err := blob.NewClient(clientOpts...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: create client: %v\n", err)
		return ExitConfigError
	}

	logVerbose("pulling and verifying archive...")
	archive, err := client.Pull(ctx, params.BlobRef)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: pull archive: %v\n", err)
		return categorizeError(err)
	}

	logVerbose("verification successful - archive pulled and verified")

	patterns := cfg.EffectivePatterns(params.Patterns)
	logVerbose("extracting manifests with patterns: %v", patterns)

	if err := extract.Manifests(archive, patterns, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "error: extract manifests: %v\n", err)
		return ExitArchiveError
	}

	logVerbose("manifest extraction complete")

	return ExitSuccess
}

func logPolicyDetails(spec *config.PolicySpec, indent string) {
	if !verbose || spec == nil {
		return
	}
	switch spec.Type {
	case "sigstore":
		if spec.Sigstore != nil {
			logVerbose("%ssigstore issuer: %s", indent, spec.Sigstore.Issuer)
			logVerbose("%ssigstore subject: %s", indent, spec.Sigstore.Subject)
		}
	case "slsa":
		if spec.SLSA != nil {
			logVerbose("%sslsa repository: %s", indent, spec.SLSA.Repository)
			if len(spec.SLSA.Branches) > 0 {
				logVerbose("%sslsa branches: %v", indent, spec.SLSA.Branches)
			}
		}
	case "all", "any":
		logVerbose("%scombined policy (%s) with %d sub-policies:", indent, spec.Type, len(spec.Policies))
		for i, sub := range spec.Policies {
			logVerbose("%s  [%d] type=%s", indent, i, sub.Type)
			logPolicyDetails(&sub, indent+"    ")
		}
	}
}

// categorizeError determines the appropriate exit code for an error.
func categorizeError(err error) int {
	errStr := strings.ToLower(err.Error())

	// Check for policy violations
	if containsAny(errStr, "policy", "verification", "signature", "provenance", "attestation") {
		return ExitVerificationError
	}

	// Check for network errors (case-insensitive via ToLower above)
	if containsAny(errStr, "connection", "timeout", "refused", "network", "dial", "resolve",
		"deadline", "context", "i/o timeout", "eof", "no route", "unreachable", "reset",
		"tls", "certificate", "handshake", "dns") {
		return ExitNetworkError
	}

	// Check for archive format errors
	if containsAny(errStr, "invalid", "corrupt", "format", "parse", "unexpected") {
		return ExitArchiveError
	}

	// Default to verification error for unknown errors
	return ExitVerificationError
}

func containsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
