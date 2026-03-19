package balancer

// BaseBalancer provides a default no-op ExitIdle implementation.
// Embed this in custom balancer implementations for forward compatibility.
type BaseBalancer struct{}

func (BaseBalancer) ExitIdle() {}
