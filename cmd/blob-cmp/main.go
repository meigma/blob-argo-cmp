// Blob CMP is an Argo CD Config Management Plugin for verified blob archives.
//
// This binary is intended to be run as a sidecar container alongside
// argocd-repo-server, providing manifest generation from OCI blob archives
// with integrated signature and provenance verification.
package main

import "github.com/meigma/blob-argo-cmp/internal/cli"

func main() {
	cli.Execute()
}
