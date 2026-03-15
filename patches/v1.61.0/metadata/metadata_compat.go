package metadata

import "context"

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
