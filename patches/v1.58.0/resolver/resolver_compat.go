package resolver

// BuildOption is a deprecated alias for BuildOptions.
//
// Deprecated: use BuildOptions instead.
//go:fix inline
type BuildOption = BuildOptions

// ResolveNowOption is a deprecated alias for ResolveNowOptions.
//
// Deprecated: use ResolveNowOptions instead.
//go:fix inline
type ResolveNowOption = ResolveNowOptions

// AddressType indicates the address type returned by name resolution.
//
// Deprecated: use Attributes in Address instead.
type AddressType uint8

const (
	// Backend indicates the address is for a backend server.
	Backend AddressType = iota
	// GRPCLB indicates the address is for a grpclb load balancer.
	GRPCLB
)

// UnregisterForTesting removes the resolver builder with the given scheme.
//
// Deprecated: retained for backward compatibility. This is a no-op.
func UnregisterForTesting(scheme string) {}
