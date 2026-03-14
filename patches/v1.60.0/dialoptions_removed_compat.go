package grpc

// WithServiceConfig returns a DialOption which has a channel to read the
// service configuration.
//
// Deprecated: service config should be received through name resolver or via
// WithDefaultServiceConfig. This function is retained for backward
// compatibility and is a no-op.
func WithServiceConfig(_ <-chan ServiceConfig) DialOption {
	return EmptyDialOption{}
}
