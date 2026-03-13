package stablerpc

// WithWaitForHandshake blocks until the initial settings frame is received from
// the server before assigning RPCs to the connection.
//
// Deprecated: this is the default behavior. Retained for stablerpc-go API
// compatibility.
func WithWaitForHandshake() DialOption {
	return newFuncDialOption(func(o *dialOptions) {})
}
