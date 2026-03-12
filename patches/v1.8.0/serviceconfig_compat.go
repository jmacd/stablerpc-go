package grpc

// ServiceConfig describes how clients should behave when connecting to a service.
// It is a sealed interface: only this package may implement it.
//
// Users who previously constructed grpc.ServiceConfig struct literals should
// use NewServiceConfig instead.
type ServiceConfig interface {
	privateServiceConfig()

	// Methods returns the per-method configuration map.
	// The key is "/service/method" for exact matches or "/service/" for defaults.
	Methods() map[string]MethodConfig

	// LBPolicy returns the load balancer policy name recommended by the
	// service provider, or nil if not specified.
	LBPolicy() *string
}

// serviceConfigImpl is the internal implementation of ServiceConfig.
type serviceConfigImpl struct {
	lbPolicy *string
	methods  map[string]MethodConfig
}

func (sc *serviceConfigImpl) privateServiceConfig() {}

func (sc *serviceConfigImpl) Methods() map[string]MethodConfig {
	if sc == nil {
		return nil
	}
	return sc.methods
}

func (sc *serviceConfigImpl) LBPolicy() *string {
	if sc == nil {
		return nil
	}
	return sc.lbPolicy
}

// NewServiceConfig creates a ServiceConfig with the given method configurations.
// This replaces direct construction of the ServiceConfig struct.
func NewServiceConfig(methods map[string]MethodConfig) ServiceConfig {
	return &serviceConfigImpl{methods: methods}
}

// emptyServiceConfig is the zero-value ServiceConfig.
var emptyServiceConfig ServiceConfig = &serviceConfigImpl{}
