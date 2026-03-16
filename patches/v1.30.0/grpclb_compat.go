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
// Deprecated: use balancer/roundrobin package, or
// WithDefaultServiceConfig(`{"loadBalancingPolicy":"round_robin"}`).
func RoundRobin(_ naming.Resolver) Balancer {
	return &roundRobinBalancer{}
}

// NewGRPCLBBalancer creates a grpclb load balancer.
//
// Deprecated: use package balancer/grpclb. grpclb is registered
// automatically and selected via service config.
func NewGRPCLBBalancer(_ naming.Resolver) Balancer {
	return &grpclbBalancer{}
}

// roundRobinBalancer and grpclbBalancer are marker types so WithBalancer
// can identify the user's intent and forward to the correct service config.
type roundRobinBalancer struct{}

func (roundRobinBalancer) Start(string, BalancerConfig) error                        { return nil }
func (roundRobinBalancer) Up(Address) func(error)                                    { return nil }
func (roundRobinBalancer) Get(context.Context, BalancerGetOptions) (Address, func(), error) {
	return Address{}, nil, nil
}
func (roundRobinBalancer) Notify() <-chan []Address { return nil }
func (roundRobinBalancer) Close() error             { return nil }

type grpclbBalancer struct{}

func (grpclbBalancer) Start(string, BalancerConfig) error                        { return nil }
func (grpclbBalancer) Up(Address) func(error)                                    { return nil }
func (grpclbBalancer) Get(context.Context, BalancerGetOptions) (Address, func(), error) {
	return Address{}, nil, nil
}
func (grpclbBalancer) Notify() <-chan []Address { return nil }
func (grpclbBalancer) Close() error             { return nil }

// WithBalancer sets the load balancer for the ClientConn.
//
// Deprecated: use WithDefaultServiceConfig instead.
// Forwards to WithDefaultServiceConfig when a known balancer type is provided.
func WithBalancer(b Balancer) DialOption {
	switch b.(type) {
	case *roundRobinBalancer:
		return WithDefaultServiceConfig(`{"loadBalancingPolicy":"round_robin"}`)
	case *grpclbBalancer:
		return WithDefaultServiceConfig(`{"loadBalancingPolicy":"grpclb"}`)
	default:
		// Unknown v1 Balancer implementation — no forwarding possible.
		// The v1 Balancer interface is fundamentally incompatible with
		// the v2 Builder system. Users with custom v1 Balancers must
		// migrate to the balancer.Builder interface.
		return EmptyDialOption{}
	}
}
