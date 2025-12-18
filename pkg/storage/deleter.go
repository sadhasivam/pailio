package storage

import "context"

// ObjectDeleter deletes objects from an object store.
type ObjectDeleter interface {

	// Delete removes the object at the given path.
	// Delete SHOULD be idempotent.
	Delete(ctx context.Context, path string) error
}
