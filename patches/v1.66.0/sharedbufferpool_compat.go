package grpc

import (
	"go.stablerpc.io/grpc/internal"
	"go.stablerpc.io/grpc/mem"
)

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
// Deprecated: use mem.DefaultBufferPool() instead.
// Returns an adapter wrapping the default mem.BufferPool.
func NewSharedBufferPool() SharedBufferPool {
	return &sharedBufferPoolAdapter{pool: mem.DefaultBufferPool()}
}

// sharedBufferPoolAdapter wraps mem.BufferPool to satisfy SharedBufferPool.
type sharedBufferPoolAdapter struct {
	pool mem.BufferPool
}

func (a *sharedBufferPoolAdapter) Get(length int) []byte {
	buf := a.pool.Get(length)
	return (*buf)[:length]
}

func (a *sharedBufferPoolAdapter) Put(buf *[]byte) {
	a.pool.Put(buf)
}

// memBufferPoolAdapter wraps SharedBufferPool to satisfy mem.BufferPool.
type memBufferPoolAdapter struct {
	sbp SharedBufferPool
}

func (a *memBufferPoolAdapter) Get(length int) *[]byte {
	buf := a.sbp.Get(length)
	return &buf
}

func (a *memBufferPoolAdapter) Put(buf *[]byte) {
	a.sbp.Put(buf)
}

// WithRecvBufferPool returns a DialOption that configures the ClientConn
// to use the provided SharedBufferPool for parsing incoming messages.
//
// Deprecated: use the experimental.WithBufferPool API instead.
// Forwards to the internal buffer pool mechanism via mem.BufferPool adapter.
func WithRecvBufferPool(bufferPool SharedBufferPool) DialOption {
	adapter := &memBufferPoolAdapter{sbp: bufferPool}
	return internal.WithBufferPool.(func(mem.BufferPool) DialOption)(adapter)
}

// RecvBufferPool returns a ServerOption that configures the server to use
// the provided SharedBufferPool for parsing incoming messages.
//
// Deprecated: use the experimental.BufferPool API instead.
// Forwards to the internal buffer pool mechanism via mem.BufferPool adapter.
func RecvBufferPool(bufferPool SharedBufferPool) ServerOption {
	adapter := &memBufferPoolAdapter{sbp: bufferPool}
	return internal.BufferPool.(func(mem.BufferPool) ServerOption)(adapter)
}
