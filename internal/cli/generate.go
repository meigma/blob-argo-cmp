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
	"github.com/meigma/blob-argo-cmp/internal/config"
	"github.com/meigma/blob-argo-cmp/internal/extract"
	"github.com/spf13/cobra"
)

// Exit codes as specified in the plan.
const (
	ExitSuccess           = 0
	ExitVerificationError = 1
	ExitConfigError       = 2
	ExitNetworkError      = 3
	ExitArchiveError      = 4
)

var policyFile string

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
}

func runGenerate(cmd *cobra.Command, _ []string) error {
	// Set up context with cancellation on signals
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Parse environment parameters
	params := config.ParseParams()
	if params.BlobRef == "" {
		fmt.Fprintln(os.Stderr, "error: PARAM_BLOB_REF is required")
		os.Exit(ExitConfigError)
	}

	// Load central configuration
	cfg, err := config.Load(policyFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: load config: %v\n", err)
		os.Exit(ExitConfigError)
	}

	// Parse inline policy if provided
	inlinePolicy, err := config.ParseInlinePolicy(params.Policy)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(ExitConfigError)
	}

	// Resolve which policy to use
	policySpec, err := cfg.ResolvePolicy(params.BlobRef, inlinePolicy)
	if err != nil {
		exitCode := ExitConfigError
		if errors.Is(err, config.ErrVerificationRequired) {
			exitCode = ExitVerificationError
		}
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(exitCode)
	}

	// Build verification policy
	verificationPolicy, err := config.BuildPolicy(policySpec)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: build policy: %v\n", err)
		os.Exit(ExitConfigError)
	}

	// Build client options
	clientOpts := []blob.Option{
		blob.WithDockerConfig(),
	}

	// Add cache options if configured
	cacheOpts, err := cfg.CacheOptions()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(ExitConfigError)
	}
	clientOpts = append(clientOpts, cacheOpts...)

	if verificationPolicy != nil {
		clientOpts = append(clientOpts, blob.WithPolicy(verificationPolicy))
	}

	// Create client
	client, err := blob.NewClient(clientOpts...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: create client: %v\n", err)
		os.Exit(ExitConfigError)
	}

	// Pull archive (verification happens here)
	archive, err := client.Pull(ctx, params.BlobRef)
	if err != nil {
		exitCode := categorizeError(err)
		fmt.Fprintf(os.Stderr, "error: pull archive: %v\n", err)
		os.Exit(exitCode)
	}

	// Determine patterns to use
	patterns := cfg.EffectivePatterns(params.Patterns)

	// Extract and output manifests
	if err := extract.ExtractManifests(archive, patterns, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "error: extract manifests: %v\n", err)
		os.Exit(ExitArchiveError)
	}

	return nil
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
