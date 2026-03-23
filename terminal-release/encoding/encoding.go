// Terminal release of google.golang.org/grpc/encoding.
// All symbols forward to go.stablerpc.io/grpc/encoding with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package encoding

import (
	stableencoding "go.stablerpc.io/grpc/encoding"
)

// Types

//go:fix inline
type Codec = stableencoding.Codec

//go:fix inline
type CodecV2 = stableencoding.CodecV2

//go:fix inline
type Compressor = stableencoding.Compressor

// Constants

//go:fix inline
const Identity = stableencoding.Identity

// Functions

//go:fix inline
func GetCodec(contentSubtype string) Codec {
	return stableencoding.GetCodec(contentSubtype)
}

//go:fix inline
func GetCodecV2(contentSubtype string) CodecV2 {
	return stableencoding.GetCodecV2(contentSubtype)
}

//go:fix inline
func GetCompressor(name string) Compressor {
	return stableencoding.GetCompressor(name)
}

//go:fix inline
func RegisterCodec(codec Codec) {
	stableencoding.RegisterCodec(codec)
}

//go:fix inline
func RegisterCodecV2(codec CodecV2) {
	stableencoding.RegisterCodecV2(codec)
}

//go:fix inline
func RegisterCompressor(c Compressor) {
	stableencoding.RegisterCompressor(c)
}

