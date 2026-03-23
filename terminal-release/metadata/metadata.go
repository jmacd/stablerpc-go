// Terminal release of google.golang.org/grpc/metadata.
// All symbols forward to go.stablerpc.io/grpc/metadata with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package metadata

import (
	stablemetadata "go.stablerpc.io/grpc/metadata"
	"context"
)

// Types

//go:fix inline
type MD = stablemetadata.MD

// Functions

//go:fix inline
func AppendToOutgoingContext(ctx context.Context, kv ...string) context.Context {
	return stablemetadata.AppendToOutgoingContext(ctx, kv...)
}

//go:fix inline
func DecodeKeyValue(k string, v string) (string, string, error) {
	return stablemetadata.DecodeKeyValue(k, v)
}

//go:fix inline
func FromContext(ctx context.Context) (md MD, ok bool) {
	return stablemetadata.FromContext(ctx)
}

//go:fix inline
func FromIncomingContext(ctx context.Context) (MD, bool) {
	return stablemetadata.FromIncomingContext(ctx)
}

//go:fix inline
func FromOutgoingContext(ctx context.Context) (MD, bool) {
	return stablemetadata.FromOutgoingContext(ctx)
}

//go:fix inline
func FromOutgoingContextRaw(ctx context.Context) (MD, [][]string, bool) {
	return stablemetadata.FromOutgoingContextRaw(ctx)
}

//go:fix inline
func Join(mds ...MD) MD {
	return stablemetadata.Join(mds...)
}

//go:fix inline
func New(m map[string]string) MD {
	return stablemetadata.New(m)
}

//go:fix inline
func NewContext(ctx context.Context, md MD) context.Context {
	return stablemetadata.NewContext(ctx, md)
}

//go:fix inline
func NewIncomingContext(ctx context.Context, md MD) context.Context {
	return stablemetadata.NewIncomingContext(ctx, md)
}

//go:fix inline
func NewOutgoingContext(ctx context.Context, md MD) context.Context {
	return stablemetadata.NewOutgoingContext(ctx, md)
}

//go:fix inline
func Pairs(kv ...string) MD {
	return stablemetadata.Pairs(kv...)
}

//go:fix inline
func ValueFromIncomingContext(ctx context.Context, key string) []string {
	return stablemetadata.ValueFromIncomingContext(ctx, key)
}

