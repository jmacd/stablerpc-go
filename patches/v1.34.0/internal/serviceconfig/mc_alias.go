package serviceconfig

import internalmc "go.stablerpc.io/grpc/internal/methodconfig"

// MethodConfig is aliased from internal/methodconfig to maintain shared
// type identity with the root grpc package.
type MethodConfig = internalmc.MethodConfig

// RetryPolicy is aliased from internal/methodconfig to maintain shared
// type identity with the root grpc package.
type RetryPolicy = internalmc.RetryPolicy
