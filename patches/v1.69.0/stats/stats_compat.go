package stats

import (
	"context"
	"sync/atomic"
)

// Deprecated: the global stats handler model was replaced by per-connection
// stats.Handler at v1.2.0. These functions are retained with their original
// working implementation for backward compatibility.

var (
	on          = new(int32)
	rpcHandler  func(context.Context, RPCStats)
	connHandler func(context.Context, ConnStats)
	connTagger  func(context.Context, *ConnTagInfo) context.Context
	rpcTagger   func(context.Context, *RPCTagInfo) context.Context
)

func HandleRPC(ctx context.Context, s RPCStats) {
	if rpcHandler == nil { return }
	rpcHandler(ctx, s)
}
func RegisterRPCHandler(f func(context.Context, RPCStats)) { rpcHandler = f }
func HandleConn(ctx context.Context, s ConnStats) {
	if connHandler == nil { return }
	connHandler(ctx, s)
}
func RegisterConnHandler(f func(context.Context, ConnStats)) { connHandler = f }
func TagConn(ctx context.Context, info *ConnTagInfo) context.Context {
	if connTagger == nil { return ctx }
	return connTagger(ctx, info)
}
func RegisterConnTagger(t func(context.Context, *ConnTagInfo) context.Context) { connTagger = t }
func TagRPC(ctx context.Context, info *RPCTagInfo) context.Context {
	if rpcTagger == nil { return ctx }
	return rpcTagger(ctx, info)
}
func RegisterRPCTagger(t func(context.Context, *RPCTagInfo) context.Context) { rpcTagger = t }
func Start() { atomic.StoreInt32(on, 1) }
func Stop()  { atomic.StoreInt32(on, 0) }
func On() bool { return atomic.CompareAndSwapInt32(on, 1, 1) }

// Deprecated: census integration points removed at v1.69.0.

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
