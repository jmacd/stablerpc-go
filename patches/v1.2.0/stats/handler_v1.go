package stats

import "context"

// V1Callbacks contains the callback functions for a V1 stats Handler.
//
// Each field corresponds to a method on the Handler interface. Nil
// fields are safe — TagRPC and TagConn return the context unchanged,
// HandleRPC and HandleConn are no-ops. Only set the callbacks you need.
//
// This is the recommended way to construct a stats Handler. Direct
// implementation of the Handler interface is supported but cannot
// evolve across major API changes. See NewHandlerV1.
type V1Callbacks struct {
	// TagRPC can attach information to the given context.
	// The context used for the rest of the RPC will be derived from
	// the returned context.
	TagRPC func(context.Context, *RPCTagInfo) context.Context

	// HandleRPC processes RPC stats events (Begin, End, InPayload, etc.).
	HandleRPC func(context.Context, RPCStats)

	// TagConn can attach information to the given context.
	// The returned context will be used for stats handling on this
	// connection.
	TagConn func(context.Context, *ConnTagInfo) context.Context

	// HandleConn processes connection stats events (ConnBegin, ConnEnd).
	HandleConn func(context.Context, ConnStats)
}

// v1Handler implements Handler by delegating to V1Callbacks.
type v1Handler struct {
	c V1Callbacks
}

func (h *v1Handler) TagRPC(ctx context.Context, info *RPCTagInfo) context.Context {
	if h.c.TagRPC != nil {
		return h.c.TagRPC(ctx, info)
	}
	return ctx
}

func (h *v1Handler) HandleRPC(ctx context.Context, s RPCStats) {
	if h.c.HandleRPC != nil {
		h.c.HandleRPC(ctx, s)
	}
}

func (h *v1Handler) TagConn(ctx context.Context, info *ConnTagInfo) context.Context {
	if h.c.TagConn != nil {
		return h.c.TagConn(ctx, info)
	}
	return ctx
}

func (h *v1Handler) HandleConn(ctx context.Context, s ConnStats) {
	if h.c.HandleConn != nil {
		h.c.HandleConn(ctx, s)
	}
}

// NewHandlerV1 creates a stats Handler from V1 callbacks.
//
// This is the recommended construction method. Each callback is
// independently optional — nil callbacks are safe no-ops. Users who
// only need to process RPC events can set HandleRPC alone:
//
//	h, err := stats.NewHandlerV1(stats.V1Callbacks{
//	    HandleRPC: func(ctx context.Context, s stats.RPCStats) {
//	        switch v := s.(type) {
//	        case *stats.Begin:
//	            log.Printf("RPC started at %v", v.BeginTime)
//	        }
//	    },
//	})
//
// When future Handler versions are introduced (NewHandlerV2, etc.),
// this constructor will be marked deprecated. Eventually it may return
// an error to signal that the V1 API is no longer supported — but
// the function signature will never change and the code will always
// compile.
func NewHandlerV1(c V1Callbacks) (Handler, error) {
	return &v1Handler{c: c}, nil
}
