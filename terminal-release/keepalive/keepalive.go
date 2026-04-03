// Terminal release of google.golang.org/grpc/keepalive.
// All symbols forward to go.stablerpc.io/grpc/keepalive with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package keepalive

import (
	stablekeepalive "go.stablerpc.io/grpc/keepalive"
)

// Types

type ClientParameters = stablekeepalive.ClientParameters

type EnforcementPolicy = stablekeepalive.EnforcementPolicy

type ServerParameters = stablekeepalive.ServerParameters

