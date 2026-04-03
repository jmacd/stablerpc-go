// Package naming defines the naming API and related data structures for gRPC.
//
// Deprecated: please use package resolver instead.
// This package is retained for backward compatibility.
package naming

// Operation defines the corresponding operations for a name resolution change.
//
// Deprecated: please use package resolver.
type Operation uint8

const (
	// Add indicates a new address is added.
	Add Operation = iota
	// Delete indicates an existing address is deleted.
	Delete
)

// Update defines a name resolution update.
//
// Deprecated: please use package resolver.
type Update struct {
	Op   Operation
	Addr string
	// Metadata is not used.
	Metadata interface{}
}

// Resolver creates a Watcher for a target to track its resolution changes.
//
// Deprecated: please use package resolver.
type Resolver interface {
	Resolve(target string) (Watcher, error)
}

// Watcher watches for the updates on the specified target.
//
// Deprecated: please use package resolver.
type Watcher interface {
	Next() ([]*Update, error)
	Close()
}
