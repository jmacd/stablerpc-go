package stablerpc

import (
"github.com/jmacd/stablerpc-go/balancer"
)

// WithBalancerBuilder sets the load balancer builder.
//
// Deprecated: Use the balancer package directly.
// This option is retained for backward compatibility and is a no-op.
func WithBalancerBuilder(_ balancer.Builder) DialOption {
return EmptyDialOption{}
}
