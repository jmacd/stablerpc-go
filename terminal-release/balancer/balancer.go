// Terminal release of google.golang.org/grpc/balancer.
// All symbols forward to go.stablerpc.io/grpc/balancer with //go:fix inline directives.
// Run `go fix ./...` to migrate to stablerpc-go.
package balancer

import (
	stablebalancer "go.stablerpc.io/grpc/balancer"
)

// Types

type Balancer = stablebalancer.Balancer

type BaseBalancer = stablebalancer.BaseBalancer

type BuildOptions = stablebalancer.BuildOptions

type Builder = stablebalancer.Builder

type ClientConn = stablebalancer.ClientConn

type ClientConnState = stablebalancer.ClientConnState

type ConfigParser = stablebalancer.ConfigParser

type ConnectivityStateEvaluator = stablebalancer.ConnectivityStateEvaluator

type DoneInfo = stablebalancer.DoneInfo

type ExitIdler = stablebalancer.ExitIdler

type NewSubConnOptions = stablebalancer.NewSubConnOptions

type PickInfo = stablebalancer.PickInfo

type PickOptions = stablebalancer.PickOptions

type PickResult = stablebalancer.PickResult

type Picker = stablebalancer.Picker

type Producer = stablebalancer.Producer

type ProducerBuilder = stablebalancer.ProducerBuilder

type State = stablebalancer.State

type SubConn = stablebalancer.SubConn

type SubConnState = stablebalancer.SubConnState

type V2Balancer = stablebalancer.V2Balancer

type V2Picker = stablebalancer.V2Picker

// Variables (not inline-able)

var ErrBadResolverState = stablebalancer.ErrBadResolverState

var ErrNoSubConnAvailable = stablebalancer.ErrNoSubConnAvailable

var ErrTransientFailure = stablebalancer.ErrTransientFailure

// Functions

//go:fix inline
func Get(name string) Builder {
	return stablebalancer.Get(name)
}

//go:fix inline
func Register(b Builder) {
	stablebalancer.Register(b)
}

//go:fix inline
func TransientFailureError(e error) error {
	return stablebalancer.TransientFailureError(e)
}

