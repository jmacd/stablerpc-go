package stablerpc

// WithResolverUserOptions returns a DialOption that sets resolver user options.
//
// Deprecated: This option has been removed. It is retained for backward
// compatibility and is a no-op.
func WithResolverUserOptions(_ interface{}) DialOption {
return func(o *dialOptions) {}
}
