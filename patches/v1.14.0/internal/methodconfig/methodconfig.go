// Package methodconfig defines the MethodConfig type used across grpc
// packages. It lives here so both the root grpc package and internal
// packages can share the same type identity without import cycles.
package methodconfig

import (
	"time"

	"go.stablerpc.io/grpc/codes"
)

// MethodConfig defines the configuration recommended by the service providers
// for a particular method.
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
	RetryPolicy *RetryPolicy
}

// RetryPolicy defines the go-level retry policy for a method.
type RetryPolicy struct {
	// MaxAttempts is the maximum number of attempts, including the original RPC.
	MaxAttempts int
	// InitialBackoff is the initial retry backoff duration.
	InitialBackoff time.Duration
	// MaxBackoff is the maximum retry backoff duration.
	MaxBackoff time.Duration
	// BackoffMultiplier is the multiplier for exponential backoff.
	BackoffMultiplier float64
	// RetryableStatusCodes is the set of status codes which may be retried.
	RetryableStatusCodes map[codes.Code]bool
}
