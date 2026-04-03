package grpc

import (
	"time"

	"go.stablerpc.io/grpc/balancer"
)

// NewLBBuilderWithFallbackTimeout creates a grpclb balancer builder with
// the given fallback timeout.
//
// Deprecated: Use the balancer/grpclb package directly.
// This function is retained for backward compatibility and returns nil.
func NewLBBuilderWithFallbackTimeout(_ time.Duration) balancer.Builder {
	return nil
}
