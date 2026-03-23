// Terminal release of google.golang.org/grpc/resolver.
// All symbols forward to go.stablerpc.io/grpc/resolver with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package resolver

import (
	stableresolver "go.stablerpc.io/grpc/resolver"
)

// Types

type Address = stableresolver.Address

type AddressMap = stableresolver.AddressMap

type AddressType = stableresolver.AddressType

type AuthorityOverrider = stableresolver.AuthorityOverrider

type BuildOption = stableresolver.BuildOption

type BuildOptions = stableresolver.BuildOptions

type Builder = stableresolver.Builder

type ClientConn = stableresolver.ClientConn

type Endpoint = stableresolver.Endpoint

type EndpointMap = stableresolver.EndpointMap

type ResolveNowOption = stableresolver.ResolveNowOption

type ResolveNowOptions = stableresolver.ResolveNowOptions

type Resolver = stableresolver.Resolver

type State = stableresolver.State

type Target = stableresolver.Target

// Constants

//go:fix inline
const Backend = stableresolver.Backend

//go:fix inline
const GRPCLB = stableresolver.GRPCLB

// Functions

//go:fix inline
func Get(scheme string) Builder {
	return stableresolver.Get(scheme)
}

//go:fix inline
func GetDefaultScheme() string {
	return stableresolver.GetDefaultScheme()
}

//go:fix inline
func NewAddressMap() *AddressMap {
	return stableresolver.NewAddressMap()
}

//go:fix inline
func NewEndpointMap() *EndpointMap {
	return stableresolver.NewEndpointMap()
}

//go:fix inline
func Register(b Builder) {
	stableresolver.Register(b)
}

//go:fix inline
func SetDefaultScheme(scheme string) {
	stableresolver.SetDefaultScheme(scheme)
}

//go:fix inline
func UnregisterForTesting(scheme string) {
	stableresolver.UnregisterForTesting(scheme)
}

//go:fix inline
func ValidateEndpoints(endpoints []Endpoint) error {
	return stableresolver.ValidateEndpoints(endpoints)
}

