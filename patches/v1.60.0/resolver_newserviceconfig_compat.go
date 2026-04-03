package grpc

// NewServiceConfig is a no-op stub retained for compatibility.
// The resolver.ClientConn.NewServiceConfig method was removed upstream
// at v1.60.0 in favor of resolver.ClientConn.UpdateState.
//
// Deprecated: use UpdateState instead.
func (ccr *ccResolverWrapper) NewServiceConfig(sc string) {}
