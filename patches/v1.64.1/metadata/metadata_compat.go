package metadata

import (
	"context"
	"fmt"
	"strings"
)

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

// FromOutgoingContextRaw returns the raw outgoing metadata from ctx.
//
// Deprecated: this was intended for gRPC-internal use only.
// Retained for backward compatibility.
func FromOutgoingContextRaw(ctx context.Context) (MD, [][]string, bool) {
	raw, ok := ctx.Value(mdOutgoingKey{}).(rawMD)
	if !ok {
		return nil, nil, false
	}
	return raw.md, raw.added, true
}

// String returns a human-readable representation of MD.
//
// Deprecated: retained for backward compatibility.
func (md MD) String() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "MD{")
	for k, v := range md {
		if sb.Len() > 3 {
			fmt.Fprintf(&sb, ", ")
		}
		fmt.Fprintf(&sb, "%s=[%s]", k, strings.Join(v, ", "))
	}
	fmt.Fprintf(&sb, "}")
	return sb.String()
}
