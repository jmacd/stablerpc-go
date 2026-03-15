package grpc

import (
	"time"

	internalserviceconfig "go.stablerpc.io/grpc/internal/serviceconfig"
)

// MethodConfig defines the configuration recommended by the service providers
// for a particular method.
//
// This struct is kept in the root package to maintain type identity across
// versions. At v1.34.0, upstream moved it to internal/serviceconfig and
// created an alias; we reverse that to prevent a type identity break.
type MethodConfig struct {
	// WaitForReady indicates whether RPCs sent to this method should wait
	// until the connection is ready by default.
	WaitForReady *bool
	// Timeout is the default timeout for RPCs sent to this method.
	Timeout *time.Duration
	// MaxReqSize is the maximum allowed payload size for an individual
	// request in a stream (client→server) in bytes.
	MaxReqSize *int
	// MaxRespSize is the maximum allowed payload size for an individual
	// response in a stream (server→client) in bytes.
	MaxRespSize *int
	// RetryPolicy configures retry for this method.
	RetryPolicy *internalserviceconfig.RetryPolicy
}
