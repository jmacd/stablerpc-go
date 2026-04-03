// Terminal release of google.golang.org/grpc/credentials/insecure.
// All symbols forward to go.stablerpc.io/grpc/credentials/insecure with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package insecure

import (
	stableinsecure "go.stablerpc.io/grpc/credentials/insecure"
	"go.stablerpc.io/grpc/credentials"
)

// Functions

//go:fix inline
func NewBundle() credentials.Bundle {
	return stableinsecure.NewBundle()
}

//go:fix inline
func NewCredentials() credentials.TransportCredentials {
	return stableinsecure.NewCredentials()
}

