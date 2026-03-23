package stats

import (
	"net"
	"time"

	"go.stablerpc.io/grpc/metadata"
)

// RPCStats contains stats information about RPCs.
// All stats types in this package implement RPCStats.
type RPCStats interface {
	isRPCStats()
	// IsClient returns true if this RPCStats is from client side.
	IsClient() bool
}

// InPayload contains stats about an incoming payload.
type InPayload interface {
	RPCStats
	privateInPayload()
	// Payload returns the payload with original type.
	Payload() any
	// Data returns the serialized message payload.
	// Deprecated: removed upstream at v1.66.0. Returns nil after that version.
	Data() []byte
	// Length returns the size of the uncompressed payload data.
	Length() int
	// CompressedLength returns the size of the compressed payload data.
	CompressedLength() int
	// WireLength returns the size of the compressed payload data plus gRPC framing.
	WireLength() int
	// RecvTime returns the time when the payload was received.
	RecvTime() time.Time
}

// OutPayload contains stats about an outgoing payload.
type OutPayload interface {
	RPCStats
	privateOutPayload()
	// Payload returns the payload with original type.
	Payload() any
	// Data returns the serialized message payload.
	// Deprecated: removed upstream at v1.66.0. Returns nil after that version.
	Data() []byte
	// Length returns the size of the uncompressed payload data.
	Length() int
	// CompressedLength returns the size of the compressed payload data.
	CompressedLength() int
	// WireLength returns the size of the compressed payload data plus gRPC framing.
	WireLength() int
	// SentTime returns the time when the payload was sent.
	SentTime() time.Time
}

// InHeader contains stats about header reception.
type InHeader interface {
	RPCStats
	privateInHeader()
	// WireLength returns the wire length of the header.
	WireLength() int
	// Compression returns the compression algorithm used for the RPC.
	Compression() string
	// Header returns the header metadata received.
	Header() metadata.MD
	// FullMethod returns the full RPC method string, i.e., /package.service/method.
	// Only valid on server side.
	FullMethod() string
	// RemoteAddr returns the remote address of the corresponding connection.
	// Only valid on server side.
	RemoteAddr() net.Addr
	// LocalAddr returns the local address of the corresponding connection.
	// Only valid on server side.
	LocalAddr() net.Addr
}

// OutHeader contains stats about header transmission.
type OutHeader interface {
	RPCStats
	privateOutHeader()
	// Compression returns the compression algorithm used for the RPC.
	Compression() string
	// Header returns the header metadata sent.
	Header() metadata.MD
	// FullMethod returns the full RPC method string.
	// Only valid on client side.
	FullMethod() string
	// RemoteAddr returns the remote address of the corresponding connection.
	// Only valid on client side.
	RemoteAddr() net.Addr
	// LocalAddr returns the local address of the corresponding connection.
	// Only valid on client side.
	LocalAddr() net.Addr
	// WireLength returns the wire length of the header.
	// Deprecated: removed upstream at v1.7.0. Returns 0 after that version.
	WireLength() int
}

// InTrailer contains stats about trailer reception.
type InTrailer interface {
	RPCStats
	privateInTrailer()
	// WireLength returns the wire length of the trailer.
	WireLength() int
	// Trailer returns the trailer metadata received from the server.
	// Only valid on client side.
	Trailer() metadata.MD
}

// OutTrailer contains stats about trailer transmission.
type OutTrailer interface {
	RPCStats
	privateOutTrailer()
	// WireLength returns the wire length of the trailer.
	// Deprecated: this is never set.
	WireLength() int
	// Trailer returns the trailer metadata sent to the client.
	// Only valid on server side.
	Trailer() metadata.MD
}

// Begin contains stats about the beginning of an RPC.
type Begin interface {
	RPCStats
	privateBegin()
	// BeginTime returns the time when the RPC attempt begins.
	BeginTime() time.Time
	// FailFast returns whether the RPC was set to fail fast.
	FailFast() bool
	// IsClientStream returns whether the RPC is a client-streaming RPC.
	IsClientStream() bool
	// IsServerStream returns whether the RPC is a server-streaming RPC.
	IsServerStream() bool
	// IsTransparentRetryAttempt returns whether the RPC is a transparent retry.
	IsTransparentRetryAttempt() bool
}

// End contains stats about RPC completion.
type End interface {
	RPCStats
	privateEnd()
	// BeginTime returns the time when the RPC began.
	BeginTime() time.Time
	// EndTime returns the time when the RPC ended.
	EndTime() time.Time
	// Trailer returns the trailer metadata received from the server.
	Trailer() metadata.MD
	// Error returns the rpc error.
	Error() error
}

// ConnStats contains stats about connections.
type ConnStats interface {
	isConnStats()
	// IsClient returns true if this ConnStats is from client side.
	IsClient() bool
}

// ConnBegin contains stats about a connection beginning.
type ConnBegin interface {
	ConnStats
	privateConnBegin()
}

// ConnEnd contains stats about a connection ending.
type ConnEnd interface {
	ConnStats
	privateConnEnd()
}

// DelayedPickComplete indicates the RPC is unblocked after a picker delay.
type DelayedPickComplete interface {
	RPCStats
	privateDelayedPickComplete()
}
