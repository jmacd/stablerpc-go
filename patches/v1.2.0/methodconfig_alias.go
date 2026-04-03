package grpc

import internalmc "go.stablerpc.io/grpc/internal/methodconfig"

// MethodConfig defines the configuration recommended by the service providers
// for a particular method. The type is defined in internal/methodconfig to
// allow shared type identity across root and internal packages.
type MethodConfig = internalmc.MethodConfig
