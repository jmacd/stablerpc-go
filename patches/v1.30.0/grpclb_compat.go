package grpc

import (
	"context"
	"net"

	"go.stablerpc.io/grpc/credentials"
	"go.stablerpc.io/grpc/naming"
)

// AddressType indicates the address type returned by name resolution.
//
// Deprecated: This type was moved to internal grpclb handling.
type AddressType uint8

const (
	// Backend indicates the server is a backend server.
	//
	// Deprecated: Use grpclb-specific types instead.
	Backend AddressType = iota
	// GRPCLB indicates the server is a grpclb load balancer.
	//
	// Deprecated: Use grpclb-specific types instead.
	GRPCLB
)

// AddrMetadataGRPCLB contains the information the name resolver for
// grpclb should provide.
//
// Deprecated: This type was moved to internal grpclb handling.
type AddrMetadataGRPCLB struct {
	// AddrType is the type of server (grpc load balancer or backend).
	AddrType AddressType
	// ServerName is the name of the grpc load balancer.
	ServerName string
}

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
func RoundRobin(_ naming.Resolver) Balancer {
	return nil
}

// NewGRPCLBBalancer creates a grpclb load balancer.
//
// Deprecated: use package balancer/grpclb.
// Retained for backward compatibility. Returns nil.
func NewGRPCLBBalancer(_ naming.Resolver) Balancer {
	return nil
}

// WithBalancer sets the load balancer for the ClientConn.
//
// Deprecated: use WithDefaultServiceConfig instead.
// Retained for backward compatibility. This is a no-op.
func WithBalancer(_ Balancer) DialOption {
	return EmptyDialOption{}
}
