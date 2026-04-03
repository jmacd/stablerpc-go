// Terminal release of google.golang.org/grpc/encoding/gzip.
// All symbols forward to go.stablerpc.io/grpc/encoding/gzip with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package gzip

import (
	stablegzip "go.stablerpc.io/grpc/encoding/gzip"
)

// Constants

//go:fix inline
const Name = stablegzip.Name

// Functions

//go:fix inline
func SetLevel(level int) error {
	return stablegzip.SetLevel(level)
}

