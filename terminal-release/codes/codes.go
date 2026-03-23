// Terminal release of google.golang.org/grpc/codes.
// All symbols forward to go.stablerpc.io/grpc/codes with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package codes

import (
	stablecodes "go.stablerpc.io/grpc/codes"
)

// Types

//go:fix inline
type Code = stablecodes.Code

// Constants

//go:fix inline
const Aborted = stablecodes.Aborted

//go:fix inline
const AlreadyExists = stablecodes.AlreadyExists

//go:fix inline
const Canceled = stablecodes.Canceled

//go:fix inline
const DataLoss = stablecodes.DataLoss

//go:fix inline
const DeadlineExceeded = stablecodes.DeadlineExceeded

//go:fix inline
const FailedPrecondition = stablecodes.FailedPrecondition

//go:fix inline
const Internal = stablecodes.Internal

//go:fix inline
const InvalidArgument = stablecodes.InvalidArgument

//go:fix inline
const NotFound = stablecodes.NotFound

//go:fix inline
const OK = stablecodes.OK

//go:fix inline
const OutOfRange = stablecodes.OutOfRange

//go:fix inline
const PermissionDenied = stablecodes.PermissionDenied

//go:fix inline
const ResourceExhausted = stablecodes.ResourceExhausted

//go:fix inline
const Unauthenticated = stablecodes.Unauthenticated

//go:fix inline
const Unavailable = stablecodes.Unavailable

//go:fix inline
const Unimplemented = stablecodes.Unimplemented

//go:fix inline
const Unknown = stablecodes.Unknown

