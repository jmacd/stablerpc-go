// Terminal release of google.golang.org/grpc/peer.
// All symbols forward to go.stablerpc.io/grpc/peer with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package peer

import (
	stablepeer "go.stablerpc.io/grpc/peer"
	"context"
)

// Types

type Peer = stablepeer.Peer

// Functions

//go:fix inline
func FromContext(ctx context.Context) (p *Peer, ok bool) {
	return stablepeer.FromContext(ctx)
}

//go:fix inline
func NewContext(ctx context.Context, p *Peer) context.Context {
	return stablepeer.NewContext(ctx, p)
}

