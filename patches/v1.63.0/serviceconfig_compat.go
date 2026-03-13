package stablerpc

import (
"github.com/jmacd/stablerpc-go/serviceconfig"
)

// ServiceConfig describes how clients should behave when connecting to a service.
// It is a sealed interface: only this package may implement it.
type ServiceConfig interface {
serviceconfig.Config
privateServiceConfig()

// Methods returns the per-method configuration map.
Methods() map[string]MethodConfig

// LBPolicy returns the load balancer policy name recommended by the
// service provider, or nil if not specified.
// Deprecated: The LB field was removed in grpc-go v1.63.0.
// This method is retained for backward compatibility and always returns nil.
LBPolicy() *string
}

func (sc *serviceConfigImpl) privateServiceConfig() {}

func (sc *serviceConfigImpl) Methods() map[string]MethodConfig {
if sc == nil {
return nil
}
return sc.methods
}

func (sc *serviceConfigImpl) LBPolicy() *string {
// LB *string field was removed from ServiceConfig at v1.63.0.
return nil
}

// NewServiceConfig creates a ServiceConfig with the given method configurations.
func NewServiceConfig(methods map[string]MethodConfig) ServiceConfig {
return &serviceConfigImpl{methods: methods}
}
