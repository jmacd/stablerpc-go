package stablerpc

import "github.com/jmacd/stablerpc-go/connectivity"

// ConnectivityState indicates the state of a client connection.
//
// Deprecated: Use connectivity.State directly.
type ConnectivityState int

// These constants are re-exported from the connectivity package
// for backward compatibility.
//
// Deprecated: Use connectivity.Idle, connectivity.Connecting, etc.
const (
Idle             ConnectivityState = ConnectivityState(connectivity.Idle)
Connecting       ConnectivityState = ConnectivityState(connectivity.Connecting)
Ready            ConnectivityState = ConnectivityState(connectivity.Ready)
TransientFailure ConnectivityState = ConnectivityState(connectivity.TransientFailure)
Shutdown         ConnectivityState = ConnectivityState(connectivity.Shutdown)
)

// String returns the name of the connectivity state.
//
// Deprecated: Use connectivity.State.String() directly.
func (s ConnectivityState) String() string {
return connectivity.State(s).String()
}
