package stablerpc

import (
"github.com/jmacd/stablerpc-go/balancer"
"github.com/jmacd/stablerpc-go/naming"
)

// NewGRPCLBBalancer creates a grpclb load balancer.
//
// Deprecated: Use the balancer/grpclb package directly.
// This function is retained for backward compatibility and returns nil.
func NewGRPCLBBalancer(_ naming.Resolver) Balancer {
return nil
}

// WithBalancerBuilder sets the load balancer builder.
//
// Deprecated: Use the balancer package directly.
// This option is retained for backward compatibility and is a no-op.
func WithBalancerBuilder(_ balancer.Builder) DialOption {
return func(o *dialOptions) {}
}
