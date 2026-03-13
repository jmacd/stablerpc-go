package stablerpc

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
