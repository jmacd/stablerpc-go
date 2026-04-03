package grpc

import "fmt"

// WithBalancerName sets the balancer that the ClientConn will be initialized
// with. Balancer registered with balancerName will be used.
//
// Deprecated: use WithDefaultServiceConfig with appropriate JSON instead.
//go:fix inline
func WithBalancerName(balancerName string) DialOption {
	return WithDefaultServiceConfig(
		fmt.Sprintf(`{"loadBalancingPolicy":"%s"}`, balancerName),
	)
}

// WithChannelzParentID sets the channelz parent ID for the ClientConn.
//
// Deprecated: this is an experimental API that changed signature multiple
// times. Retained for backward compatibility with the original int64
// parameter type. This is a no-op.
func WithChannelzParentID(_ int64) DialOption {
	return EmptyDialOption{}
}
