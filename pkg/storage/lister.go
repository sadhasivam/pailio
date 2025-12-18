package storage

import "context"

// ObjectLister lists objects in an object store.
type ObjectLister interface {

	// List returns object paths matching the given prefix.
	// Returned paths MUST be relative paths.
	List(ctx context.Context, prefix string) ([]string, error)
}
