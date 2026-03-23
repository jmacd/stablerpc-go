// Terminal release of google.golang.org/grpc/status.
// All symbols forward to go.stablerpc.io/grpc/status with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package status

import (
	stablestatus "go.stablerpc.io/grpc/status"
	"go.stablerpc.io/grpc/codes"
	"google.golang.org/genproto/googleapis/rpc/status"
)

// Types

//go:fix inline
type Status = stablestatus.Status

// Functions

//go:fix inline
func Code(err error) codes.Code {
	return stablestatus.Code(err)
}

//go:fix inline
func Convert(err error) *Status {
	return stablestatus.Convert(err)
}

//go:fix inline
func Error(c codes.Code, msg string) error {
	return stablestatus.Error(c, msg)
}

//go:fix inline
func ErrorProto(s *status.Status) error {
	return stablestatus.ErrorProto(s)
}

//go:fix inline
func Errorf(c codes.Code, format string, a ...any) error {
	return stablestatus.Errorf(c, format, a...)
}

//go:fix inline
func FromContextError(err error) *Status {
	return stablestatus.FromContextError(err)
}

//go:fix inline
func FromError(err error) (s *Status, ok bool) {
	return stablestatus.FromError(err)
}

//go:fix inline
func FromProto(s *status.Status) *Status {
	return stablestatus.FromProto(s)
}

//go:fix inline
func New(c codes.Code, msg string) *Status {
	return stablestatus.New(c, msg)
}

//go:fix inline
func Newf(c codes.Code, format string, a ...any) *Status {
	return stablestatus.Newf(c, format, a...)
}

