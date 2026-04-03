// Terminal release of google.golang.org/grpc/mem.
// All symbols forward to go.stablerpc.io/grpc/mem with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package mem

import (
	stablemem "go.stablerpc.io/grpc/mem"
	"io"
)

// Types

type Buffer = stablemem.Buffer

type BufferPool = stablemem.BufferPool

type BufferSlice = stablemem.BufferSlice

type NopBufferPool = stablemem.NopBufferPool

type Reader = stablemem.Reader

type SliceBuffer = stablemem.SliceBuffer

// Functions

//go:fix inline
func Copy(data []byte, pool BufferPool) Buffer {
	return stablemem.Copy(data, pool)
}

//go:fix inline
func DefaultBufferPool() BufferPool {
	return stablemem.DefaultBufferPool()
}

//go:fix inline
func IsBelowBufferPoolingThreshold(size int) bool {
	return stablemem.IsBelowBufferPoolingThreshold(size)
}

//go:fix inline
func NewBuffer(data *[]byte, pool BufferPool) Buffer {
	return stablemem.NewBuffer(data, pool)
}

//go:fix inline
func NewTieredBufferPool(poolSizes ...int) BufferPool {
	return stablemem.NewTieredBufferPool(poolSizes...)
}

//go:fix inline
func NewWriter(buffers *BufferSlice, pool BufferPool) io.Writer {
	return stablemem.NewWriter(buffers, pool)
}

//go:fix inline
func ReadAll(r io.Reader, pool BufferPool) (BufferSlice, error) {
	return stablemem.ReadAll(r, pool)
}

//go:fix inline
func ReadUnsafe(dst []byte, buf Buffer) (int, Buffer) {
	return stablemem.ReadUnsafe(dst, buf)
}

//go:fix inline
func SplitUnsafe(buf Buffer, n int) (left Buffer, right Buffer) {
	return stablemem.SplitUnsafe(buf, n)
}

