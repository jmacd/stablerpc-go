// Package balancerseal provides embedding types that seal the
// balancer.SubConn and balancer.ClientConn interfaces, preventing
// external implementation. This enables safe interface evolution:
// adding methods to a sealed interface is a compatible change.
package balancerseal

// SubConn must be embedded in balancer.SubConn to seal it.
type SubConn interface {
	sealSubConn()
}

// SubConnImpl implements SubConn for embedding in internal types.
type SubConnImpl struct{}

func (SubConnImpl) sealSubConn() {}

// ClientConn must be embedded in balancer.ClientConn to seal it.
type ClientConn interface {
	sealClientConn()
}

// ClientConnImpl implements ClientConn for embedding in internal types.
type ClientConnImpl struct{}

func (ClientConnImpl) sealClientConn() {}
