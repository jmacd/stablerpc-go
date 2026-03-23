// Terminal release of google.golang.org/grpc/backoff.
// All symbols forward to go.stablerpc.io/grpc/backoff with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package backoff

import (
	stablebackoff "go.stablerpc.io/grpc/backoff"
)

// Types

//go:fix inline
type Config = stablebackoff.Config

// Variables (not inline-able)

var DefaultConfig = stablebackoff.DefaultConfig

