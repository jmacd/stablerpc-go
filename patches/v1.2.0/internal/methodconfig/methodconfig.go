// Package methodconfig defines the MethodConfig type used across grpc
// packages. It lives here so both the root grpc package and internal
// packages can share the same type identity without import cycles.
package methodconfig

import "time"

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
}
