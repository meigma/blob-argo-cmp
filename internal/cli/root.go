// Package cli provides the command-line interface for the blob CMP.
package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Version is set at build time.
var Version = "dev"

// Execute runs the CLI.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:     "blob-cmp",
	Short:   "Blob CMP - Argo CD Config Management Plugin for verified blob archives",
	Version: Version,
}

func init() {
	rootCmd.AddCommand(generateCmd)
}
