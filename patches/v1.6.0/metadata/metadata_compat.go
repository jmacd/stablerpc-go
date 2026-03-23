package metadata

import "context"

// NewContext is a deprecated alias for NewOutgoingContext.
//
// Deprecated: use NewOutgoingContext instead.
//go:fix inline
func NewContext(ctx context.Context, md MD) context.Context {
	return NewOutgoingContext(ctx, md)
}

// FromContext is a deprecated alias for FromIncomingContext.
//
// Deprecated: use FromIncomingContext instead.
//go:fix inline
func FromContext(ctx context.Context) (md MD, ok bool) {
	return FromIncomingContext(ctx)
}
