package stats

import "context"

// Deprecated: these functions were gRPC-internal census integration points.
// Retained for backward compatibility.

type incomingTagsKey struct{}
type outgoingTagsKey struct{}
type incomingTraceKey struct{}
type outgoingTraceKey struct{}

func SetIncomingTags(ctx context.Context, b []byte) context.Context {
	return context.WithValue(ctx, incomingTagsKey{}, b)
}

func OutgoingTags(ctx context.Context) []byte {
	b, _ := ctx.Value(outgoingTagsKey{}).([]byte)
	return b
}

func SetIncomingTrace(ctx context.Context, b []byte) context.Context {
	return context.WithValue(ctx, incomingTraceKey{}, b)
}

func OutgoingTrace(ctx context.Context) []byte {
	b, _ := ctx.Value(outgoingTraceKey{}).([]byte)
	return b
}
