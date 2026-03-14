package grpc

// SharedBufferPool is a pool of buffers that can be shared, resulting in
// decreased memory allocation.
//
// Deprecated: use the mem.BufferPool interface via the experimental package.
// This interface is retained for backward compatibility.
type SharedBufferPool interface {
	Get(length int) []byte
	Put(*[]byte)
}

// NewSharedBufferPool creates a simple SharedBufferPool with shared buffers.
//
// Deprecated: use the mem.BufferPool interface via the experimental package.
// This function is retained for backward compatibility and returns a minimal
// implementation.
func NewSharedBufferPool() SharedBufferPool {
	return &noopSharedBufferPool{}
}

type noopSharedBufferPool struct{}

func (p *noopSharedBufferPool) Get(length int) []byte {
	return make([]byte, length)
}

func (p *noopSharedBufferPool) Put(_ *[]byte) {}

// WithRecvBufferPool returns a DialOption that configures the ClientConn
// to use the provided SharedBufferPool for parsing incoming messages.
//
// Deprecated: use the experimental.WithBufferPool API instead.
// This function is retained for backward compatibility and is a no-op.
func WithRecvBufferPool(_ SharedBufferPool) DialOption {
	return EmptyDialOption{}
}

// RecvBufferPool returns a ServerOption that configures the server to use
// the provided SharedBufferPool for parsing incoming messages.
//
// Deprecated: use the experimental.BufferPool API instead.
// This function is retained for backward compatibility and is a no-op.
func RecvBufferPool(_ SharedBufferPool) ServerOption {
	return EmptyServerOption{}
}
