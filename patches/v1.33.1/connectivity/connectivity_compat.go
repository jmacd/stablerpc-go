package connectivity

import "context"

// Reporter reports the connectivity states.
//
// Deprecated: retained for backward compatibility.
type Reporter interface {
	CurrentState() State
	WaitForStateChange(context.Context, State) bool
}
