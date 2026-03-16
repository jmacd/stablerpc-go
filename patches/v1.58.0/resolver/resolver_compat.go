package resolver

// AddressType indicates the address type returned by name resolution.
//
// Deprecated: use Attributes in Address instead.
type AddressType uint8

const (
	// Backend indicates the address is for a backend server.
	//
	// Deprecated: use Attributes in Address instead.
	Backend AddressType = iota
	// GRPCLB indicates the address is for a grpclb load balancer.
	//
	// Deprecated: use Attributes in Address instead.
	GRPCLB
)

// UnregisterForTesting removes the resolver builder with the given scheme
// from the resolver map.
//
// Deprecated: retained for backward compatibility. This is a no-op.
func UnregisterForTesting(scheme string) {}
