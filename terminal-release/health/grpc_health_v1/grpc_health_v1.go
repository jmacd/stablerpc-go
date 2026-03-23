// Terminal release of google.golang.org/grpc/health/grpc_health_v1.
// All symbols forward to go.stablerpc.io/grpc/health/grpc_health_v1 with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package grpc_health_v1

import (
	stablegrpc_health_v1 "go.stablerpc.io/grpc/health/grpc_health_v1"
	"go.stablerpc.io/grpc"
)

// Types

//go:fix inline
type HealthCheckRequest = stablegrpc_health_v1.HealthCheckRequest

//go:fix inline
type HealthCheckResponse = stablegrpc_health_v1.HealthCheckResponse

//go:fix inline
type HealthCheckResponse_ServingStatus = stablegrpc_health_v1.HealthCheckResponse_ServingStatus

//go:fix inline
type HealthClient = stablegrpc_health_v1.HealthClient

//go:fix inline
type HealthServer = stablegrpc_health_v1.HealthServer

//go:fix inline
type Health_WatchClient = stablegrpc_health_v1.Health_WatchClient

//go:fix inline
type Health_WatchServer = stablegrpc_health_v1.Health_WatchServer

//go:fix inline
type UnimplementedHealthServer = stablegrpc_health_v1.UnimplementedHealthServer

//go:fix inline
type UnsafeHealthServer = stablegrpc_health_v1.UnsafeHealthServer

// Constants

//go:fix inline
const HealthCheckResponse_NOT_SERVING = stablegrpc_health_v1.HealthCheckResponse_NOT_SERVING

//go:fix inline
const HealthCheckResponse_SERVICE_UNKNOWN = stablegrpc_health_v1.HealthCheckResponse_SERVICE_UNKNOWN

//go:fix inline
const HealthCheckResponse_SERVING = stablegrpc_health_v1.HealthCheckResponse_SERVING

//go:fix inline
const HealthCheckResponse_UNKNOWN = stablegrpc_health_v1.HealthCheckResponse_UNKNOWN

//go:fix inline
const Health_Check_FullMethodName = stablegrpc_health_v1.Health_Check_FullMethodName

//go:fix inline
const Health_Watch_FullMethodName = stablegrpc_health_v1.Health_Watch_FullMethodName

// Variables (not inline-able)

var File_grpc_health_v1_health_proto = stablegrpc_health_v1.File_grpc_health_v1_health_proto

var HealthCheckResponse_ServingStatus_name = stablegrpc_health_v1.HealthCheckResponse_ServingStatus_name

var HealthCheckResponse_ServingStatus_value = stablegrpc_health_v1.HealthCheckResponse_ServingStatus_value

var Health_ServiceDesc = stablegrpc_health_v1.Health_ServiceDesc

// Functions

//go:fix inline
func NewHealthClient(cc grpc.ClientConnInterface) HealthClient {
	return stablegrpc_health_v1.NewHealthClient(cc)
}

//go:fix inline
func RegisterHealthServer(s grpc.ServiceRegistrar, srv HealthServer) {
	stablegrpc_health_v1.RegisterHealthServer(s, srv)
}

