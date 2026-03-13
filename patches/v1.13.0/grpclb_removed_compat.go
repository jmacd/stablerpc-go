package stablerpc

import (
	"time"

	"github.com/jmacd/stablerpc-go/balancer"
)

// NewLBBuilderWithFallbackTimeout creates a grpclb balancer builder with
// the given fallback timeout.
//
// Deprecated: Use the balancer/grpclb package directly.
// This function is retained for backward compatibility and returns nil.
func NewLBBuilderWithFallbackTimeout(_ time.Duration) balancer.Builder {
	return nil
}
