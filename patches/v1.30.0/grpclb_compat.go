package grpc

import (
	"context"
	"net"

	"go.stablerpc.io/grpc/credentials"
)

// Address represents a server the client connects to.
//
// Deprecated: use resolver.Address instead.
// Retained for backward compatibility.
type Address struct {
	Addr     string
	Metadata interface{}
}

// BalancerConfig specifies the configurations for Balancer.
//
// Deprecated: use package balancer.
// Retained for backward compatibility.
type BalancerConfig struct {
	DialCreds credentials.TransportCredentials
	Dialer    func(context.Context, string) (net.Conn, error)
}

// BalancerGetOptions configures a Get call.
//
// Deprecated: use package balancer.
// Retained for backward compatibility.
type BalancerGetOptions struct {
	BlockingWait bool
}

// Balancer chooses network addresses for RPCs.
//
// Deprecated: use package balancer.
// Retained for backward compatibility.
type Balancer interface {
	Start(target string, config BalancerConfig) error
	Up(addr Address) (down func(error))
	Get(ctx context.Context, opts BalancerGetOptions) (addr Address, put func(), err error)
	Notify() <-chan []Address
	Close() error
}

// RoundRobin returns a Balancer that selects addresses round-robin.
//
// Deprecated: use balancer/roundrobin package.
// Retained for backward compatibility. Returns nil.
func RoundRobin(_ interface{}) Balancer {
	return nil
}

// NewGRPCLBBalancer creates a grpclb load balancer.
//
// Deprecated: use package balancer/grpclb.
// Retained for backward compatibility. Returns nil.
func NewGRPCLBBalancer(_ interface{}) Balancer {
	return nil
}

// WithBalancer sets the load balancer for the ClientConn.
//
// Deprecated: use WithDefaultServiceConfig instead.
// Retained for backward compatibility. This is a no-op.
func WithBalancer(_ Balancer) DialOption {
	return EmptyDialOption{}
}
