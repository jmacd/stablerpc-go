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

// HandleRPC processes the RPC stats using the rpc handler registered by the user.
func HandleRPC(ctx context.Context, s RPCStats) {
	if rpcHandler == nil {
		return
	}
	rpcHandler(ctx, s)
}

// RegisterRPCHandler registers the user handler function for RPC stats processing.
func RegisterRPCHandler(f func(context.Context, RPCStats)) {
	rpcHandler = f
}

// HandleConn processes the stats using the call back function registered by user.
func HandleConn(ctx context.Context, s ConnStats) {
	if connHandler == nil {
		return
	}
	connHandler(ctx, s)
}

// RegisterConnHandler registers the user handler function for conn stats.
func RegisterConnHandler(f func(context.Context, ConnStats)) {
	connHandler = f
}

// TagConn calls user registered connection context tagger.
func TagConn(ctx context.Context, info *ConnTagInfo) context.Context {
	if connTagger == nil {
		return ctx
	}
	return connTagger(ctx, info)
}

// RegisterConnTagger registers the user connection context tagger function.
func RegisterConnTagger(t func(context.Context, *ConnTagInfo) context.Context) {
	connTagger = t
}

// TagRPC calls the user registered RPC context tagger.
func TagRPC(ctx context.Context, info *RPCTagInfo) context.Context {
	if rpcTagger == nil {
		return ctx
	}
	return rpcTagger(ctx, info)
}

// RegisterRPCTagger registers the user RPC context tagger function.
func RegisterRPCTagger(t func(context.Context, *RPCTagInfo) context.Context) {
	rpcTagger = t
}

// Start starts the stats collection and processing if there is a registered stats handle.
func Start() {
	atomic.StoreInt32(on, 1)
}

// Stop stops the stats collection and processing.
func Stop() {
	atomic.StoreInt32(on, 0)
}

// On indicates whether the stats collection and processing is on.
func On() bool {
	return atomic.CompareAndSwapInt32(on, 1, 1)
}
