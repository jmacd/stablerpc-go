// Terminal release of google.golang.org/grpc/test/bufconn.
// All symbols forward to go.stablerpc.io/grpc/test/bufconn with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package bufconn

import (
	stablebufconn "go.stablerpc.io/grpc/test/bufconn"
)

// Types

type Listener = stablebufconn.Listener

// Functions

//go:fix inline
func Listen(sz int) *Listener {
	return stablebufconn.Listen(sz)
}

